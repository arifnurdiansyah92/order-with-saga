# Saga Pattern Implementation Guide

## Overview

The Saga pattern is a distributed transaction management approach that maintains data consistency across microservices without using distributed locks. This implementation demonstrates the **orchestration-based saga pattern** for managing complex business transactions.

## Pattern Fundamentals

### What is a Saga?

A saga is a sequence of local transactions where each transaction updates data within a single service. If one transaction fails, the saga executes compensating transactions to undo the impact of the preceding transactions.

### Orchestration vs Choreography

This template implements the **Orchestration approach**:

| Aspect | Orchestration (This Template) | Choreography |
|--------|------------------------------|---------------|
| **Coordination** | Central orchestrator | Event-driven |
| **Complexity** | Centralized logic | Distributed logic |
| **Visibility** | Complete saga state | Limited visibility |
| **Testing** | Easier to test | More complex testing |
| **Coupling** | Loose coupling | Very loose coupling |

## Implementation Architecture

### Core Components

#### 1. Saga Orchestrator (`internal/orchestrator/`)
- **State Management**: Tracks saga execution progress
- **Command Coordination**: Issues commands to services
- **Compensation Logic**: Handles failure scenarios
- **Event Processing**: Responds to service events

```go
type SagaState struct {
    SagaID      string
    OrderID     string
    CurrentStep SagaStep
    Status      SagaStatus
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

#### 2. Event System (`pkg/events/`)
- **Command Events**: Trigger service actions
- **Reply Events**: Confirm action completion
- **Compensation Events**: Undo previous actions

```go
type OrderCreatedEvent struct {
    SagaID   string `json:"sagaId"`
    OrderID  string `json:"orderId"`
    ItemID   string `json:"itemId"`
    Quantity int    `json:"quantity"`
    Amount   float64 `json:"amount"`
    UserID   string `json:"userId"`
}
```

#### 3. Service Integration
Each service implements:
- **Command Handlers**: Process orchestrator commands
- **Event Publishers**: Notify orchestrator of results
- **Compensation Handlers**: Undo operations when needed

## Saga Flow Execution

### Happy Path Flow

```mermaid
sequenceDiagram
    participant Client
    participant OrderService
    participant Orchestrator
    participant PaymentService
    participant InventoryService
    participant ElasticsearchService

    Client->>OrderService: Create Order
    OrderService->>Orchestrator: OrderCreatedEvent
    
    Orchestrator->>PaymentService: ProcessPaymentCommand
    PaymentService->>Orchestrator: PaymentProcessedEvent
    
    Orchestrator->>InventoryService: ReserveStockCommand
    InventoryService->>Orchestrator: StockReservedEvent
    
    Orchestrator->>ElasticsearchService: IndexOrderCommand
    ElasticsearchService->>Orchestrator: OrderIndexedEvent
    
    Orchestrator->>OrderService: MarkOrderCompleteCommand
    OrderService->>Client: Order Completed
```

### Compensation Flow

```mermaid
sequenceDiagram
    participant Orchestrator
    participant PaymentService
    participant InventoryService
    participant OrderService

    Note over Orchestrator: Stock reservation failed
    
    Orchestrator->>PaymentService: RefundPaymentCommand
    PaymentService->>Orchestrator: PaymentRefundedEvent
    
    Orchestrator->>OrderService: MarkOrderFailedCommand
    OrderService->>Orchestrator: OrderMarkedFailedEvent
    
    Note over Orchestrator: Saga completed with compensation
```

## State Management

### Saga States

```go
type SagaStep int

const (
    SagaStarted SagaStep = iota
    PaymentProcessing
    PaymentProcessed
    StockReserving
    StockReserved
    OrderIndexing
    OrderIndexed
    SagaCompleted
    SagaFailed
    PaymentRefunding
    PaymentRefunded
)
```

### State Transitions

| Current State | Success Event | Next State | Failure Event | Compensation State |
|---------------|---------------|------------|---------------|-------------------|
| `SagaStarted` | `PaymentProcessed` | `PaymentProcessed` | `PaymentFailed` | `SagaFailed` |
| `PaymentProcessed` | `StockReserved` | `StockReserved` | `StockReservationFailed` | `PaymentRefunding` |
| `StockReserved` | `OrderIndexed` | `OrderIndexed` | `IndexingFailed` | `PaymentRefunding` |
| `OrderIndexed` | - | `SagaCompleted` | - | - |

## Error Handling & Compensation

### Compensation Strategies

#### 1. Payment Compensation
```go
func (o *Orchestrator) handlePaymentRefund(sagaID, orderID, paymentID string, amount float64) {
    refundCommand := RefundPaymentCommand{
        SagaID:            sagaID,
        OrderID:           orderID,
        OriginalPaymentID: paymentID,
        Amount:            amount,
    }
    o.publishCommand("payment_commands_saga", refundCommand)
}
```

#### 2. Inventory Compensation
```go
func (o *Orchestrator) handleStockRelease(sagaID, itemID string, quantity int) {
    releaseCommand := ReleaseStockCommand{
        SagaID:   sagaID,
        ItemID:   itemID,
        Quantity: quantity,
    }
    o.publishCommand("inventory_commands_saga", releaseCommand)
}
```

### Failure Recovery

#### Timeout Management
- **Payment Timeout**: 30 seconds
- **Inventory Timeout**: 15 seconds  
- **Indexing Timeout**: 10 seconds

#### Retry Policies
```go
type RetryPolicy struct {
    MaxRetries      int
    BackoffStrategy BackoffStrategy
    RetryableErrors []error
}
```

## Integration Patterns

### Redis Streams Integration

#### Command Publishing
```go
func (o *Orchestrator) publishCommand(stream string, command interface{}) error {
    data, _ := json.Marshal(command)
    return o.redisClient.XAdd(ctx, &redis.XAddArgs{
        Stream: stream,
        Values: map[string]interface{}{
            "type":    reflect.TypeOf(command).Name(),
            "payload": string(data),
        },
    }).Err()
}
```

#### Event Consumption
```go
func (o *Orchestrator) consumeEvents(stream, group, consumer string) {
    for {
        msgs, err := o.redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
            Group:    group,
            Consumer: consumer,
            Streams:  []string{stream, ">"},
            Count:    1,
            Block:    time.Second,
        }).Result()
        
        for _, msg := range msgs[0].Messages {
            o.processMessage(msg)
        }
    }
}
```

### Database Transaction Management

#### Local Transaction Pattern
Each service maintains its own transaction:

```go
func (s *OrderService) updateOrderStatus(orderID string, status OrderStatus) error {
    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    if err := s.updateOrder(tx, orderID, status); err != nil {
        return err
    }

    return tx.Commit()
}
```

## Monitoring & Observability

### Saga Tracking

#### State Persistence
```go
type SagaRepository interface {
    Create(saga *Saga) error
    Update(saga *Saga) error
    FindBySagaID(sagaID string) (*Saga, error)
    FindByOrderID(orderID string) (*Saga, error)
}
```

#### Metrics Collection
```go
var (
    sagaStartedCounter   = prometheus.NewCounter(prometheus.CounterOpts{Name: "sagas_started_total"})
    sagaCompletedCounter = prometheus.NewCounter(prometheus.CounterOpts{Name: "sagas_completed_total"})
    sagaFailedCounter    = prometheus.NewCounter(prometheus.CounterOpts{Name: "sagas_failed_total"})
    sagaDuration         = prometheus.NewHistogram(prometheus.HistogramOpts{Name: "saga_duration_seconds"})
)
```

## Testing Strategies

### Unit Testing Sagas

```go
func TestSagaHappyPath(t *testing.T) {
    orchestrator := NewOrchestrator(mockRedis, mockRepo)
    
    // Start saga
    saga := orchestrator.StartSaga(orderEvent)
    assert.Equal(t, SagaStarted, saga.CurrentStep)
    
    // Process payment
    orchestrator.HandlePaymentProcessed(paymentEvent)
    assert.Equal(t, PaymentProcessed, saga.CurrentStep)
    
    // Continue with other steps...
}
```

### Integration Testing

```go
func TestSagaWithRealServices(t *testing.T) {
    // Setup test environment
    testEnv := setupTestEnvironment()
    defer testEnv.Cleanup()
    
    // Create order and wait for saga completion
    order := createTestOrder()
    waitForSagaCompletion(order.SagaID, 30*time.Second)
    
    // Verify final state
    verifyOrderCompleted(order.ID)
}
```

## Performance Considerations

### Scalability

#### Horizontal Scaling
- **Orchestrator Instances**: Multiple instances with Redis consumer groups
- **Service Instances**: Load balancing with Kong Gateway
- **Database Sharding**: Partition by saga ID or order ID

#### Performance Optimizations
- **Event Batching**: Process multiple events in batches
- **Connection Pooling**: Redis and database connection pools
- **Async Processing**: Non-blocking command publishing

### Resource Management

#### Memory Usage
```go
type SagaCache struct {
    cache map[string]*Saga
    mutex sync.RWMutex
    maxSize int
}
```

#### Database Connections
```go
func NewDatabasePool(config DatabaseConfig) *sql.DB {
    db, _ := sql.Open("mysql", config.DSN)
    db.SetMaxOpenConns(config.MaxOpenConns)
    db.SetMaxIdleConns(config.MaxIdleConns)
    db.SetConnMaxLifetime(config.ConnMaxLifetime)
    return db
}
```

## Advanced Patterns

### Saga Composition

#### Nested Sagas
```go
type CompositeSaga struct {
    MainSaga   *Saga
    SubSagas   []*Saga
    Coordinator *SagaCoordinator
}
```

#### Parallel Execution
```go
func (o *Orchestrator) executeParallelSteps(saga *Saga) {
    var wg sync.WaitGroup
    
    wg.Add(2)
    go func() {
        defer wg.Done()
        o.processPayment(saga)
    }()
    
    go func() {
        defer wg.Done()
        o.reserveStock(saga)
    }()
    
    wg.Wait()
}
```

## Best Practices

### 1. Idempotency
Ensure all operations are idempotent:
```go
func (s *PaymentService) processPayment(command ProcessPaymentCommand) {
    if existingTx := s.findTransaction(command.SagaID); existingTx != nil {
        return existingTx // Already processed
    }
    // Process payment...
}
```

### 2. Timeout Handling
Set appropriate timeouts for each step:
```go
func (o *Orchestrator) executeWithTimeout(step SagaStep, duration time.Duration) {
    ctx, cancel := context.WithTimeout(context.Background(), duration)
    defer cancel()
    
    select {
    case result := <-o.executeStep(ctx, step):
        o.handleSuccess(result)
    case <-ctx.Done():
        o.handleTimeout(step)
    }
}
```

### 3. Event Ordering
Maintain event ordering for consistency:
```go
func (o *Orchestrator) processEvents() {
    for event := range o.eventChannel {
        o.eventQueue <- event
    }
}
```

## Troubleshooting

### Common Issues

#### 1. Saga Stuck in Progress
- Check Redis stream consumer lag
- Verify service health endpoints
- Review timeout configurations

#### 2. Compensation Not Triggered
- Validate event publishing
- Check error handling logic
- Verify compensation handlers

#### 3. Race Conditions
- Implement proper locking
- Use database transactions
- Add event sequencing

### Debugging Tools

#### Saga State Inspection
```bash
# Check saga state
curl http://localhost:8090/api/saga/{sagaID}

# View all active sagas
curl http://localhost:8090/api/saga

# Check Redis streams
redis-cli XINFO GROUPS order_events_saga
```

## References

- [Original Saga Paper](https://www.cs.cornell.edu/andru/cs711/2002fa/reading/sagas.pdf)
- [Microservices Patterns](https://microservices.io/patterns/data/saga.html)
- [INTECOMS Research Paper](https://doi.org/10.31539/z8mxcf78)