# Grafana and Loki Stack Setup

This repository contains a complete observability stack with Grafana for visualization and Loki for log aggregation, along with supporting services.

## Architecture Overview

The stack includes:
- **Grafana**: Web-based analytics and monitoring platform
- **Loki**: Log aggregation system
- **Alloy**: Log collection agent (replaces Promtail)
- **MinIO**: S3-compatible object storage for Loki data
- **Nginx Gateway**: Load balancer and proxy for Loki services
- **flog**: Fake log generator for testing

## Services and Ports

| Service | Port | Description |
|---------|------|-------------|
| Grafana | 3000 | Web UI for dashboards and visualization |
| Loki Gateway | 3100 | Main Loki API endpoint |
| Loki Read | 3201 | Read-only Loki instance |
| Loki Write | 3202 | Write-only Loki instance |
| Alloy | 12345 | Log collection agent |
| MinIO | Dynamic | S3-compatible storage backend |

## Quick Start

1. **Start the stack:**
   ```bash
   cd grafana
   docker compose up -d
   ```

2. **Verify all services are running:**
   ```bash
   docker compose ps
   ```

3. **Access Grafana:**
   - URL: http://localhost:3000
   - Authentication: Anonymous access enabled (Admin role)

4. **Test Loki connectivity:**
   ```bash
   curl http://localhost:3100/
   # Should return: OK
   ```

## Configuration Details

### Grafana Configuration
- **Anonymous Access**: Enabled with Admin role
- **Datasource**: Loki is pre-configured as the default datasource
- **URL**: Points to `http://gateway:3100` (internal Docker network)
- **Tenant**: Uses `tenant1` via `X-Scope-OrgID` header

### Loki Configuration
- **Architecture**: Microservices mode with separate read/write/backend components
- **Storage**: MinIO S3-compatible backend
- **Schema**: v13 with TSDB store
- **Replication**: Factor of 1 (suitable for development)

### Alloy Configuration
- **Log Collection**: Monitors all Docker containers
- **Target**: Sends logs to Loki gateway at `http://gateway:3100/loki/api/v1/push`
- **Labels**: Automatically adds container names as labels

## Usage Examples

### Querying Logs via API
```bash
# Query logs with tenant header
curl -G http://localhost:3100/loki/api/v1/query_range \
  -H "X-Scope-OrgID: tenant1" \
  --data-urlencode 'query={container="grafana-flog-1"}' \
  --data-urlencode 'start=1h'
```

### Grafana Dashboard Access
1. Open http://localhost:3000
2. Navigate to "Explore" in the left sidebar
3. Select "Loki" datasource
4. Use LogQL queries like: `{container="grafana-flog-1"}`

## Integration with Applications

### Go Application (like bike-service)
To integrate your Go application with this Loki stack:

1. **Install Loki Go client:**
   ```bash
   go get github.com/grafana/loki-client-go/loki
   ```

2. **Configure logging in your application:**
   ```go
   import (
       "github.com/grafana/loki-client-go/loki"
       "github.com/sirupsen/logrus"
   )
   
   // Configure Loki client
   config := loki.Config{
       URL: "http://localhost:3100/loki/api/v1/push",
       TenantID: "tenant1",
   }
   ```

### Docker Container Logs
All Docker containers are automatically monitored by Alloy and their logs are sent to Loki with labels:
- `container`: Container name
- `image`: Docker image name
- Additional Docker metadata

## Troubleshooting

### Common Issues

1. **Port Conflicts:**
   - If ports 3000, 3100, 3201, or 3202 are in use, modify the `docker-compose.yaml` file
   - Update the port mappings in the `ports` section of each service

2. **Service Health Checks:**
   ```bash
   # Check Grafana health
   curl http://localhost:3000/api/health
   
   # Check Loki gateway
   curl http://localhost:3100/
   
   # Check all service status
   docker compose ps
   ```

3. **Log Ingestion Issues:**
   - Verify Alloy is running: `docker compose logs alloy`
   - Check Loki write service: `docker compose logs write`
   - Ensure MinIO is healthy: `docker compose logs minio`

### Viewing Logs
```bash
# View logs for specific services
docker compose logs grafana
docker compose logs loki-read
docker compose logs loki-write
docker compose logs alloy
```

## Data Persistence

- **MinIO Data**: Stored in `./.data/minio/` directory
- **Grafana Data**: Stored in Docker volumes
- **Loki Data**: Stored in MinIO buckets (`loki-data`, `loki-ruler`)

## Stopping the Stack

```bash
# Stop all services
docker compose down

# Stop and remove volumes (WARNING: This will delete all data)
docker compose down -v
```

## Next Steps

1. **Custom Dashboards**: Create custom Grafana dashboards for your applications
2. **Alerting**: Configure Grafana alerts based on log patterns
3. **Log Parsing**: Use LogQL to parse and filter logs effectively
4. **Application Integration**: Integrate your applications to send logs directly to Loki

## LogQL Examples

```logql
# View all logs from flog container
{container="grafana-flog-1"}

# Filter logs by level
{container="grafana-flog-1"} |= "ERROR"

# Count log entries per minute
count_over_time({container="grafana-flog-1"}[1m])

# Parse JSON logs
{container="grafana-flog-1"} | json | level="error"
```

This setup provides a robust foundation for log aggregation and monitoring in your Kubernetes experiments environment.