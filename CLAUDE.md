# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This project demonstrates a **Saga Pattern implementation** for orchestrating distributed transactions in a microservices architecture. It uses **event sourcing with Redis Streams** for inter-service communication and implements both forward transaction steps and compensating actions.

## Architecture

### Core Components

**Microservices:**
- **Order Service** (`cmd/order-service/`) - Manages order lifecycle, exposes REST API on port 8080
- **Payment Service** (`cmd/payment-service/`) - Handles payment processing and refunds on port 8081  
- **Inventory Service** (`cmd/inventory-service/`) - Manages stock reservation and release
- **Saga Orchestrator** (`cmd/order-saga-orchestrator-service/`) - Coordinates distributed transactions on port 8090
- **Elasticsearch Service** (`cmd/elasticsearch-service/`) - Optional indexing service

**Infrastructure:**
- **MySQL** (port 3307) - Persistent storage with databases: `orders_db_saga`, `payments_db_saga`
- **Redis Streams** (port 6380) - Event streaming and message queues
- **MongoDB** (port 27018) - Document storage for inventory
- **Elasticsearch** (port 9201/9301) - Search and analytics
- **Kong API Gateway** (ports 8000/8001) - API management and routing
- **Grafana + Loki** - Observability stack (ports 3000/3100)

### Communication Pattern

Services communicate via **Redis Streams** using event-driven architecture:

**Event Streams** (Services → Orchestrator):
- `order_events_saga` - Order creation events
- `payment_reply_events_saga` - Payment processing results  
- `inventory_reply_events_saga` - Stock reservation results
- `es_reply_events_saga` - Elasticsearch indexing results

**Command Streams** (Orchestrator → Services):
- `payment_commands_saga` - Payment processing commands
- `inventory_commands_saga` - Stock management commands
- `order_mgmt_commands_saga` - Order status update commands
- `es_commands_saga` - Elasticsearch indexing commands

### Saga State Machine

The orchestrator manages saga instances through these states:
- `STARTED` → `AWAITING_PAYMENT` → `PAYMENT_COMPLETED` → `AWAITING_STOCK` → `STOCK_RESERVED` → `AWAITING_INDEXING` → `COMPLETED`

Compensation flows handle failures:
- `COMPENSATING_PAYMENT` → `PAYMENT_REFUNDED`
- `COMPENSATING_STOCK` → stock release

## Development Commands

### Quick Start with Makefile

```bash
# Complete setup and run (recommended)
make run

# Development mode with auto-restart  
make dev

# Infrastructure only
make infra-up

# Stop everything
make stop

# View all commands
make help
```

### Alternative: Manual Setup

```bash
# Option 1: Use the startup script
# On Linux/Mac:
chmod +x docker/startup.sh
./docker/startup.sh

# On Windows:
docker\startup.bat
# OR
make.bat run

# Option 2: Manual startup
# Start infrastructure first
docker-compose up -d mysql_db mongodb redis elasticsearch loki
# Wait 30 seconds, then start Kong
docker-compose up -d kong-db kong-migration kong
# Start monitoring
docker-compose up -d promtail grafana

# Run individual services (each in separate terminal)
go run cmd/order-service/main.go
go run cmd/payment-service/main.go  
go run cmd/inventory-service/main.go
go run cmd/order-saga-orchestrator-service/main.go
go run cmd/elasticsearch-service/main.go
```

### Available Make Commands

**Infrastructure:**
- `make install` - Install dependencies and setup
- `make infra-up` - Start infrastructure services only
- `make infra-down` - Stop infrastructure services
- `make infra-restart` - Restart all infrastructure

**Development:**
- `make run` - Start infrastructure + all microservices
- `make dev` - Start in development mode with hot reload
- `make build` - Build all services
- `make stop` - Stop all services

**Testing & Quality:**
- `make test` - Run all tests
- `make lint` - Run linters
- `make fmt` - Format code
- `make check` - Run fmt + lint + test

**Monitoring:**
- `make health` - Check all service health
- `make status` - Show service status
- `make logs` - Show infrastructure logs
- `make logs-follow` - Follow infrastructure logs

**Utilities:**
- `make clean` - Clean up containers and volumes
- `make reset` - Complete reset (clean + restart)
- `make demo` - Run demo order flow

### Testing the Saga Flow

```bash
# Create an order via Kong Gateway (recommended)
curl -X POST http://localhost:8000/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "itemId": "item123",
    "quantity": 2,
    "userId": "user456", 
    "amount": 100.50
  }'

# Direct service access (for debugging)
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "itemId": "item123",
    "quantity": 2,
    "userId": "user456", 
    "amount": 100.50
  }'

# Check order status via Kong
curl http://localhost:8000/api/orders/{orderId}

# Monitor saga orchestrator health
curl http://localhost:8000/health
curl http://localhost:8090/health

# Kong Admin API examples
curl http://localhost:8001/services
curl http://localhost:8001/routes
```

### Database Operations

```bash
# Connect to MySQL
mysql -h localhost -P 3307 -u root -p

# View orders
USE orders_db_saga;
SELECT * FROM orders;

# View payment transactions  
USE payments_db_saga;
SELECT * FROM payment_transactions;
```

### Redis Stream Monitoring

```bash
# Connect to Redis
redis-cli -p 6380

# Monitor event streams
XREAD STREAMS order_events_saga payment_reply_events_saga 0-0

# View consumer groups
XINFO GROUPS order_events_saga
```

### Monitoring and Logging

```bash
# Access Grafana (username: admin, password: admin)
http://localhost:3000

# Kong Admin UI
http://localhost:8001

# View container logs
docker-compose logs -f order-service
docker-compose logs -f kong
docker-compose logs -f loki

# Check Loki logs ingestion
curl http://localhost:3100/loki/api/v1/labels

# Query logs via Loki API
curl -G -s "http://localhost:3100/loki/api/v1/query" --data-urlencode 'query={container_name="kong"}'
```

## Key Implementation Details

### Event Structure
All events follow the `StreamMessage` format in `pkg/events/events.go`:
```go
type StreamMessage struct {
    Type    string `json:"type"`    // Event/Command type
    Payload string `json:"payload"` // JSON payload
}
```

### Kong API Gateway
- **Gateway URL**: http://localhost:8000
- **Admin API**: http://localhost:8001  
- **Routes**: All services accessible via `/api/{service}` prefix
- **Features**: CORS, rate limiting, health checks
- **Configuration**: Declarative config in `kong.yml`

### Logging Architecture
- **Promtail**: Collects container logs and forwards to Loki
- **Loki**: Log aggregation and storage
- **Grafana**: Log visualization and querying (admin/admin)
- **Log Format**: JSON structured logs with container labels

### Database Schema
- **orders table**: Tracks order lifecycle with `saga_id` correlation
- **payment_transactions table**: Records both payments and refunds with transaction history

### Service Configuration
Services use environment variables with fallback defaults:
- `MYSQL_DSN_*` - Database connection strings
- `REDIS_ADDR` - Redis connection (default: localhost:6380)  
- `*_LISTEN_ADDRESS` - Service port bindings
- Stream names are configurable via environment

### Error Handling
- Services publish failure events to trigger compensation
- Orchestrator implements retry logic and dead letter patterns
- Database transactions ensure consistency within service boundaries

## Development Guidelines

### Adding New Services
1. Create service in `cmd/{service-name}/`
2. Define events/commands in `pkg/events/events.go`
3. Add stream configuration and consumer groups
4. Implement event handlers and error compensation
5. Update docker-compose.yml for infrastructure needs

### Modifying Saga Flow
1. Update state constants in `internal/orchestrator/state.go`
2. Add new event handlers in orchestrator main.go
3. Define corresponding command/event payloads
4. Implement compensation logic for new steps

### Testing Strategy
- Unit tests for individual event handlers
- Integration tests with Redis streams and databases
- End-to-end saga flow testing with success/failure scenarios
- Kong gateway integration testing
- Performance testing under concurrent load
- Log aggregation and monitoring validation

## Service Access URLs

### Via Kong Gateway (Recommended)
- **Order Service**: http://localhost:8000/api/orders
- **Payment Service**: http://localhost:8000/api/payments  
- **Inventory Service**: http://localhost:8000/api/inventory
- **Saga Orchestrator**: http://localhost:8000/api/saga
- **Health Check**: http://localhost:8000/health

### Direct Access (Debugging)
- **Order Service**: http://localhost:8080/orders
- **Payment Service**: http://localhost:8081 (internal)
- **Inventory Service**: http://localhost:8082 (internal)
- **Saga Orchestrator**: http://localhost:8090/health

### Infrastructure
- **Kong Gateway**: http://localhost:8000
- **Kong Admin**: http://localhost:8001
- **Grafana**: http://localhost:3000 (admin/admin)
- **Loki**: http://localhost:3100
- **MySQL**: localhost:3307
- **Redis**: localhost:6380
- **MongoDB**: localhost:27018
- **Elasticsearch**: http://localhost:9201

## Environment Variables

Key configuration variables:
```bash
# Database connections
MYSQL_DSN_ORDER="root:rootpassword@tcp(localhost:3307)/orders_db_saga?parseTime=true"
MYSQL_DSN_PAYMENT="root:rootpassword@tcp(localhost:3307)/payments_db_saga?parseTime=true"

# Redis connection
REDIS_ADDR="localhost:6380"
REDIS_PASSWORD=""

# Service ports
ORDER_SERVICE_LISTEN_ADDRESS=":8080"
PAYMENT_SERVICE_LISTEN_ADDRESS=":8081" 
ORCHESTRATOR_LISTEN_ADDRESS=":8090"

# Stream names (customizable)
ORDER_EVENTS_STREAM="order_events_saga"
PAYMENT_COMMANDS_STREAM="payment_commands_saga"
# ... other stream configurations
```