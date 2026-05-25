# OpenAI API Key Proxy

Reverse proxy with token-based billing/metering for OpenAI-compatible APIs.

## Architecture

```
Client ──→ Proxy (:18585) ──→ Backend API (:8000)
              │
              └── CSV log (usage_log.csv)
```

The proxy validates the API key, forwards the request, parses the response for `usage.total_tokens`, and logs the consumed tokens per user.

## Quick Start

```bash
docker compose up
```

Set environment variables:

| Variable       | Description                        |
|----------------|------------------------------------|
| `BACKEND_URL`  | Upstream OpenAI API URL            |
| `TOKEN_PREFIX` | Prefix stripped from Bearer token  |

Or build manually:

```bash
go build -o openaiapikeyproxy ./cmd/openaiapikeyproxy
./openaiapikeyproxy --configfile configs/config.json
```

## Configuration

`config.json` supports environment variable substitution (`"$VAR_NAME"`).

```json
{
  "Port": "18585",
  "AdminPort": "28585",
  "Backend": "http://192.168.1.208:8000",
  "TokenPrefix": "neurlang-online-",
  "UsageLogFile": "usage_log.csv",
  "UserAccounts": [
    {"Name": "neurlang", "Token": "00000000-0000-0000-0000-000000000000"}
  ]
}
```

| Field          | Description                              |
|----------------|------------------------------------------|
| `Port`         | HTTP proxy port                          |
| `AdminPort`    | Admin API port                           |
| `Backend`      | Upstream API base URL                    |
| `TokenPrefix`  | Prefix to strip from `Authorization` header |
| `UsageLogFile` | Path to CSV billing log                  |
| `UserAccounts` | User-to-token mappings                   |

Config files can be passed via `--configfile` (repeatable) or `--configdir`.

## Billing Flow

1. Extract token from `Bearer <prefix><token>` header
2. Validate token against configured user accounts
3. Begin billing session
4. Forward POST request to backend
5. Parse response for `usage.total_tokens` (supports both streaming SSE and JSON)
6. Log `timestamp,user,tokens` to CSV
7. Return `402 Payment Required` if zero tokens consumed (billing avoided)

## API Endpoints

| Route              | Type    | Description             |
|--------------------|---------|-------------------------|
| `GET /v1/*`        | Proxy   | Forward to backend      |
| `GET /api/*`       | Admin   | Admin management        |
| `GET /favicon.ico` | Static  | Reverse-proxied icon    |
| `GET /static/*`    | Static  | Frontend assets         |
| `GET /*`           | Static  | Frontend HTML           |

## Docker

Multi-stage build to scratch image.

```dockerfile
FROM golang:1.25-alpine AS builder
FROM scratch
```

## License

MIT
