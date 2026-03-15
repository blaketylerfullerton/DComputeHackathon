#!/usr/bin/env bash
set -euo pipefail

DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$DIR"

cleanup() {
    echo ""
    echo "Shutting down..."
    [ -n "${API_PID:-}" ] && kill "$API_PID" 2>/dev/null && echo "Stopped API server"
    [ -n "${WORKER_PID:-}" ] && kill "$WORKER_PID" 2>/dev/null && echo "Stopped worker"
    wait 2>/dev/null
    echo "Done."
}
trap cleanup EXIT INT TERM

# --- 1. Start infrastructure (Redis + Postgres) ---
echo "==> Starting Redis + PostgreSQL..."
# Start only postgres from compose; skip redis if port 6379 is already in use
if redis-cli ping &>/dev/null; then
    echo "    Redis already running, skipping."
    docker compose up -d postgres 2>/dev/null || true
else
    docker compose up -d 2>/dev/null || docker-compose up -d 2>/dev/null
fi
sleep 2

# --- 2. Build binaries if needed ---
if [ ! -f bin/api ] || [ ! -f bin/worker ]; then
    echo "==> Building binaries..."
    mkdir -p bin
    go build -o bin/api    ./cmd/api
    go build -o bin/worker ./cmd/worker
    go build -o bin/compute ./cmd/compute
fi

# --- 3. Wait for Postgres to be ready ---
echo "==> Waiting for PostgreSQL..."
for i in $(seq 1 30); do
    if docker compose exec -T postgres pg_isready -U dcompute -q 2>/dev/null; then
        break
    fi
    sleep 1
done

# --- 4. Start API server ---
echo "==> Starting API server on :8080..."
./bin/api &
API_PID=$!
sleep 1

# --- 5. Start worker ---
echo "==> Starting worker..."
./bin/worker &
WORKER_PID=$!
sleep 1

echo ""
echo "============================================"
echo "  DCompute is running!"
echo ""
echo "  API:    http://localhost:8080"
echo "  Worker: active (PID $WORKER_PID)"
echo ""
echo "  Test it:"
echo "    curl -X POST http://localhost:8080/jobs \\"
echo "      -H 'Content-Type: application/json' \\"
echo "      -d '{\"image\":\"python:3.11\",\"command\":\"echo hello\",\"code\":\"\"}'"
echo ""
echo "  Press Ctrl+C to stop everything."
echo "============================================"
echo ""

wait
