# DCompute

Distributed serverless compute marketplace. Developers submit jobs, worker nodes execute them inside Firecracker microVMs, and results are returned via API.

## Architecture

```
Developer CLI ──► API Server ──► PostgreSQL (job metadata)
                      │
                      ▼
                 Redis Queue
                      │
                      ▼
               Worker Agent ──► Firecracker microVM
```

**Components:**

- **API Server** — accepts job submissions, stores metadata, returns results
- **Redis Queue** — pending job IDs for workers to pull
- **Worker Agent** — dequeues jobs, launches Firecracker VMs, captures output
- **CLI** — developer-facing tool to submit jobs and check status

## Prerequisites

- Go 1.24+
- Docker & Docker Compose (for Redis + PostgreSQL)
- Firecracker binary (for production worker execution)

## Quick Start

### 1. Start infrastructure

```bash
docker-compose up -d
```

This starts Redis on port 6379 and PostgreSQL on port 5432.

### 2. Build binaries

```bash
go build -o bin/api    ./cmd/api
go build -o bin/worker ./cmd/worker
go build -o bin/compute ./cmd/compute
```

### 3. Start the API server

```bash
./bin/api
```

The server listens on `:8080` by default. Database migrations run automatically on startup.

### 4. Start a worker

```bash
./bin/worker
```

If Firecracker kernel/rootfs images aren't found at the configured paths, the worker falls back to host execution (suitable for development).

### 5. Submit a job

```bash
./bin/compute submit --image python:3.11 --command "python script" --file script.py
```

Or via curl:

```bash
curl -X POST http://localhost:8080/jobs \
  -H 'Content-Type: application/json' \
  -d '{"image":"python:3.11","command":"echo hello","code":""}'
```

### 6. Check job status

```bash
./bin/compute status <job_id>
```

### 7. View logs

```bash
./bin/compute logs <job_id>
```

## API Reference

| Method | Endpoint          | Description              |
|--------|-------------------|--------------------------|
| POST   | `/jobs`           | Submit a new job         |
| GET    | `/jobs/{id}`      | Get job status + result  |
| GET    | `/jobs/{id}/logs` | Get job logs             |

**POST /jobs** request body:

```json
{
  "image": "python:3.11",
  "command": "python script",
  "code": "print('hello world')"
}
```

**POST /jobs** response:

```json
{
  "job_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**GET /jobs/{id}** response:

```json
{
  "status": "completed",
  "result": "hello world\n"
}
```

## Configuration

All settings are controlled via environment variables:

| Variable            | Default                                                              | Description                   |
|---------------------|----------------------------------------------------------------------|-------------------------------|
| `API_ADDR`          | `:8080`                                                              | API server listen address     |
| `REDIS_ADDR`        | `localhost:6379`                                                     | Redis server address          |
| `DATABASE_URL`      | `postgres://dcompute:dcompute@localhost:5432/dcompute?sslmode=disable` | PostgreSQL connection string  |
| `JOB_TIMEOUT`       | `30s`                                                                | Maximum job execution time    |
| `KERNEL_IMAGE_PATH` | `/var/lib/dcompute/vmlinux`                                          | Firecracker kernel image      |
| `ROOTFS_IMAGE_PATH` | `/var/lib/dcompute/rootfs.ext4`                                      | Firecracker root filesystem   |
| `DCOMPUTE_API`      | `http://localhost:8080`                                              | API URL (CLI only)            |

## Firecracker Setup

For production worker execution, you need:

1. A Linux kernel image (`vmlinux`) compiled for Firecracker
2. A root filesystem image (`rootfs.ext4`) with your base tools installed

Place them at the configured paths or set `KERNEL_IMAGE_PATH` and `ROOTFS_IMAGE_PATH`.

Without these files, the worker uses a host fallback executor (runs commands directly via `sh`) which is only suitable for development and testing.

## Project Structure

```
cmd/
  api/        API server entrypoint
  worker/     Worker agent entrypoint
  compute/    CLI tool entrypoint
internal/
  api/        HTTP router and handlers
  config/     Environment-based configuration
  models/     Data types and request/response structs
  queue/      Redis job queue
  store/      PostgreSQL persistence layer
  worker/     Worker loop and Firecracker executor
migrations/   SQL migration files
```

## Job Lifecycle

1. Developer submits job via CLI or API
2. API server stores job in PostgreSQL (status: `pending`) and pushes ID to Redis
3. Worker pops job ID from Redis, fetches details from PostgreSQL
4. Worker updates status to `running` and launches Firecracker VM (or fallback)
5. VM executes the command, worker captures stdout/stderr
6. Worker updates job to `completed` or `failed` with results
7. Developer queries status/logs via CLI or API
