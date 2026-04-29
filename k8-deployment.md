# Kubernetes Deployment Plan: Bike Service with Logger Sidecar

## 🏗️ Architecture Overview

This plan outlines the Kubernetes deployment for a scalable bike service with integrated logging, designed to handle heavy load with proper observability.

### Current State Analysis
- **Bike Service**: Go-based microservice with Loki logging integration
- **Current Setup**: Docker Compose with full observability stack (Grafana, Loki, MinIO)
- **Service Port**: 8080
- **Logging**: Direct integration with Loki via HTTP client

### Target Kubernetes Architecture

```mermaid
graph TB
    subgraph "External Traffic"
        Client[Client Requests]
    end
    
    subgraph "Kubernetes Cluster"
        subgraph "Load Balancer Layer"
            NginxLB[Nginx Load Balancer<br/>1 replica]
            NginxSvc[Nginx Service<br/>ClusterIP]
        end
        
        subgraph "Application Layer"
            subgraph "Bike Service Pod 1"
                BS1[Bike Service<br/>Container]
                LS1[Logger Sidecar<br/>Container]
                BS1 -.-> LS1
            end
            
            subgraph "Bike Service Pod 2"
                BS2[Bike Service<br/>Container]
                LS2[Logger Sidecar<br/>Container]
                BS2 -.-> LS2
            end
            
            subgraph "Bike Service Pod 3"
                BS3[Bike Service<br/>Container]
                LS3[Logger Sidecar<br/>Container]
                BS3 -.-> LS3
            end
            
            subgraph "Bike Service Pod 4"
                BS4[Bike Service<br/>Container]
                LS4[Logger Sidecar<br/>Container]
                BS4 -.-> LS4
            end
            
            subgraph "Bike Service Pod 5"
                BS5[Bike Service<br/>Container]
                LS5[Logger Sidecar<br/>Container]
                BS5 -.-> LS5
            end
            
            BikeSvc[Bike Service<br/>ClusterIP Service]
        end
        
        subgraph "Logging Infrastructure"
            LoggerDep[Central Logger Service<br/>1 replica]
            LoggerSvc[Logger Service<br/>ClusterIP]
        end
    end
    
    Client --> NginxLB
    NginxLB --> BikeSvc
    BikeSvc --> BS1
    BikeSvc --> BS2
    BikeSvc --> BS3
    BikeSvc --> BS4
    BikeSvc --> BS5
    
    LS1 --> LoggerSvc
    LS2 --> LoggerSvc
    LS3 --> LoggerSvc
    LS4 --> LoggerSvc
    LS5 --> LoggerSvc
    
    LoggerSvc --> LoggerDep
```

## 📋 Deployment Components

### 1. Bike Service Deployment
- **Replicas**: 5 (for high availability and load distribution)
- **Pattern**: Sidecar with logger container
- **Resource Allocation**: 
  - Bike Service: 200m CPU, 256Mi memory (request), 500m CPU, 512Mi memory (limit)
  - Logger Sidecar: 100m CPU, 128Mi memory (request), 200m CPU, 256Mi memory (limit)

### 2. Central Logger Service
- **Replicas**: 1 (single instance as requested)
- **Purpose**: Centralized log aggregation and processing
- **Resource Allocation**: 300m CPU, 512Mi memory (request), 1000m CPU, 1Gi memory (limit)

### 3. Nginx Load Balancer
- **Replicas**: 1 (can be scaled if needed)
- **Purpose**: Load balancing across bike service instances
- **Configuration**: Round-robin load balancing with health checks
- **Resource Allocation**: 100m CPU, 128Mi memory (request), 200m CPU, 256Mi memory (limit)

## 🔧 Technical Implementation Details

### Sidecar Pattern Implementation
Each bike service pod will contain two containers:

1. **Main Container**: [`bike-service`](bike-service/main.go)
   - Runs the Go application
   - Configured to send logs to localhost (sidecar)
   - Environment: `LOKI_URL=http://localhost:3100`

2. **Sidecar Container**: Logger service
   - Lightweight Loki instance or log forwarder
   - Receives logs from main container
   - Forwards to central logger service
   - Shared volume for log files if needed

### Service Communication
- **External → Nginx**: LoadBalancer/NodePort service
- **Nginx → Bike Service**: ClusterIP service with multiple endpoints
- **Sidecar → Central Logger**: ClusterIP service
- **Health Checks**: Kubernetes liveness and readiness probes

### Configuration Management
- **ConfigMaps**: 
  - Nginx configuration
  - Logger sidecar configuration
  - Application environment variables
- **Secrets**: 
  - Logger authentication (if required)
  - TLS certificates (if HTTPS needed)

## 📦 Kubernetes Manifests Structure

```
k8s-manifests/
├── namespace.yaml
├── configmaps/
│   ├── nginx-config.yaml
│   └── logger-config.yaml
├── deployments/
│   ├── bike-service-deployment.yaml
│   ├── logger-service-deployment.yaml
│   └── nginx-deployment.yaml
├── services/
│   ├── bike-service-service.yaml
│   ├── logger-service-service.yaml
│   └── nginx-service.yaml
└── ingress/
    └── nginx-ingress.yaml (optional)
```

## 🚀 Deployment Strategy

### Phase 1: Infrastructure Setup
1. Create namespace: `bike-service-ns`
2. Apply ConfigMaps for configuration
3. Deploy central logger service
4. Verify logger service is running and accessible

### Phase 2: Application Deployment
1. Deploy bike service with sidecar pattern
2. Verify all 5 replicas are running
3. Test internal service communication
4. Validate logging flow from sidecars to central logger

### Phase 3: Load Balancer Setup
1. Deploy nginx load balancer
2. Configure upstream servers (bike service endpoints)
3. Apply service and ingress configurations
4. Test external access and load distribution

### Phase 4: Validation & Monitoring
1. Perform load testing to verify 5 replicas handle traffic
2. Validate log aggregation from all instances
3. Test failover scenarios (pod restarts)
4. Monitor resource utilization

## 🔍 Key Design Decisions

### Sidecar vs. Centralized Logging
**Chosen**: Sidecar pattern with central aggregation
**Rationale**: 
- Maintains application-level logging control
- Provides redundancy (logs survive individual pod failures)
- Allows for log preprocessing at pod level
- Easier to scale logging independently

### Single Logger Instance
**Implementation**: Central logger service with 1 replica
**Considerations**:
- Single point of failure for log aggregation
- Recommend persistent storage for log data
- Consider implementing log buffering in sidecars
- Future scaling can add read replicas

### Load Balancer Choice
**Chosen**: Nginx as in-cluster load balancer
**Benefits**:
- Consistent with current Docker setup
- Full control over load balancing algorithm
- Can implement custom health checks
- SSL termination capability

## 📊 Resource Planning

### Total Resource Requirements
- **CPU Requests**: 1.5 cores (5×200m + 5×100m + 300m + 100m)
- **CPU Limits**: 4.2 cores (5×500m + 5×200m + 1000m + 200m)
- **Memory Requests**: 2.18 GiB (5×256Mi + 5×128Mi + 512Mi + 128Mi)
- **Memory Limits**: 4.25 GiB (5×512Mi + 5×256Mi + 1Gi + 256Mi)

### Scaling Considerations
- **Horizontal Pod Autoscaler**: Can be configured for bike service based on CPU/memory
- **Vertical Pod Autoscaler**: Recommended for resource optimization
- **Logger Scaling**: Central logger can be scaled to multiple replicas if needed

## 🛡️ High Availability & Resilience

### Pod Distribution
- **Anti-affinity rules**: Spread bike service pods across nodes
- **Node selectors**: Separate logger service from application pods if needed
- **Disruption budgets**: Ensure minimum availability during updates

### Health Checks
- **Liveness probes**: HTTP GET `/ping` endpoint for bike service
- **Readiness probes**: Ensure service is ready to accept traffic
- **Startup probes**: Handle slow-starting containers

### Data Persistence
- **Logger storage**: Persistent volume for central logger
- **Log retention**: Configurable retention policies
- **Backup strategy**: Regular log data backups

## 🔧 Configuration Parameters

### Environment Variables
```yaml
# Bike Service
LOKI_URL: "http://localhost:3100"  # Points to sidecar
SERVICE_PORT: ":8080"

# Logger Sidecar
CENTRAL_LOGGER_URL: "http://logger-service:3100"
LOG_LEVEL: "info"
BUFFER_SIZE: "1000"

# Nginx
UPSTREAM_SERVERS: "bike-service:8080"
HEALTH_CHECK_PATH: "/ping"
```

### Resource Limits (Configurable)
```yaml
# Per bike service pod
requests:
  cpu: "300m"      # 200m + 100m (main + sidecar)
  memory: "384Mi"  # 256Mi + 128Mi
limits:
  cpu: "700m"      # 500m + 200m
  memory: "768Mi"  # 512Mi + 256Mi
```

## 📈 Monitoring & Observability

### Metrics Collection
- **Application metrics**: Expose Prometheus metrics from bike service
- **Infrastructure metrics**: Node and pod resource utilization
- **Load balancer metrics**: Request rate, response times, error rates

### Logging Strategy
- **Structured logging**: JSON format for better parsing
- **Log levels**: Configurable (debug, info, warn, error)
- **Correlation IDs**: Track requests across service instances

### Alerting
- **Service availability**: Alert on pod failures
- **Resource utilization**: CPU/memory thresholds
- **Log errors**: Pattern-based error detection

## 🚦 Deployment Validation

### Pre-deployment Checklist
- [ ] Kubernetes cluster has sufficient resources
- [ ] Docker images are built and accessible
- [ ] ConfigMaps contain correct configuration
- [ ] Network policies allow required communication
- [ ] Storage classes are available for persistent volumes

### Post-deployment Validation
- [ ] All 5 bike service replicas are running
- [ ] Single logger service instance is operational
- [ ] Nginx load balancer distributes traffic evenly
- [ ] Health checks pass for all services
- [ ] Logs are flowing from sidecars to central logger
- [ ] External access works through load balancer

## 🔄 Future Enhancements

### Short-term Improvements
- **Horizontal Pod Autoscaler**: Auto-scale based on load
- **Ingress Controller**: Replace nginx with proper ingress
- **TLS/SSL**: Secure external communications
- **Service Mesh**: Consider Istio for advanced traffic management

---

This plan provides a comprehensive approach to deploying your bike service in Kubernetes with the requested architecture: 5 replicas behind an nginx load balancer, with sidecar logging pattern and a single central logger instance.