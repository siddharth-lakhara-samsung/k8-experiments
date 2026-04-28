# PostgreSQL Cluster Deployment Strategy

## Overview

This document outlines the strategy for deploying PostgreSQL database clusters with read and write replicas, including configuration management and typical deployment procedures.

## Configuration Structure for Read/Write Replicas

### 1. Environment-based Configuration

```yaml
# config/database.yaml
database:
  primary:
    host: postgres-primary.example.com
    port: 5432
    database: myapp
    username: ${DB_USER}
    password: ${DB_PASSWORD}
    max_connections: 20
    
  read_replicas:
    - host: postgres-read-1.example.com
      port: 5432
      weight: 1
    - host: postgres-read-2.example.com
      port: 5432
      weight: 1
    - host: postgres-read-3.example.com
      port: 5432
      weight: 2  # Higher weight for better hardware
      
  write_replicas:  # For multi-master setups
    - host: postgres-write-1.example.com
      port: 5432
      priority: 1
    - host: postgres-write-2.example.com
      port: 5432
      priority: 2
```

### 2. Service Discovery Approach

```yaml
# Using Kubernetes service discovery
database:
  services:
    primary: "postgres-primary-service.database.svc.cluster.local:5432"
    read_pool: "postgres-read-service.database.svc.cluster.local:5432"
    write_pool: "postgres-write-service.database.svc.cluster.local:5432"
```

## Application Configuration Patterns

### Connection Pool Configuration

```go
// Example in Go (similar to your bike-service)
type DatabaseConfig struct {
    Primary struct {
        Host     string `yaml:"host"`
        Port     int    `yaml:"port"`
        Database string `yaml:"database"`
        Username string `yaml:"username"`
        Password string `yaml:"password"`
    } `yaml:"primary"`
    
    ReadReplicas []struct {
        Host   string `yaml:"host"`
        Port   int    `yaml:"port"`
        Weight int    `yaml:"weight"`
    } `yaml:"read_replicas"`
    
    WriteReplicas []struct {
        Host     string `yaml:"host"`
        Port     int    `yaml:"port"`
        Priority int    `yaml:"priority"`
    } `yaml:"write_replicas"`
}
```

### Load Balancer Configuration

```yaml
# HAProxy configuration for database load balancing
global:
    daemon

defaults:
    mode tcp
    timeout connect 5000ms
    timeout client 50000ms
    timeout server 50000ms

# Write operations (primary)
frontend postgres_write
    bind *:5432
    default_backend postgres_primary

backend postgres_primary
    server primary postgres-primary:5432 check

# Read operations (replicas)
frontend postgres_read
    bind *:5433
    default_backend postgres_read_replicas

backend postgres_read_replicas
    balance roundrobin
    server read1 postgres-read-1:5432 check weight 1
    server read2 postgres-read-2:5432 check weight 1
    server read3 postgres-read-3:5432 check weight 2
```

## Kubernetes Deployment Example

### Primary Database Deployment

```yaml
# postgres-primary-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: postgres-primary
  namespace: database
spec:
  replicas: 1
  selector:
    matchLabels:
      app: postgres-primary
  template:
    metadata:
      labels:
        app: postgres-primary
        role: primary
    spec:
      containers:
      - name: postgres
        image: postgres:15
        env:
        - name: POSTGRES_DB
          value: "myapp"
        - name: POSTGRES_USER
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: username
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: password
        - name: POSTGRES_REPLICATION_USER
          value: "replicator"
        - name: POSTGRES_REPLICATION_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: replication-password
        ports:
        - containerPort: 5432
        volumeMounts:
        - name: postgres-storage
          mountPath: /var/lib/postgresql/data
        - name: postgres-config
          mountPath: /etc/postgresql/postgresql.conf
          subPath: postgresql.conf
      volumes:
      - name: postgres-storage
        persistentVolumeClaim:
          claimName: postgres-primary-pvc
      - name: postgres-config
        configMap:
          name: postgres-config
```

### Read Replica Deployment

```yaml
# postgres-read-replica-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: postgres-read-replica
  namespace: database
spec:
  replicas: 3
  selector:
    matchLabels:
      app: postgres-read-replica
  template:
    metadata:
      labels:
        app: postgres-read-replica
        role: replica
    spec:
      containers:
      - name: postgres
        image: postgres:15
        env:
        - name: PGUSER
          value: "replicator"
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: replication-password
        - name: POSTGRES_PRIMARY_HOST
          value: "postgres-primary-service"
        - name: POSTGRES_PRIMARY_PORT
          value: "5432"
        command:
        - /bin/bash
        - -c
        - |
          pg_basebackup -h $POSTGRES_PRIMARY_HOST -D /var/lib/postgresql/data -U replicator -v -P -W
          echo "standby_mode = 'on'" >> /var/lib/postgresql/data/recovery.conf
          echo "primary_conninfo = 'host=$POSTGRES_PRIMARY_HOST port=$POSTGRES_PRIMARY_PORT user=replicator'" >> /var/lib/postgresql/data/recovery.conf
          postgres
        ports:
        - containerPort: 5432
        volumeMounts:
        - name: postgres-replica-storage
          mountPath: /var/lib/postgresql/data
      volumes:
      - name: postgres-replica-storage
        emptyDir: {}
```

### Service Configuration

```yaml
# postgres-services.yaml
apiVersion: v1
kind: Service
metadata:
  name: postgres-primary-service
  namespace: database
spec:
  selector:
    app: postgres-primary
  ports:
  - port: 5432
    targetPort: 5432
  type: ClusterIP

---
apiVersion: v1
kind: Service
metadata:
  name: postgres-read-service
  namespace: database
spec:
  selector:
    app: postgres-read-replica
  ports:
  - port: 5432
    targetPort: 5432
  type: ClusterIP
```

## Typical Deployment Procedure

### Phase 1: Infrastructure Setup

```
Infrastructure Setup → Deploy Primary PostgreSQL → Configure Primary for Replication → 
Create Replication User → Deploy Read Replicas → Configure Load Balancer → 
Deploy Application Services → Configure Monitoring
```

### Phase 2: Step-by-Step Deployment

#### 1. Deploy Primary Database
```bash
kubectl apply -f postgres-primary-deployment.yaml
kubectl apply -f postgres-primary-service.yaml
```

#### 2. Configure Primary for Replication
```sql
-- Connect to primary database
CREATE USER replicator REPLICATION LOGIN PASSWORD 'secure_password';
```

#### 3. Deploy Read Replicas
```bash
kubectl apply -f postgres-read-replica-deployment.yaml
kubectl apply -f postgres-read-service.yaml
```

#### 4. Configure Application
```yaml
# application-config.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-database-config
data:
  database.yaml: |
    database:
      primary:
        host: postgres-primary-service.database.svc.cluster.local
        port: "5432"
      read_replicas:
        host: postgres-read-service.database.svc.cluster.local
        port: "5432"
```

#### 5. Deploy Monitoring
```yaml
# postgres-exporter.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: postgres-exporter
spec:
  replicas: 1
  selector:
    matchLabels:
      app: postgres-exporter
  template:
    metadata:
      labels:
        app: postgres-exporter
    spec:
      containers:
      - name: postgres-exporter
        image: prometheuscommunity/postgres-exporter
        env:
        - name: DATA_SOURCE_NAME
          value: "postgresql://monitor:password@postgres-primary-service:5432/postgres?sslmode=disable"
```

## Application Integration

### Database Manager Implementation

For your bike-service, you could modify the database connection:

```go
// database/connection.go
type DatabaseManager struct {
    primaryDB   *sql.DB
    readReplicas []*sql.DB
    currentRead  int
}

func (dm *DatabaseManager) GetWriteDB() *sql.DB {
    return dm.primaryDB
}

func (dm *DatabaseManager) GetReadDB() *sql.DB {
    // Simple round-robin load balancing
    db := dm.readReplicas[dm.currentRead]
    dm.currentRead = (dm.currentRead + 1) % len(dm.readReplicas)
    return db
}

func NewDatabaseManager(config DatabaseConfig) (*DatabaseManager, error) {
    // Initialize primary connection
    primaryDB, err := sql.Open("postgres", config.Primary.ConnectionString())
    if err != nil {
        return nil, err
    }

    // Initialize read replica connections
    var readReplicas []*sql.DB
    for _, replica := range config.ReadReplicas {
        db, err := sql.Open("postgres", replica.ConnectionString())
        if err != nil {
            return nil, err
        }
        readReplicas = append(readReplicas, db)
    }

    return &DatabaseManager{
        primaryDB:    primaryDB,
        readReplicas: readReplicas,
        currentRead:  0,
    }, nil
}
```

## Health Checks and Monitoring

### Monitoring Configuration

```yaml
# monitoring-config.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: postgres-monitoring
data:
  queries.yaml: |
    pg_replication_lag:
      query: "SELECT CASE WHEN pg_is_in_recovery() THEN extract(epoch from now() - pg_last_xact_replay_timestamp()) ELSE 0 END AS lag"
      metrics:
        - lag:
            usage: "GAUGE"
            description: "Replication lag behind master in seconds"
    
    pg_database_size:
      query: "SELECT pg_database_size(current_database()) as size_bytes"
      metrics:
        - size_bytes:
            usage: "GAUGE"
            description: "Database size in bytes"
    
    pg_connections:
      query: "SELECT count(*) as connections FROM pg_stat_activity WHERE state = 'active'"
      metrics:
        - connections:
            usage: "GAUGE"
            description: "Number of active connections"
```

### Health Check Endpoints

```go
// health/database.go
func (dm *DatabaseManager) HealthCheck() map[string]interface{} {
    result := make(map[string]interface{})
    
    // Check primary database
    if err := dm.primaryDB.Ping(); err != nil {
        result["primary"] = map[string]interface{}{
            "status": "unhealthy",
            "error":  err.Error(),
        }
    } else {
        result["primary"] = map[string]interface{}{
            "status": "healthy",
        }
    }
    
    // Check read replicas
    replicaStatus := make([]map[string]interface{}, len(dm.readReplicas))
    for i, replica := range dm.readReplicas {
        if err := replica.Ping(); err != nil {
            replicaStatus[i] = map[string]interface{}{
                "status": "unhealthy",
                "error":  err.Error(),
            }
        } else {
            replicaStatus[i] = map[string]interface{}{
                "status": "healthy",
            }
        }
    }
    result["read_replicas"] = replicaStatus
    
    return result
}
```

## Best Practices

### 1. Configuration Management
- Use environment variables for sensitive data
- Implement configuration validation
- Support hot-reloading of non-sensitive configurations
- Use Kubernetes secrets for database credentials

### 2. Connection Management
- Implement proper connection pooling
- Set appropriate connection timeouts
- Use circuit breakers for database connections
- Monitor connection pool metrics

### 3. Monitoring and Alerting
- Monitor replication lag
- Track database performance metrics
- Set up alerts for failover scenarios
- Log all database operations for audit trails

### 4. Security
- Use SSL/TLS for all database connections
- Implement proper authentication and authorization
- Regular security updates and patches
- Network segmentation for database access

### 5. Backup and Recovery
- Implement automated backup strategies
- Test recovery procedures regularly
- Use point-in-time recovery capabilities
- Store backups in multiple locations

## Architecture Benefits

This deployment strategy provides:

- **High Availability**: Multiple read replicas for load distribution
- **Scalability**: Easy to add more replicas as needed
- **Performance**: Read operations distributed across replicas
- **Monitoring**: Built-in health checks and metrics collection
- **Configuration Management**: Environment-specific configurations
- **Service Discovery**: Kubernetes-native service resolution
- **Fault Tolerance**: Automatic failover capabilities
- **Security**: Encrypted connections and proper authentication

## Conclusion

This comprehensive approach ensures a robust, scalable, and maintainable PostgreSQL cluster deployment that can handle production workloads while providing the flexibility to scale and adapt to changing requirements.