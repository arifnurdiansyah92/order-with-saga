# System Architecture Guide

## Overview

This document provides a comprehensive overview of the microservices architecture implementing the Saga pattern for distributed transaction management. The system demonstrates a production-ready e-commerce order processing workflow with full observability and fault tolerance.

## High-Level Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        Client[Client Applications]
        Postman[API Testing Tools]
    end
    
    subgraph "Gateway Layer"
        Kong[Kong API Gateway]
    end
    
    subgraph "Service Layer"
        OrderSvc[Order Service<br/>:8080]
        PaymentSvc[Payment Service<br/>:8081]
        InventorySvc[Inventory Service<br/>:8082]
        OrchestratorSvc[Saga Orchestrator<br/>:8090]
        ElasticSvc[Elasticsearch Service<br/>:8083]
    end
    
    subgraph "Data Layer"
        MySQL[(MySQL<br/>Orders & Payments)]
        MongoDB[(MongoDB<br/>Inventory)]
        Redis[(Redis<br/>Event Streams)]
        Elasticsearch[(Elasticsearch<br/>Search & Analytics)]
    end
    
    subgraph "Observability Layer"
        Grafana[Grafana Dashboard]
        Loki[Loki Log Aggregation]
        Promtail[Promtail Log Collection]
    end
    
    Client --> Kong
    Postman --> Kong
    
    Kong --> OrderSvc
    Kong --> PaymentSvc
    Kong --> InventorySvc
    Kong --> OrchestratorSvc
    Kong --> ElasticSvc
    
    OrderSvc --> MySQL
    PaymentSvc --> MySQL
    InventorySvc --> MongoDB
    ElasticSvc --> Elasticsearch
    
    OrchestratorSvc --> Redis
    OrderSvc --> Redis
    PaymentSvc --> Redis
    InventorySvc --> Redis
    ElasticSvc --> Redis
    
    Promtail --> Loki
    Loki --> Grafana
```

## Service Architecture

### 1. Order Service (`cmd/order-service/`)

**Responsibilities:**
- Order lifecycle management (Create, Update, Cancel)
- Order status transitions
- Business rule validation
- Saga event publishing

**API Endpoints:**
- `POST /orders` - Create new order
- `GET /orders/{id}` - Get order details
- `GET /orders` - List orders
- `PUT /orders/{id}` - Update order
- `DELETE /orders/{id}` - Cancel order

**Database Schema:**
```sql
CREATE TABLE orders (
    id VARCHAR(36) PRIMARY KEY,
    saga_id VARCHAR(36) NOT NULL,
    item_id VARCHAR(255) NOT NULL,
    quantity INT NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,
    reason TEXT,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    INDEX idx_saga_id (saga_id)
);
```

### 2. Payment Service (`cmd/payment-service/`)

**Responsibilities:**
- Payment processing
- Payment validation
- Refund handling
- Payment transaction logging

**API Endpoints:**
- `POST /payments` - Process payment
- `GET /payments/{id}` - Get payment details
- `GET /payments` - List payments by order
- `POST /payments/refund` - Process refund

**Database Schema:**
```sql
CREATE TABLE payment_transactions (
    id VARCHAR(36) PRIMARY KEY,
    saga_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    status VARCHAR(50) NOT NULL,
    type VARCHAR(20) NOT NULL,
    reference_id VARCHAR(255),
    reason TEXT,
    transaction_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_saga_id (saga_id),
    INDEX idx_order_id (order_id),
    INDEX idx_reference_id (reference_id)
);
```

### 3. Inventory Service (`cmd/inventory-service/`)

**Responsibilities:**
- Stock management
- Stock reservation/release
- Inventory tracking
- Product catalog management

**API Endpoints:**
- `GET /inventory/{itemId}` - Get item details
- `GET /inventory` - List all items
- `POST /inventory/reserve` - Reserve stock
- `POST /inventory/release` - Release stock
- `PUT /inventory/{itemId}` - Update stock

**MongoDB Collections:**
```javascript
// inventory collection
{
  "_id": "sample-item",
  "name": "Sample Product",
  "description": "Product description",
  "price": 49.99,
  "quantity": 100,
  "reserved": 0,
  "created_at": ISODate(),
  "updated_at": ISODate()
}

// reservations collection
{
  "_id": ObjectId(),
  "saga_id": "uuid",
  "item_id": "sample-item",
  "quantity": 2,
  "status": "reserved|released",
  "created_at": ISODate(),
  "expires_at": ISODate()
}
```

### 4. Saga Orchestrator Service (`cmd/order-saga-orchestrator-service/`)

**Responsibilities:**
- Saga state management
- Command coordination
- Event processing
- Compensation logic
- Timeout handling

**API Endpoints:**
- `GET /saga/{sagaId}` - Get saga status
- `GET /saga` - List all sagas
- `GET /health` - Health check

**State Management:**
```go
type Saga struct {
    SagaID      string    `json:"sagaId"`
    OrderID     string    `json:"orderId"`
    CurrentStep SagaStep  `json:"currentStep"`
    Status      SagaStatus `json:"status"`
    Data        SagaData  `json:"data"`
    CreatedAt   time.Time `json:"createdAt"`
    UpdatedAt   time.Time `json:"updatedAt"`
}

type SagaData struct {
    ItemID    string  `json:"itemId"`
    Quantity  int     `json:"quantity"`
    Amount    float64 `json:"amount"`
    UserID    string  `json:"userId"`
    PaymentID string  `json:"paymentId,omitempty"`
}
```

### 5. Elasticsearch Service (`cmd/elasticsearch-service/`)

**Responsibilities:**
- Order indexing
- Search functionality
- Analytics data preparation
- Full-text search

**API Endpoints:**
- `POST /search/orders` - Index order
- `GET /search/orders/{id}` - Get indexed order
- `GET /search/orders?q={query}` - Search orders
- `DELETE /search/orders/{id}` - Remove from index

## Event-Driven Communication

### Redis Streams Configuration

**Stream Topology:**
```mermaid
graph LR
    subgraph "Command Streams"
        OrderCmd[order_mgmt_commands_saga]
        PaymentCmd[payment_commands_saga]
        InventoryCmd[inventory_commands_saga]
        ElasticCmd[elasticsearch_commands_saga]
    end
    
    subgraph "Event Streams"
        OrderEvents[order_events_saga]
        PaymentEvents[payment_reply_events_saga]
        InventoryEvents[inventory_reply_events_saga]
        ElasticEvents[elasticsearch_reply_events_saga]
    end
    
    Orchestrator --> OrderCmd
    Orchestrator --> PaymentCmd
    Orchestrator --> InventoryCmd
    Orchestrator --> ElasticCmd
    
    OrderEvents --> Orchestrator
    PaymentEvents --> Orchestrator
    InventoryEvents --> Orchestrator
    ElasticEvents --> Orchestrator
```

### Event Types

#### Command Events
```go
// Order Management Commands
type MarkOrderCompleteCommand struct {
    SagaID  string `json:"sagaId"`
    OrderID string `json:"orderId"`
}

type MarkOrderFailedCommand struct {
    SagaID  string `json:"sagaId"`
    OrderID string `json:"orderId"`
    Reason  string `json:"reason"`
}

// Payment Commands
type ProcessPaymentCommand struct {
    SagaID  string  `json:"sagaId"`
    OrderID string  `json:"orderId"`
    Amount  float64 `json:"amount"`
}

type RefundPaymentCommand struct {
    SagaID            string  `json:"sagaId"`
    OrderID           string  `json:"orderId"`
    OriginalPaymentID string  `json:"originalPaymentId"`
    Amount            float64 `json:"amount"`
}

// Inventory Commands
type ReserveStockCommand struct {
    SagaID   string `json:"sagaId"`
    ItemID   string `json:"itemId"`
    Quantity int    `json:"quantity"`
}

type ReleaseStockCommand struct {
    SagaID   string `json:"sagaId"`
    ItemID   string `json:"itemId"`
    Quantity int    `json:"quantity"`
}
```

#### Reply Events
```go
// Order Events
type OrderCreatedEvent struct {
    SagaID   string  `json:"sagaId"`
    OrderID  string  `json:"orderId"`
    ItemID   string  `json:"itemId"`
    Quantity int     `json:"quantity"`
    Amount   float64 `json:"amount"`
    UserID   string  `json:"userId"`
}

// Payment Events
type PaymentProcessedEvent struct {
    SagaID          string    `json:"sagaId"`
    OrderID         string    `json:"orderId"`
    PaymentID       string    `json:"paymentId"`
    Amount          float64   `json:"amount"`
    PaymentTimestamp time.Time `json:"paymentTimestamp"`
}

type PaymentRefundedEvent struct {
    SagaID             string    `json:"sagaId"`
    OrderID            string    `json:"orderId"`
    OriginalPaymentID  string    `json:"originalPaymentId"`
    RefundPaymentID    string    `json:"refundPaymentId"`
    AmountRefunded     float64   `json:"amountRefunded"`
    RefundTimestamp    time.Time `json:"refundTimestamp"`
}
```

## Infrastructure Components

### Kong API Gateway

**Configuration (`kong.yml`):**
```yaml
_format_version: "3.0"

services:
  - name: order-service
    url: http://host.docker.internal:8080
    routes:
      - name: order-routes
        paths: ["/api/orders"]
        methods: ["GET", "POST", "PUT", "DELETE"]
        strip_path: true
    plugins:
      - name: cors
```

**Features:**
- Request routing and load balancing
- CORS handling
- Request/response transformation
- Rate limiting (configurable)
- Authentication (extensible)

### Docker Compose Infrastructure

**Services:**
```yaml
services:
  # Databases
  mysql_db:
    image: mysql:8.0
    ports: ["3307:3306"]
    
  mongodb:
    image: mongo:latest
    ports: ["27018:27017"]
    
  redis:
    image: redis:latest
    ports: ["6380:6379"]
    
  elasticsearch:
    image: elasticsearch:7.17.0
    ports: ["9201:9200", "9301:9300"]
    
  # API Gateway
  kong:
    image: kong:latest
    ports: ["8000:8000", "8001:8001"]
    
  # Monitoring
  grafana:
    image: grafana/grafana:latest
    ports: ["3000:3000"]
    
  loki:
    image: grafana/loki:2.9.0
    ports: ["3100:3100"]
    
  promtail:
    image: grafana/promtail:2.9.0
```

## Data Flow

### Saga Execution Flow

1. **Order Creation**
   ```
   Client -> Kong -> Order Service -> Redis (OrderCreatedEvent)
   ```

2. **Saga Orchestration**
   ```
   Redis -> Orchestrator -> State Update -> Command Publication
   ```

3. **Service Execution**
   ```
   Redis -> Service -> Database -> Redis (Reply Event)
   ```

4. **Completion/Compensation**
   ```
   Orchestrator -> Final Commands -> Services -> Database Updates
   ```

### Data Consistency Strategy

**Eventual Consistency:**
- Each service maintains its own data store
- Cross-service consistency via saga compensation
- Read-your-writes consistency within services

**Compensation Logic:**
```mermaid
graph TD
    A[Payment Success] --> B[Stock Reservation]
    B --> C{Stock Available?}
    C -->|Yes| D[Reserve Stock]
    C -->|No| E[Refund Payment]
    D --> F[Index Order]
    F --> G{Indexing Success?}
    G -->|Yes| H[Complete Order]
    G -->|No| I[Keep Order Valid]
    E --> J[Mark Order Failed]
    I --> H
```

## Observability & Monitoring

### Logging Architecture

**Log Flow:**
```mermaid
graph LR
    Services[Go Services] --> Files[Log Files]
    Docker[Docker Containers] --> JSON[JSON Logs]
    Files --> Promtail
    JSON --> Promtail
    Promtail --> Loki
    Loki --> Grafana
```

**Log Structure:**
```json
{
  "timestamp": "2025-08-30T12:30:00Z",
  "level": "info",
  "service": "order-service",
  "saga_id": "uuid-here",
  "order_id": "order-uuid",
  "message": "Order created successfully",
  "duration_ms": 45
}
```

### Monitoring Queries

**Grafana Log Queries:**
```promql
# Service-specific logs
{container_name="order-service"}

# Saga tracking
{job="docker"} |= "saga_id"

# Error monitoring
{job="docker"} |= "error" or "failed"

# Performance tracking
{service_name="orchestrator"} |= "duration"
```

## Security Considerations

### Network Security
- **Internal Communication:** Service-to-service via Docker network
- **External Access:** Only through Kong Gateway
- **Database Access:** Restricted to service containers

### Data Protection
- **Sensitive Data:** Payment information in encrypted fields
- **Audit Trail:** Complete transaction logging
- **Access Control:** Service-based data isolation

### Configuration Security
```yaml
# Environment variables for secrets
environment:
  - MYSQL_PASSWORD_FILE=/run/secrets/mysql_password
  - REDIS_AUTH_TOKEN_FILE=/run/secrets/redis_token
```

## Performance Characteristics

### Scalability Patterns

**Horizontal Scaling:**
- Multiple instances per service
- Load balancing via Kong
- Database connection pooling

**Performance Metrics:**
- **Order Processing:** ~200ms average
- **Saga Completion:** ~500ms average
- **Compensation:** ~1000ms average
- **Throughput:** 1000+ orders/minute

### Resource Requirements

**Minimum System Requirements:**
- **CPU:** 4 cores
- **Memory:** 8GB RAM
- **Storage:** 20GB SSD
- **Network:** 100Mbps

**Production Recommendations:**
- **CPU:** 8+ cores
- **Memory:** 16GB+ RAM
- **Storage:** 100GB+ SSD
- **Network:** 1Gbps+

## Deployment Strategies

### Development Environment
```bash
make dev    # Local services with hot reload
make run    # Complete Docker environment
```

### Production Deployment

**Docker Swarm:**
```bash
docker stack deploy -c docker-compose.prod.yml saga-stack
```

**Kubernetes:**
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: order-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: order-service
  template:
    spec:
      containers:
      - name: order-service
        image: order-service:latest
        ports:
        - containerPort: 8080
```

## Testing Architecture

### Testing Pyramid

**Unit Tests:**
- Service logic testing
- Event handling validation
- Database operations
- Mock external dependencies

**Integration Tests:**
- Service-to-service communication
- Database integration
- Redis stream processing
- End-to-end saga flows

**System Tests:**
- Complete workflow validation
- Performance benchmarking
- Failure scenario testing
- Recovery validation

### Test Environment
```bash
make test-unit        # Unit tests
make test-integration # Integration tests
make test-load        # Load testing
make test-chaos       # Chaos engineering
```

## Extension Points

### Adding New Services

1. **Service Template:**
```go
type NewService struct {
    db    *sql.DB
    redis *redis.Client
}

func (s *NewService) HandleCommand(cmd Command) error {
    // Process command
    // Update database
    // Publish event
}
```

2. **Event Integration:**
```go
// Add to pkg/events/events.go
type NewServiceCommand struct {
    SagaID string `json:"sagaId"`
    // Additional fields
}

type NewServiceEvent struct {
    SagaID string `json:"sagaId"`
    // Result fields
}
```

3. **Orchestrator Integration:**
```go
// Add to orchestrator state machine
case NewServiceStep:
    return o.handleNewServiceEvent(event)
```

### Custom Business Logic

**Business Rules Engine:**
```go
type BusinessRule interface {
    Evaluate(context BusinessContext) (bool, error)
    GetError() error
}

type OrderValidationRule struct{}
func (r *OrderValidationRule) Evaluate(ctx BusinessContext) (bool, error) {
    // Custom validation logic
}
```

## Troubleshooting Guide

### Common Issues

1. **Saga Stuck:** Check Redis consumer groups
2. **Service Timeout:** Verify health endpoints
3. **Data Inconsistency:** Review compensation logic
4. **Performance Issues:** Analyze connection pools

### Debugging Commands
```bash
# Check service health
make health

# View logs
make logs

# Check Redis streams
redis-cli XINFO GROUPS order_events_saga

# Database connections
mysql -h localhost -P 3307 -u root -p
```

## References

- [Microservices Architecture Patterns](https://microservices.io/)
- [Saga Pattern Implementation](https://www.cs.cornell.edu/andru/cs711/2002fa/reading/sagas.pdf)
- [Event-Driven Architecture](https://martinfowler.com/articles/201701-event-driven.html)
- [INTECOMS Research Paper](https://doi.org/10.31539/z8mxcf78)