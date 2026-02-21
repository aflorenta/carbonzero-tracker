# Integration Tests

This directory contains integration tests that verify the interaction with external infrastructure (Postgres, Redis).

## Prerequisites

- **Postgres**: Running instance (default: localhost:5432)
- **Redis**: Running instance (default: localhost:6379)

## Configuration

You can configure the connection details using environment variables:

| Variable | Default | Description |
|---|---|---|
| `DB_HOST` | localhost | Postgres Host |
| `DB_PORT` | 5432 | Postgres Port |
| `DB_USER` | postgres | Postgres User |
| `DB_PASSWORD` | postgres | Postgres Password |
| `DB_NAME` | carbonzero | Postgres Database Name |
| `REDIS_ADDR` | localhost:6379 | Redis Address |
| `REDIS_PASSWORD` | "" | Redis Password |

## Running Tests

Run the tests from the `backend` directory:

```bash
go test -v ./tests/integration/...
```
