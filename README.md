# go-primary-stack

A small, container-ready Go REST API service with a Microsoft-style service layout.

## Structure

- `cmd/server` - application entry point
- `internal/config` - environment configuration
- `internal/handler` - HTTP handlers
- `internal/server` - router and HTTP server lifecycle

## Run locally

```powershell
go run ./cmd/server
```

The API listens on `http://localhost:8080` by default.

## Endpoints

- `GET /healthz` - process health
- `GET /readyz` - readiness health
- `GET /hello` - returns `{"text":"Hello"}`
- `GET /api/v1/status` - service status

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `APP_PORT` | `8080` | HTTP listen port |
| `APP_HOST` | `0.0.0.0` | HTTP listen host |
| `SERVICE_NAME` | `go-primary-stack` | Service name reported by the status endpoint |

## Test

```powershell
go test ./...
```

## Docker

```powershell
docker build -t go-primary-stack:latest .
docker run --rm -p 8080:8080 go-primary-stack:latest
```
