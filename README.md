# Kubernetes Experiments - Observability Stack

This repository contains a complete observability stack with Grafana for visualization, Loki for log aggregation, and a sample Go microservice (bike-service) with integrated logging.

## 🏗️ Architecture Overview

The stack includes:
- **Grafana** (Port 3000): Web-based analytics and monitoring platform
- **Loki**: Distributed log aggregation system with microservices architecture
  - **Gateway** (Port 3100): Nginx proxy for load balancing
  - **Read Service** (Port 3201): Handles log queries
  - **Write Service** (Port 3202): Handles log ingestion
  - **Backend Service**: Handles compaction and indexing
- **Alloy** (Port 12345): Modern log collection agent (replaces Promtail)
- **MinIO**: S3-compatible object storage for Loki data persistence
- **Bike Service** (Port 8080): Sample Go microservice with Loki integration
- **flog**: Fake log generator for testing

## 🚀 Quick Start

### Prerequisites
- Docker and Docker Compose installed
- Ports 3000, 3100, 3201, 3202, 8080, and 12345 available

### 1. Start the Complete Stack
```bash
# Clone and navigate to the repository
git clone <repository-url>
cd k8-experiments

# Start all services
docker compose up -d
```

### 2. Verify Services
```bash
# Check all services are running
docker compose ps

# Test individual services
curl http://localhost:3000/api/health  # Grafana
curl http://localhost:3100/            # Loki Gateway (should return "OK")
curl http://localhost:8080/ping        # Bike Service (should return {"message":"pong"})
```

### 3. Access Grafana Dashboard
- **URL**: http://localhost:3000
- **Authentication**: Anonymous access enabled (Admin role)
- **Datasources**: Pre-configured with Loki connections

## 📊 Using the Stack

### Grafana Dashboard Access
1. Open http://localhost:3000 in your browser
2. Navigate to **"Explore"** in the left sidebar
3. Select **"Loki"** datasource from the dropdown
4. Use LogQL queries to explore logs

### Sample LogQL Queries

```logql
# View all logs from bike-service
{service="bike-service"}

# View all container logs from Docker
{container=~".+"}

# Filter logs by level
{service="bike-service"} |= "INFO"

# View fake logs from flog service
{container="k8-experiments-flog-1"}

# Count log entries per minute
count_over_time({service="bike-service"}[1m])

# Parse JSON logs and filter by level
{service="bike-service"} | json | level="info"
```

### Testing Log Generation

```bash
# Generate some bike-service logs
curl http://localhost:8080/ping
curl http://localhost:8080/ping
curl http://localhost:8080/ping

# View bike-service logs in real-time
docker compose logs -f bike-service
```

## 🔧 Configuration Details

### Bike Service Integration
The bike-service demonstrates how to integrate a Go application with Loki:

- **Loki Client**: Custom implementation in [`bike-service/logger/loki.go`](bike-service/logger/loki.go)
- **Tenant ID**: Uses "bike-service" as tenant for log separation
- **Labels**: Automatically adds service name and log level
- **Format**: Sends structured JSON logs to Loki

### Multi-Tenant Setup
The stack supports multiple tenants:
- **tenant1**: Default tenant for system logs
- **bike-service**: Dedicated tenant for the bike-service application

### Data Persistence
- **Loki Data**: Stored in MinIO buckets (`loki-data`, `loki-ruler`)
- **MinIO Data**: Persisted in `./grafana/.data/minio/`
- **Grafana Config**: Auto-generated datasource configuration

## 🛠️ Development Workflow

### Adding New Services
To integrate additional services with Loki logging:

1. **Add to docker-compose.yaml**:
```yaml
your-service:
  build: ./your-service
  environment:
    - LOKI_URL=http://gateway:3100
  depends_on:
    - gateway
  networks:
    - loki
```

2. **Implement Loki logging** (for Go services):
```go
import "your-project/logger"

func main() {
    log := logger.SetupLogger("http://gateway:3100", "your-service")
    log.Info("Service started")
}
```

### Custom Dashboards
1. Access Grafana at http://localhost:3000
2. Navigate to **"+"** → **"Dashboard"**
3. Add panels with LogQL queries
4. Save and share dashboards

### Log Parsing and Alerting
```logql
# Example: Alert on error logs
count_over_time({service="bike-service"} |= "ERROR" [5m]) > 0
```

## 📋 Service Endpoints

| Service | Internal URL | External URL | Purpose |
|---------|-------------|--------------|---------|
| Grafana | http://grafana:3000 | http://localhost:3000 | Dashboard UI |
| Loki Gateway | http://gateway:3100 | http://localhost:3100 | Log API endpoint |
| Loki Read | http://read:3100 | http://localhost:3201 | Query service |
| Loki Write | http://write:3100 | http://localhost:3202 | Ingestion service |
| Bike Service | http://bike-service:8080 | http://localhost:8080 | Sample microservice |
| Alloy | http://alloy:12345 | http://localhost:12345 | Log collector UI |

## 🔍 Troubleshooting

### Common Issues

1. **Port Conflicts**:
   ```bash
   # Check what's using the ports
   netstat -tulpn | grep -E ':(3000|3100|8080)'
   
   # Stop conflicting services or modify docker-compose.yaml ports
   ```

2. **Service Health Checks**:
   ```bash
   # Check service status
   docker compose ps
   
   # View service logs
   docker compose logs grafana
   docker compose logs bike-service
   docker compose logs gateway
   ```

3. **Log Ingestion Issues**:
   ```bash
   # Check Loki write service
   docker compose logs write
   
   # Check Alloy logs
   docker compose logs alloy
   
   # Verify MinIO is healthy
   docker compose logs minio
   ```

4. **Grafana Datasource Issues**:
   ```bash
   # Check datasource configuration
   curl http://localhost:3000/api/datasources
   
   # Test Loki connectivity from Grafana container
   docker compose exec grafana curl http://gateway:3100/
   ```

### Viewing Logs
```bash
# All services
docker compose logs

# Specific service
docker compose logs bike-service

# Follow logs in real-time
docker compose logs -f bike-service

# Last 100 lines
docker compose logs --tail=100 bike-service
```

## 🧹 Cleanup

### Stop Services
```bash
# Stop all services (keeps data)
docker compose down

# Stop and remove volumes (WARNING: Deletes all data)
docker compose down -v

# Remove images as well
docker compose down -v --rmi all
```

### Reset Everything
```bash
# Complete cleanup
docker compose down -v --rmi all
rm -rf grafana/.data/
docker system prune -f
```

## 🚀 Next Steps

1. **Custom Metrics**: Add Prometheus for metrics collection
2. **Alerting**: Configure Grafana alerts based on log patterns
3. **Dashboards**: Create custom dashboards for your applications
4. **Scaling**: Deploy to Kubernetes for production use
5. **Security**: Add authentication and TLS encryption

## 📚 Useful Resources

- [Grafana Documentation](https://grafana.com/docs/)
- [Loki Documentation](https://grafana.com/docs/loki/)
- [LogQL Query Language](https://grafana.com/docs/loki/latest/logql/)
- [Grafana Alloy Documentation](https://grafana.com/docs/alloy/)

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test with the full stack
5. Submit a pull request

---

**Happy Logging! 📊🔍**