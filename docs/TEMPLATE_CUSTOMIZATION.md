# Template Customization Guide

This guide explains how to adapt the Order-with-Saga template for different business cases while maintaining the saga pattern implementation.

## 🎯 Quick Customization Steps

### 1. Clone and Rename
```bash
# Clone the template
git clone https://github.com/arifnurdiansyah92/order-with-saga.git my-business-saga
cd my-business-saga

# Update git origin for your new project
git remote set-url origin https://github.com/yourusername/your-new-project.git
```

### 2. Update Project Identity
```bash
# Update go.mod with your module name
# Change: module github.com/arifnurdiansyah92/order-with-saga
# To: module github.com/yourusername/your-business-project

# Update all import statements across services
find . -name "*.go" -exec sed -i 's|github.com/arifnurdiansyah92/order-with-saga|github.com/yourusername/your-business-project|g' {} \;
```

## 🏗️ Business Case Adaptations

### Example 1: Hotel Booking System

#### Services Mapping
| Original Service | Hotel Service | Responsibility |
|------------------|---------------|----------------|
| Order Service | Booking Service | Room reservations |
| Payment Service | Payment Service | ✅ Keep as-is |
| Inventory Service | Room Service | Room availability |
| Elasticsearch Service | Search Service | Hotel/room search |
| Saga Orchestrator | Booking Orchestrator | Booking coordination |

#### Step-by-Step Customization

**1. Rename Service Directories**
```bash
mv cmd/order-service cmd/booking-service
mv cmd/inventory-service cmd/room-service
mv cmd/order-saga-orchestrator-service cmd/booking-orchestrator-service
# Keep payment-service and elasticsearch-service
```

**2. Update Database Schemas**
```sql
-- Replace orders table with bookings
CREATE TABLE bookings (
    id VARCHAR(36) PRIMARY KEY,
    saga_id VARCHAR(36) NOT NULL,
    hotel_id VARCHAR(255) NOT NULL,
    room_type VARCHAR(100) NOT NULL,
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    guest_count INT NOT NULL,
    total_amount DECIMAL(10, 2) NOT NULL,
    guest_email VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,
    reason TEXT,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    INDEX idx_saga_id (saga_id)
);
```

**3. Update Event Definitions (`pkg/events/events.go`)**
```go
// Replace OrderCreatedEvent with BookingCreatedEvent
type BookingCreatedEvent struct {
    SagaID     string    `json:"sagaId"`
    BookingID  string    `json:"bookingId"`
    HotelID    string    `json:"hotelId"`
    RoomType   string    `json:"roomType"`
    CheckIn    time.Time `json:"checkIn"`
    CheckOut   time.Time `json:"checkOut"`
    GuestCount int       `json:"guestCount"`
    Amount     float64   `json:"amount"`
    GuestEmail string    `json:"guestEmail"`
}

// Update command events
type ReserveRoomCommand struct {
    SagaID     string    `json:"sagaId"`
    HotelID    string    `json:"hotelId"`
    RoomType   string    `json:"roomType"`
    CheckIn    time.Time `json:"checkIn"`
    CheckOut   time.Time `json:"checkOut"`
    GuestCount int       `json:"guestCount"`
}
```

**4. Update API Endpoints**
```go
// In booking-service/main.go
e.POST("/bookings", createBooking)
e.GET("/bookings/:id", getBooking)
e.PUT("/bookings/:id", updateBooking)
e.DELETE("/bookings/:id", cancelBooking)
```

**5. Update Kong Configuration (`kong.yml`)**
```yaml
services:
  - name: booking-service
    url: http://host.docker.internal:8080
    routes:
      - name: booking-routes
        paths: ["/api/bookings"]
        
  - name: room-service
    url: http://host.docker.internal:8082
    routes:
      - name: room-routes
        paths: ["/api/rooms"]
```

### Example 2: Bank Transfer System

#### Services Mapping
| Original Service | Bank Service | Responsibility |
|------------------|--------------|----------------|
| Order Service | Transfer Service | Transfer requests |
| Payment Service | Account Service | Account debits/credits |
| Inventory Service | Fraud Service | Fraud detection |
| Elasticsearch Service | Audit Service | Transaction auditing |
| Saga Orchestrator | Transfer Orchestrator | Transfer coordination |

#### Key Changes

**1. Database Schema**
```sql
CREATE TABLE transfers (
    id VARCHAR(36) PRIMARY KEY,
    saga_id VARCHAR(36) NOT NULL,
    from_account VARCHAR(50) NOT NULL,
    to_account VARCHAR(50) NOT NULL,
    amount DECIMAL(15, 2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'USD',
    reference VARCHAR(255),
    status VARCHAR(50) NOT NULL,
    reason TEXT,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    INDEX idx_saga_id (saga_id),
    INDEX idx_from_account (from_account),
    INDEX idx_to_account (to_account)
);
```

**2. Saga Flow Update**
```go
// Transfer saga steps
const (
    TransferInitiated SagaStep = iota
    FraudCheckPassed
    AccountDebited
    AccountCredited
    TransferCompleted
    TransferFailed
    DebitReversed
)
```

### Example 3: Manufacturing Order System

#### Services Mapping
| Original Service | Manufacturing Service | Responsibility |
|------------------|----------------------|----------------|
| Order Service | Production Service | Production orders |
| Payment Service | Cost Service | Cost allocation |
| Inventory Service | Material Service | Raw material management |
| Elasticsearch Service | Quality Service | Quality tracking |
| Saga Orchestrator | Production Orchestrator | Production coordination |

## 🔧 Detailed Customization Steps

### Step 1: Service Renaming

**Automated Script for Service Renaming**
```bash
#!/bin/bash
# rename_services.sh

OLD_SERVICE=$1
NEW_SERVICE=$2

echo "Renaming $OLD_SERVICE to $NEW_SERVICE..."

# Rename directory
mv "cmd/$OLD_SERVICE" "cmd/$NEW_SERVICE"

# Update all Go files
find "cmd/$NEW_SERVICE" -name "*.go" -exec sed -i "s/$OLD_SERVICE/$NEW_SERVICE/g" {} \;

# Update docker-compose.yml
sed -i "s/$OLD_SERVICE/$NEW_SERVICE/g" docker-compose.yml

# Update Makefile
sed -i "s/$OLD_SERVICE/$NEW_SERVICE/g" Makefile

echo "Renamed $OLD_SERVICE to $NEW_SERVICE successfully!"
```

**Usage:**
```bash
chmod +x rename_services.sh
./rename_services.sh order-service booking-service
./rename_services.sh inventory-service room-service
```

### Step 2: Database Migration

**Migration Script Template**
```go
// migrations/001_create_business_tables.go
package migrations

import (
    "database/sql"
)

func CreateBusinessTables(db *sql.DB) error {
    // Drop existing tables
    dropTables := []string{
        "DROP TABLE IF EXISTS orders",
        // Add other tables to drop
    }
    
    for _, query := range dropTables {
        if _, err := db.Exec(query); err != nil {
            return err
        }
    }
    
    // Create new tables for your business
    createTables := []string{
        `CREATE TABLE your_main_entity (
            id VARCHAR(36) PRIMARY KEY,
            saga_id VARCHAR(36) NOT NULL,
            -- Add your business-specific fields
            status VARCHAR(50) NOT NULL,
            created_at TIMESTAMP NOT NULL,
            updated_at TIMESTAMP NOT NULL,
            INDEX idx_saga_id (saga_id)
        )`,
    }
    
    for _, query := range createTables {
        if _, err := db.Exec(query); err != nil {
            return err
        }
    }
    
    return nil
}
```

### Step 3: Event System Update

**Event Generator Script**
```bash
#!/bin/bash
# generate_events.sh

ENTITY_NAME=$1  # e.g., "Booking", "Transfer", "Production"
ENTITY_LOWER=$(echo $ENTITY_NAME | tr '[:upper:]' '[:lower:]')

cat > pkg/events/${ENTITY_LOWER}_events.go << EOF
package events

import "time"

// ${ENTITY_NAME} Events
type ${ENTITY_NAME}CreatedEvent struct {
    SagaID    string \`json:"sagaId"\`
    ${ENTITY_NAME}ID string \`json:"${ENTITY_LOWER}Id"\`
    // Add your business-specific fields
    CreatedAt time.Time \`json:"createdAt"\`
}

type ${ENTITY_NAME}CompletedEvent struct {
    SagaID    string \`json:"sagaId"\`
    ${ENTITY_NAME}ID string \`json:"${ENTITY_LOWER}Id"\`
    CompletedAt time.Time \`json:"completedAt"\`
}

// Add more events as needed
EOF

echo "Generated events for ${ENTITY_NAME} in pkg/events/${ENTITY_LOWER}_events.go"
```

### Step 4: Configuration Updates

**Environment Configuration Template**
```bash
# .env.example for your business
# Database Configuration
MYSQL_HOST=localhost
MYSQL_PORT=3307
MYSQL_USER=root
MYSQL_PASSWORD=rootpassword
MYSQL_DATABASE=your_business_db

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6380

# MongoDB Configuration (if needed)
MONGODB_HOST=localhost
MONGODB_PORT=27018
MONGODB_DATABASE=your_business_mongo

# Business-Specific Configuration
YOUR_BUSINESS_API_KEY=your-api-key
YOUR_BUSINESS_WEBHOOK_URL=https://your-webhook.com
EXTERNAL_SERVICE_URL=https://external-api.com

# Feature Flags
ENABLE_FRAUD_DETECTION=true
ENABLE_ASYNC_PROCESSING=true
```

### Step 5: Saga Logic Customization

**Saga State Template**
```go
// internal/orchestrator/business_state.go
package orchestrator

type BusinessSagaStep int

const (
    // Define your business saga steps
    YourBusinessStarted BusinessSagaStep = iota
    ValidationCompleted
    ResourcesAllocated
    ProcessingCompleted
    YourBusinessCompleted
    YourBusinessFailed
    ResourcesReleased
)

type BusinessSaga struct {
    SagaID      string           `json:"sagaId"`
    EntityID    string           `json:"entityId"`
    CurrentStep BusinessSagaStep `json:"currentStep"`
    Status      SagaStatus       `json:"status"`
    Data        BusinessData     `json:"data"`
    CreatedAt   time.Time        `json:"createdAt"`
    UpdatedAt   time.Time        `json:"updatedAt"`
}

type BusinessData struct {
    // Add your business-specific data fields
    CustomerID string  `json:"customerId"`
    Amount     float64 `json:"amount"`
    // ... other fields
}
```

## 🧪 Testing Your Customization

### Validation Checklist

**1. Services Start Successfully**
```bash
make run
# Check all services are healthy
make health
```

**2. Database Schema is Correct**
```bash
# Connect to MySQL and verify tables
mysql -h localhost -P 3307 -u root -p
SHOW TABLES;
DESCRIBE your_main_table;
```

**3. API Endpoints Work**
```bash
# Test your main entity creation
curl -X POST http://localhost:8000/api/your-entities \
  -H "Content-Type: application/json" \
  -d '{
    "field1": "value1",
    "field2": "value2"
  }'
```

**4. Saga Flow Executes**
```bash
# Monitor logs to see saga execution
make logs-follow
```

**5. Compensation Works**
```bash
# Test failure scenarios
# Create entity that will fail at specific step
# Verify compensation is triggered
```

## 🚀 Advanced Customizations

### Adding New Services

**1. Create Service Structure**
```bash
mkdir -p cmd/your-new-service
```

**2. Service Template**
```go
// cmd/your-new-service/main.go
package main

import (
    "log"
    "github.com/labstack/echo/v4"
    // Your imports
)

func main() {
    e := echo.New()
    
    // Add your routes
    e.POST("/your-resource", createResource)
    e.GET("/your-resource/:id", getResource)
    
    log.Fatal(e.Start(":8084")) // Use next available port
}
```

**3. Add to Docker Compose**
```yaml
your-new-service:
  build:
    context: .
    dockerfile: cmd/your-new-service/Dockerfile
  ports:
    - "8084:8084"
  depends_on:
    - redis
  networks:
    - app-net
```

### Custom Business Rules

**Business Rules Engine**
```go
// pkg/rules/business_rules.go
package rules

type BusinessRule interface {
    Name() string
    Evaluate(ctx BusinessContext) (bool, error)
    GetErrorMessage() string
}

type ValidationRule struct {
    name string
    validator func(BusinessContext) bool
    errorMsg string
}

func (r *ValidationRule) Name() string {
    return r.name
}

func (r *ValidationRule) Evaluate(ctx BusinessContext) (bool, error) {
    if r.validator(ctx) {
        return true, nil
    }
    return false, fmt.Errorf(r.errorMsg)
}

// Usage in your service:
// rules := []BusinessRule{
//     &ValidationRule{
//         name: "minimum-amount",
//         validator: func(ctx BusinessContext) bool {
//             return ctx.Amount >= 10.0
//         },
//         errorMsg: "minimum amount is $10.00",
//     },
// }
```

## 📚 Business Case Examples Repository

### Available Examples
- **E-commerce Order Processing** (Current)
- **Hotel Booking System**
- **Bank Transfer System**
- **Manufacturing Order System**
- **Insurance Claim Processing**
- **Subscription Management**
- **Document Workflow**
- **Logistics Management**

Each example includes:
- Complete service implementations
- Database schemas
- API specifications
- Saga flow diagrams
- Test scenarios

## 🔄 Maintaining Template Updates

### Staying Updated with Template Changes
```bash
# Add original template as upstream
git remote add upstream https://github.com/arifnurdiansyah92/order-with-saga.git

# Fetch updates
git fetch upstream

# Merge non-breaking improvements
git merge upstream/main --allow-unrelated-histories

# Resolve conflicts manually for business-specific code
```

### Contributing Back
If you create useful business case examples:
1. Fork the original template
2. Create example in `examples/your-business-case/`
3. Submit pull request with documentation
4. Help others learn from your implementation

## ❓ Common Issues and Solutions

### Issue: Import Path Conflicts
**Solution:** Use find and replace for all import statements
```bash
find . -name "*.go" -exec sed -i 's|old-import-path|new-import-path|g' {} \;
```

### Issue: Database Migration Fails
**Solution:** Check table dependencies and foreign keys
```sql
SET FOREIGN_KEY_CHECKS=0;
-- Drop tables
SET FOREIGN_KEY_CHECKS=1;
```

### Issue: Kong Routes Not Working
**Solution:** Update kong.yml service definitions
```yaml
services:
  - name: your-service
    url: http://host.docker.internal:PORT
```

### Issue: Saga State Transitions
**Solution:** Update state machine logic in orchestrator
```go
// Update handleYourBusinessEvent method
// Add new state transitions
// Implement compensation handlers
```

---

## 🎯 Quick Start for Specific Business Cases

Ready-to-use commands for common business cases:

### Hotel Booking System
```bash
git clone https://github.com/arifnurdiansyah92/order-with-saga.git hotel-booking
cd hotel-booking
./scripts/customize-for-hotels.sh
make run
```

### Bank Transfer System
```bash
git clone https://github.com/arifnurdiansyah92/order-with-saga.git bank-transfers
cd bank-transfers
./scripts/customize-for-banking.sh
make run
```

*Note: Customization scripts coming in future releases*

This template is designed to be flexible and adaptable. Start with these guidelines and modify according to your specific business requirements!