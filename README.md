# simple-gateway

A small API gateway written in Go. It reverse-proxies requests by path prefix to backend services, with API key auth, per-IP rate limiting, round-robin load balancing and background health checks.

## Features
- Route table loaded from `routes.json`
- `X-API-Key` authentication (`/health` stays open)
- Per-IP rate limiting (60 requests per minute)
- Round-robin load balancing that skips unhealthy backends
- Request logging, server timeouts and graceful shutdown

## Configuration
`routes.json` maps a public path prefix to one or more backends:

```json
[
  { "prefix": "/users",  "targets": ["http://localhost:9001", "http://localhost:9003"] },
  { "prefix": "/orders", "targets": ["http://localhost:9002"] }
]
```

Backends should answer `GET /health` with a status below 500.

The API key is read from the `GATEWAY_API_KEY` environment variable.

## Run it
```bash
go run ./mock 9001    # terminal 1
go run ./mock 9002    # terminal 2
go run ./mock 9003    # terminal 3
GATEWAY_API_KEY=secret123 go run .    # terminal 4
```

## Try it
```bash
curl localhost:8080/health
curl -H "X-API-Key: secret123" localhost:8080/users/42
```

## Test
```bash
go test ./...
```