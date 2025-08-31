# Order With Saga

This project demonstrates the use of the Saga pattern for orchestrating distributed transactions in a microservices architecture.

## Database Schema

This project uses two databases: `orders_db_saga` and `payments_db_saga`.

### `orders_db_saga`

This database stores information about orders.

#### `orders` table

```sql
CREATE TABLE IF NOT EXISTS orders (
    id VARCHAR(36) PRIMARY KEY,      -- UUID
    saga_id VARCHAR(36) NOT NULL,    -- UUID
    item_id VARCHAR(255) NOT NULL,
    quantity INT NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,     -- PENDING_ORCHESTRATION, PROCESSING, COMPLETED, FAILED, FAILED_EVENT_PUBLISH
    reason TEXT,                     -- Failure reason
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    INDEX idx_saga_id (saga_id)
);
```

### `payments_db_saga`

This database stores information about payment transactions.

#### `payment_transactions` table

```sql
CREATE TABLE IF NOT EXISTS payment_transactions (
    id VARCHAR(36) PRIMARY KEY,        -- UUID for this transaction
    saga_id VARCHAR(36) NOT NULL,      -- Saga ID from Orchestrator
    order_id VARCHAR(36) NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    status VARCHAR(50) NOT NULL,       -- SUCCESS, FAILED_DECLINED, REFUNDED, REFUND_FAILED
    type VARCHAR(20) NOT NULL,         -- PAYMENT, REFUND
    reference_id VARCHAR(255),       -- External payment gateway transaction ID
    reason TEXT,                       -- Failure or refund reason
    transaction_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_saga_id (saga_id),
    INDEX idx_order_id (order_id),
    INDEX idx_reference_id (reference_id)
);
```
