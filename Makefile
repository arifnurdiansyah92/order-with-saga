# Order with Saga - Makefile
# Microservices orchestration with Docker infrastructure

.PHONY: help install deps build run dev stop clean logs test lint fmt check health status

# Default target
.DEFAULT_GOAL := help

# Colors for output
GREEN := \033[32m
YELLOW := \033[33m
RED := \033[31m
BLUE := \033[34m
RESET := \033[0m

# Service names
SERVICES := order-service payment-service inventory-service order-saga-orchestrator-service elasticsearch-service
INFRASTRUCTURE := mysql_db mongodb redis elasticsearch loki grafana promtail kong-db kong-migration kong

help: ## Show this help message
	@echo "$(GREEN)Order with Saga - Development Commands$(RESET)"
	@echo ""
	@echo "$(BLUE)Infrastructure:$(RESET)"
	@echo "  make install         - Install dependencies and setup"
	@echo "  make infra-up       - Start infrastructure services only"
	@echo "  make infra-down     - Stop infrastructure services"
	@echo "  make infra-restart  - Restart all infrastructure"
	@echo ""
	@echo "$(BLUE)Development:$(RESET)"
	@echo "  make run            - Start infrastructure + all microservices"
	@echo "  make dev            - Start in development mode with hot reload"
	@echo "  make build          - Build all services"
	@echo "  make stop           - Stop all services"
	@echo ""
	@echo "$(BLUE)Testing & Quality:$(RESET)"
	@echo "  make test           - Run all tests"
	@echo "  make lint           - Run linters"
	@echo "  make fmt            - Format code"
	@echo "  make check          - Run fmt + lint + test"
	@echo ""
	@echo "$(BLUE)Monitoring:$(RESET)"
	@echo "  make health         - Check all service health"
	@echo "  make status         - Show service status"
	@echo "  make logs           - Show infrastructure logs"
	@echo "  make logs-follow    - Follow infrastructure logs"
	@echo ""
	@echo "$(BLUE)Utilities:$(RESET)"
	@echo "  make clean          - Clean up containers and volumes"
	@echo "  make reset          - Complete reset (clean + restart)"
	@echo "  make demo           - Run demo order flow"

install: ## Install dependencies and setup environment
	@echo "$(GREEN)Installing dependencies...$(RESET)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)Creating data directories...$(RESET)"
	@mkdir -p data/{mysql,mongo,elasticsearch,redis,loki}
	@mkdir -p docker/{grafana,promtail}
	@echo "$(GREEN)Dependencies installed!$(RESET)"

deps: install ## Alias for install

infra-up: ## Start infrastructure services only
	@echo "$(GREEN)Starting infrastructure services...$(RESET)"
	@echo "$(YELLOW)Step 1: Starting core infrastructure...$(RESET)"
	@docker-compose up -d mysql_db mongodb redis elasticsearch loki
	@echo "$(YELLOW)Waiting for databases to initialize...$(RESET)"
	@sleep 15
	@echo "$(YELLOW)Step 2: Starting Kong API Gateway...$(RESET)"
	@docker-compose up -d kong-db
	@sleep 5
	@docker-compose up -d kong-migration
	@sleep 3
	@docker-compose up -d kong
	@echo "$(YELLOW)Step 3: Starting monitoring services...$(RESET)"
	@docker-compose up -d promtail grafana
	@echo "$(GREEN)Infrastructure ready!$(RESET)"
	@$(MAKE) --no-print-directory _show-urls

infra-down: ## Stop infrastructure services
	@echo "$(YELLOW)Stopping infrastructure services...$(RESET)"
	@docker-compose down
	@echo "$(GREEN)Infrastructure stopped$(RESET)"

infra-restart: infra-down infra-up ## Restart all infrastructure

build: ## Build all microservices
	@echo "$(GREEN)Building microservices...$(RESET)"
	@mkdir -p bin
	@for service in $(SERVICES); do \
		echo "$(YELLOW)Building $$service...$(RESET)"; \
		go build -o bin/$$service ./cmd/$$service/; \
	done
	@echo "$(GREEN)All services built successfully!$(RESET)"

run: infra-up ## Start infrastructure + all microservices
	@echo "$(GREEN)Starting all microservices...$(RESET)"
	@echo "$(YELLOW)Starting services in background...$(RESET)"
	@$(MAKE) --no-print-directory _run-services
	@echo "$(GREEN)All services running!$(RESET)"
	@echo ""
	@$(MAKE) --no-print-directory _show-service-status

dev: infra-up ## Start in development mode with auto-restart
	@echo "$(GREEN)Starting development mode...$(RESET)"
	@echo "$(YELLOW)Use Ctrl+C to stop all services$(RESET)"
	@trap 'make stop' INT; \
	$(MAKE) --no-print-directory _run-services-dev

stop: ## Stop all services
	@echo "$(YELLOW)Stopping all services...$(RESET)"
	@pkill -f "go run cmd/" 2>/dev/null || true
	@docker-compose down
	@echo "$(GREEN)All services stopped$(RESET)"

test: ## Run all tests
	@echo "$(GREEN)Running tests...$(RESET)"
	@go test -v ./...
	@echo "$(GREEN)Tests completed$(RESET)"

lint: ## Run linters
	@echo "$(GREEN)Running linters...$(RESET)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "$(YELLOW)golangci-lint not installed, using basic go vet$(RESET)"; \
		go vet ./...; \
	fi
	@echo "$(GREEN)Linting completed$(RESET)"

fmt: ## Format code
	@echo "$(GREEN)Formatting code...$(RESET)"
	@go fmt ./...
	@echo "$(GREEN)Code formatted$(RESET)"

check: fmt lint test ## Run fmt + lint + test

health: ## Check all service health
	@echo "$(GREEN)Checking service health...$(RESET)"
	@$(MAKE) --no-print-directory _check-infrastructure
	@$(MAKE) --no-print-directory _check-microservices

status: ## Show service status
	@echo "$(GREEN)Service Status:$(RESET)"
	@docker-compose ps
	@echo ""
	@echo "$(GREEN)Microservice Processes:$(RESET)"
	@pgrep -f "go run cmd/" | while read pid; do \
		ps -p $$pid -o pid,cmd 2>/dev/null || true; \
	done

logs: ## Show infrastructure logs
	@docker-compose logs --tail=50

logs-follow: ## Follow infrastructure logs
	@docker-compose logs -f

clean: ## Clean up containers and volumes
	@echo "$(YELLOW)Cleaning up containers and volumes...$(RESET)"
	@docker-compose down -v
	@docker system prune -f
	@echo "$(GREEN)Cleanup completed$(RESET)"

reset: clean infra-up ## Complete reset (clean + restart)
	@echo "$(GREEN)System reset completed$(RESET)"

demo: ## Run demo order flow
	@echo "$(GREEN)Running demo order flow...$(RESET)"
	@echo "$(YELLOW)Creating test order...$(RESET)"
	@curl -X POST http://localhost:8000/api/orders \
		-H "Content-Type: application/json" \
		-d '{"itemId":"demo-item-123","quantity":2,"userId":"demo-user","amount":149.99}' \
		-w "\n$(GREEN)Response: %{http_code}$(RESET)\n" || \
		curl -X POST http://localhost:8080/orders \
		-H "Content-Type: application/json" \
		-d '{"itemId":"demo-item-123","quantity":2,"userId":"demo-user","amount":149.99}' \
		-w "\n$(GREEN)Direct service response: %{http_code}$(RESET)\n"
	@echo "$(YELLOW)Check logs: make logs$(RESET)"
	@echo "$(YELLOW)Check Grafana: http://localhost:3000$(RESET)"

# Internal targets (prefixed with _)
_run-services:
	@mkdir -p logs
	@echo "$(BLUE)Starting Order Service...$(RESET)"
	@nohup go run cmd/order-service/main.go > logs/order-service.log 2>&1 &
	@sleep 2
	@echo "$(BLUE)Starting Payment Service...$(RESET)"
	@nohup go run cmd/payment-service/main.go > logs/payment-service.log 2>&1 &
	@sleep 2
	@echo "$(BLUE)Starting Inventory Service...$(RESET)"
	@nohup go run cmd/inventory-service/main.go > logs/inventory-service.log 2>&1 &
	@sleep 2
	@echo "$(BLUE)Starting Saga Orchestrator...$(RESET)"
	@nohup go run cmd/order-saga-orchestrator-service/main.go > logs/orchestrator.log 2>&1 &
	@sleep 2
	@echo "$(BLUE)Starting Elasticsearch Service...$(RESET)"
	@nohup go run cmd/elasticsearch-service/main.go > logs/elasticsearch-service.log 2>&1 &
	@echo "$(GREEN)All services started in background$(RESET)"

_run-services-dev:
	@mkdir -p logs
	@echo "$(BLUE)Starting services with process monitoring...$(RESET)"
	@go run cmd/order-service/main.go &
	@go run cmd/payment-service/main.go &
	@go run cmd/inventory-service/main.go &
	@go run cmd/order-saga-orchestrator-service/main.go &
	@go run cmd/elasticsearch-service/main.go &
	@wait

_show-urls:
	@echo ""
	@echo "$(GREEN)🚀 Infrastructure URLs:$(RESET)"
	@echo "   $(BLUE)Kong Gateway:$(RESET)     http://localhost:8000"
	@echo "   $(BLUE)Kong Admin:$(RESET)       http://localhost:8001"
	@echo "   $(BLUE)Grafana:$(RESET)          http://localhost:3000 (admin/admin)"
	@echo "   $(BLUE)Loki:$(RESET)             http://localhost:3100"
	@echo "   $(BLUE)MySQL:$(RESET)            localhost:3307"
	@echo "   $(BLUE)Redis:$(RESET)            localhost:6380"
	@echo "   $(BLUE)MongoDB:$(RESET)          localhost:27018"
	@echo "   $(BLUE)Elasticsearch:$(RESET)    http://localhost:9201"
	@echo ""

_show-service-status:
	@echo "$(GREEN)🎯 Service Endpoints:$(RESET)"
	@echo "   $(BLUE)Via Kong (Recommended):$(RESET)"
	@echo "     POST http://localhost:8000/api/orders"
	@echo "     GET  http://localhost:8000/api/orders/{id}"
	@echo "     GET  http://localhost:8000/health"
	@echo ""
	@echo "   $(BLUE)Direct Access:$(RESET)"
	@echo "     Order Service:        http://localhost:8080"
	@echo "     Payment Service:      http://localhost:8081"
	@echo "     Inventory Service:    http://localhost:8082"
	@echo "     Saga Orchestrator:    http://localhost:8090"
	@echo ""
	@echo "$(YELLOW)💡 Quick test: make demo$(RESET)"

_check-infrastructure:
	@echo "$(BLUE)Infrastructure Health:$(RESET)"
	@printf "  Kong Gateway:    "; curl -s http://localhost:8001/status >/dev/null 2>&1 && echo "$(GREEN)✓ Healthy$(RESET)" || echo "$(RED)✗ Down$(RESET)"
	@printf "  Loki:           "; curl -s http://localhost:3100/ready >/dev/null 2>&1 && echo "$(GREEN)✓ Ready$(RESET)" || echo "$(RED)✗ Down$(RESET)"
	@printf "  Grafana:        "; curl -s http://localhost:3000/api/health >/dev/null 2>&1 && echo "$(GREEN)✓ Healthy$(RESET)" || echo "$(RED)✗ Down$(RESET)"
	@printf "  MySQL:          "; docker-compose exec -T mysql_db mysqladmin ping -h localhost >/dev/null 2>&1 && echo "$(GREEN)✓ Connected$(RESET)" || echo "$(RED)✗ Down$(RESET)"
	@printf "  Redis:          "; docker-compose exec -T redis redis-cli ping >/dev/null 2>&1 && echo "$(GREEN)✓ Connected$(RESET)" || echo "$(RED)✗ Down$(RESET)"

_check-microservices:
	@echo "$(BLUE)Microservices Health:$(RESET)"
	@printf "  Order Service:       "; curl -s http://localhost:8080 >/dev/null 2>&1 && echo "$(GREEN)✓ Running$(RESET)" || echo "$(YELLOW)⚠ Not Started$(RESET)"
	@printf "  Payment Service:     "; curl -s http://localhost:8081 >/dev/null 2>&1 && echo "$(GREEN)✓ Running$(RESET)" || echo "$(YELLOW)⚠ Not Started$(RESET)"
	@printf "  Inventory Service:   "; curl -s http://localhost:8082 >/dev/null 2>&1 && echo "$(GREEN)✓ Running$(RESET)" || echo "$(YELLOW)⚠ Not Started$(RESET)"
	@printf "  Saga Orchestrator:   "; curl -s http://localhost:8090/health >/dev/null 2>&1 && echo "$(GREEN)✓ Running$(RESET)" || echo "$(YELLOW)⚠ Not Started$(RESET)"