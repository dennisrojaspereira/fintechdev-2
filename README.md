# Fintech Multilang Sample (Go, Java, C#, Node.js, PHP) + Postgres + Docker Compose

This repo contains the **same minimal API** implemented in five languages, all running via **Docker Compose** and connecting to the same **PostgreSQL** instance.

## Endpoints (all services)
- `GET /health` -> `{ "status": "ok" }`
- `POST /pix` -> creates a `pix_payments` record and returns `{ id, amount, status }`

## Quick start
```bash
docker compose up --build
```

Then test (choose a service port):
- Go: `http://localhost:8081/health`
- Java: `http://localhost:8082/health`
- C#: `http://localhost:8083/health`
- Node: `http://localhost:8084/health`
- PHP: `http://localhost:8085/health`

Create a Pix payment:
```bash
curl -s -X POST http://localhost:8081/pix \
  -H 'Content-Type: application/json' \
  -d '{"amount": 123.45}' | jq
```

## Database
Postgres is exposed on `localhost:5432` with:
- user: `fintech`
- password: `fintech`
- db: `fintech`

Schema is initialized from `db/init.sql`.
