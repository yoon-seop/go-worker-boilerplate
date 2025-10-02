# Go Worker Boilerplate

A production-ready worker boilerplate built with **Go 1.25.1**.  
Supports pluggable queues (Memory, Redis, kafka, rabbitmq ... etc), structured logging, observability, and retry policies.

---

## Requirements
- Go 1.25.1
---

## Getting Started

### Clone & Install
```bash
git clone https://github.com/your-org/go-worker-boilerplate.git
cd go-worker-boilerplate
go mod tidy
```

---

### Configuration
Set up environment variables and YAML config.

Example `configs/config.development.yaml`:
```yaml
env: "development"

worker:
  size: 4
server:
  http_addr: ":8080"

queue:
  driver: "redis"
  redis:
    addr: "localhost:6379"
    password: ""
    db: 0
    list_key: "jobs:default"
    brpop_timeout_sec: 5
```

## Makefile Usage

This project provides a `Makefile` for simplified commands.  
You can run the worker directly with different environments using `APP_ENV`.

### Run locally
```bash
make run APP_ENV=development