# Microservices Saga Pattern Template

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.23+-blue.svg)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Required-blue.svg)](https://docker.com)
[![Research](https://img.shields.io/badge/Research-Template-green.svg)](https://doi.org/10.31539/z8mxcf78)

> **A comprehensive template implementation of the Saga Pattern for distributed transaction management in microservices architecture.**

This repository serves as both a reference implementation for academic research and a practical template for developers looking to implement the Saga orchestration pattern in Go-based microservices.

## 📚 Academic Background

This template is based on the research paper:
**"OPTIMIZING DATA CONSISTENCY IN MICROSERVICE ARCHITECTURE USING THE SAGA PATTERN AND EVENT-DRIVEN APPROACH"**  
*Authors: Arif Nurdiansyah & Esa Fauzi (Universitas Widyatama)*  
*Published in INTECOMS: Journal of Information Technology and Computer Science*  
🔗 [Read the Paper](https://doi.org/10.31539/z8mxcf78)

### Citation
If you use this template in your research or projects, please cite:
```bibtex
@article{nurdiansyah2025optimizing,
  title={OPTIMIZING DATA CONSISTENCY IN MICROSERVICE ARCHITECTURE USING THE SAGA PATTERN AND EVENT-DRIVEN APPROACH},
  author={Nurdiansyah, Arif and Fauzi, Esa},
  journal={INTECOMS: Journal of Information Technology and Computer Science},
  volume={8},
  number={3},
  pages={},
  year={2025},
  publisher={Universitas Widyatama},
  doi={10.31539/z8mxcf78},
  url={https://doi.org/10.31539/z8mxcf78}
}
```

## 🏗️ Architecture Overview

This template demonstrates a complete e-commerce order processing system implementing the **Saga Orchestration Pattern** with:

### Core Services
- **🛒 Order Service** - Order lifecycle management
- **💳 Payment Service** - Payment processing and refunds  
- **📦 Inventory Service** - Stock management and reservations
- **🎭 Saga Orchestrator** - Transaction coordination and compensation
- **🔍 Elasticsearch Service** - Order indexing and search

### Infrastructure Components
- **🚪 Kong API Gateway** - Unified service access and routing
- **📊 Monitoring Stack** - Grafana + Loki + Promtail for observability
- **💾 Multi-Database** - MySQL, MongoDB, Redis, Elasticsearch
- **🐳 Docker Compose** - Complete development environment

## 🚀 Quick Start

### Prerequisites
- **Docker & Docker Compose** - For infrastructure services
- **Go 1.23+** - For microservices development
- **Make** (Linux/Mac) or use `make.bat` (Windows)

### 1. Clone and Setup
```bash
git clone https://github.com/arifnurdiansyah92/order-with-saga.git
cd order-with-saga
make install    # Install dependencies and create directories
```

### 2. Start the Complete System
```bash
make run       # Complete stack (infrastructure + services)
# OR for development with hot reload
make dev       # Development mode with live reload
```

### 3. Test the Saga Pattern
```bash
# Create an order (triggers saga)
curl -X POST http://localhost:8000/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "itemId": "sample-item",
    "quantity": 2,  
    "userId": "user456",
    "amount": 100.50
  }'

# Monitor saga execution
make logs      # View service logs
```

### 4. Access Services
- **API Gateway**: http://localhost:8000
- **Grafana Dashboard**: http://localhost:3000 (admin/admin)
- **Kong Admin**: http://localhost:8001

## 📋 Available Commands

```bash
make help      # Show all available commands
make run       # Start complete system
make dev       # Development mode with hot reload
make test      # Run all tests
make health    # Check service health
make demo      # Run order flow demonstration
make stop      # Stop all services
make clean     # Clean containers and volumes
make reset     # Complete system reset
```

## 🔄 Saga Pattern Implementation

### Order Processing Flow
```mermaid
graph TD
    A[Order Created] --> B[Saga Orchestrator]
    B --> C[Process Payment]
    C --> D[Reserve Inventory]
    D --> E[Index in Elasticsearch]
    E --> F[Complete Order]
    
    C --> G[Payment Failed]
    D --> H[Stock Unavailable]
    E --> I[Indexing Failed]
    
    G --> J[Mark Order Failed]
    H --> K[Refund Payment]
    I --> L[Manual Intervention]
    K --> J
```

### Compensation Patterns
- **Payment Failure** → Order marked as failed
- **Stock Unavailable** → Payment refunded → Order failed  
- **Indexing Failure** → Requires manual intervention
- **Network Timeouts** → Automatic retry with exponential backoff

## 🏗️ Template Structure

```
├── cmd/                           # Microservice entry points
│   ├── order-service/            # Order management service
│   ├── payment-service/          # Payment processing service
│   ├── inventory-service/        # Inventory management service
│   ├── order-saga-orchestrator-service/  # Saga coordinator
│   └── elasticsearch-service/    # Search and indexing service
├── internal/                     # Internal packages  
│   └── orchestrator/            # Saga state management logic
├── pkg/                          # Shared packages
│   └── events/                  # Event definitions and types
├── docker/                       # Docker configurations
│   ├── grafana/                 # Monitoring dashboards
│   ├── mysql/                   # Database initialization
│   └── promtail/                # Log collection config
├── docs/                         # Documentation
├── scripts/                      # Utility scripts
├── Makefile                      # Development commands (Unix)
├── make.bat                      # Development commands (Windows)
├── docker-compose.yml            # Infrastructure definition
└── kong.yml                      # API Gateway configuration
```

## 🔧 Customization Guide

### Adding New Services
1. **Create service directory** in `cmd/your-service/`
2. **Implement main.go** following existing patterns
3. **Add to docker-compose.yml** for infrastructure
4. **Update kong.yml** for API routing
5. **Add Makefile targets** for service management

### Modifying Saga Logic
1. **Update orchestrator/state.go** for new states
2. **Modify event definitions** in `pkg/events/`
3. **Add compensation handlers** for new operations
4. **Update database schemas** if needed

### Environment Configuration
- **Development**: Use `make dev` with local configuration
- **Production**: Update `docker-compose.yml` with production settings
- **Testing**: Use `make test` with test database configurations

## 📊 Monitoring & Observability

### Built-in Monitoring
- **Grafana Dashboards** - Service metrics and saga flows
- **Loki Log Aggregation** - Centralized logging with search
- **Kong Gateway Metrics** - API gateway performance
- **Database Monitoring** - Connection pools and query performance

### Log Analysis
```bash
# Query specific service logs in Grafana
{container_name="order-service"}
{job="docker"} |= "saga"
{service_name="orchestrator"} |= "compensation"
```

## 🧪 Testing

### Unit Tests
```bash
make test           # Run all unit tests  
make lint           # Check code quality
make fmt            # Format code
```

### Integration Tests  
```bash
# Integration tests with Docker infrastructure
make infra-up          # Start infrastructure first
make test              # Run tests with infrastructure
make infra-down        # Clean up after testing
```

## 🚀 Production Deployment

### Docker Compose Production
```bash
# For production deployment, update docker-compose.yml with:
# - Production database credentials  
# - Persistent volumes
# - Resource limits
# - Security configurations

docker-compose -f docker-compose.yml up -d
```

### Environment Variables
```bash
# Core configuration variables
MYSQL_DSN_ORDER="user:pass@tcp(host:port)/orders_db_saga"
MYSQL_DSN_PAYMENT="user:pass@tcp(host:port)/payments_db_saga"
REDIS_ADDR="host:port"
MONGO_URI_INVENTORY="mongodb://host:port/inventory_db"
```

## 🤝 Contributing

1. **Fork the repository**
2. **Create feature branch** (`git checkout -b feature/amazing-feature`)
3. **Follow coding standards** (`make lint`)
4. **Add tests** (`make test`)
5. **Commit changes** (`git commit -m 'Add amazing feature'`)
6. **Push to branch** (`git push origin feature/amazing-feature`)
7. **Open Pull Request**

## 📖 Documentation

- **[Architecture Guide](docs/ARCHITECTURE.md)** - Detailed system design
- **[Saga Pattern Guide](docs/SAGA_PATTERN.md)** - Implementation details
- **[Template Customization](docs/TEMPLATE_CUSTOMIZATION.md)** - Customization guide
- **[Database Schema](DATABASE.md)** - Database design
- **[Troubleshooting](TROUBLESHOOTING.md)** - Common issues

## 🎯 Use Cases

This template is perfect for:
- **🎓 Academic Research** - Studying distributed transaction patterns
- **🏢 Enterprise Applications** - Building resilient microservices
- **📚 Learning Projects** - Understanding saga orchestration
- **🔧 Production Systems** - Real-world distributed transactions

## 📈 Research Applications

### Comparative Studies
- **Saga vs Two-Phase Commit** performance analysis
- **Orchestration vs Choreography** trade-offs
- **Compensation strategy** effectiveness

### Metrics Collection
- **Transaction latency** measurements
- **Failure recovery** times  
- **System throughput** under load
- **Data consistency** validation

## 🔗 Related Resources

- **[Saga Pattern Paper](https://www.cs.cornell.edu/andru/cs711/2002fa/reading/sagas.pdf)** - Original research
- **[Microservices.io](https://microservices.io/patterns/data/saga.html)** - Pattern catalog
- **[CQRS Guide](https://docs.microsoft.com/en-us/azure/architecture/patterns/cqrs)** - Complementary patterns

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- **INTECOMS: Journal of Information Technology and Computer Science** for publishing the research
- **Universitas Widyatama** for supporting this research
- **Microservices Community** for pattern development
- **Go Community** for excellent tooling
- **Docker Team** for containerization platform

---

**⭐ Star this repository if you find it helpful for your research or projects!**

**🐛 Found an issue?** [Report it here](https://github.com/arifnurdiansyah92/order-with-saga/issues)

**💬 Have questions?** [Start a discussion](https://github.com/arifnurdiansyah92/order-with-saga/discussions)