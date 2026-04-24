# Bike Service

## Run in Local

```bash
# Install dependencies
go mod tidy

# Build the binary
go build -o bike-service .

# Run the binary
./bike-service

# Test the service
curl -X GET http://localhost:8080/ping
```

## Running in Docker

```bash
# Build the Docker image
docker build -t bike-service-app:v1.0 .

# Run the container
docker run -d -p 8080:8080 --name bike-service-container bike-service-app:v1.0

# Test the service
curl -X GET http://localhost:8080/ping

# Stop the container
docker stop bike-service-container

# Remove the container
docker rm bike-service-container