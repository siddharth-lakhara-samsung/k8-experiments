# Multi-stage build for Go application

# Stage 1: Build stage
FROM golang:1.23.1-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bike-service .

# Stage 2: Runtime stage
FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/bike-service .

EXPOSE 8080
CMD ["./bike-service"]