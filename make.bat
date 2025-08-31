@echo off
REM Order with Saga - Windows Development Script
REM Microservices orchestration with Docker infrastructure

if "%1"=="" goto :help
if "%1"=="help" goto :help
if "%1"=="install" goto :install
if "%1"=="deps" goto :install
if "%1"=="infra-up" goto :infra-up
if "%1"=="infra-down" goto :infra-down
if "%1"=="infra-restart" goto :infra-restart
if "%1"=="build" goto :build
if "%1"=="run" goto :run
if "%1"=="dev" goto :dev
if "%1"=="stop" goto :stop
if "%1"=="test" goto :test
if "%1"=="lint" goto :lint
if "%1"=="fmt" goto :fmt
if "%1"=="check" goto :check
if "%1"=="health" goto :health
if "%1"=="status" goto :status
if "%1"=="logs" goto :logs
if "%1"=="logs-follow" goto :logs-follow
if "%1"=="clean" goto :clean
if "%1"=="reset" goto :reset
if "%1"=="demo" goto :demo

echo Unknown command: %1
goto :help

:help
echo.
echo ^[32mOrder with Saga - Development Commands^[0m
echo.
echo ^[34mInfrastructure:^[0m
echo   make install         - Install dependencies and setup
echo   make infra-up       - Start infrastructure services only
echo   make infra-down     - Stop infrastructure services  
echo   make infra-restart  - Restart all infrastructure
echo.
echo ^[34mDevelopment:^[0m
echo   make run            - Start infrastructure + all microservices
echo   make dev            - Start in development mode
echo   make build          - Build all services
echo   make stop           - Stop all services
echo.
echo ^[34mTesting ^& Quality:^[0m
echo   make test           - Run all tests
echo   make lint           - Run linters
echo   make fmt            - Format code
echo   make check          - Run fmt + lint + test
echo.
echo ^[34mMonitoring:^[0m
echo   make health         - Check all service health
echo   make status         - Show service status
echo   make logs           - Show infrastructure logs
echo   make logs-follow    - Follow infrastructure logs
echo.
echo ^[34mUtilities:^[0m
echo   make clean          - Clean up containers and volumes
echo   make reset          - Complete reset (clean + restart)
echo   make demo           - Run demo order flow
echo.
goto :eof

:install
echo Installing dependencies...
go mod download
go mod tidy
echo Creating data directories...
if not exist "data\mysql" mkdir data\mysql
if not exist "data\mongo" mkdir data\mongo  
if not exist "data\elasticsearch" mkdir data\elasticsearch
if not exist "data\redis" mkdir data\redis
if not exist "data\loki" mkdir data\loki
if not exist "logs" mkdir logs
echo Dependencies installed!
goto :eof

:infra-up
echo Starting infrastructure services...
echo Step 1: Starting core infrastructure...
docker-compose up -d mysql_db mongodb redis elasticsearch loki
echo Waiting for databases to initialize...
timeout /t 15 /nobreak >nul
echo Step 2: Starting Kong API Gateway...
docker-compose up -d kong-db
timeout /t 5 /nobreak >nul
docker-compose up -d kong-migration
timeout /t 3 /nobreak >nul
docker-compose up -d kong
echo Step 3: Starting monitoring services...
docker-compose up -d promtail grafana
echo Infrastructure ready!
call :show-urls
goto :eof

:infra-down
echo Stopping infrastructure services...
docker-compose down
echo Infrastructure stopped
goto :eof

:infra-restart
call :infra-down
call :infra-up
goto :eof

:build
echo Building microservices...
go build -o bin\order-service.exe .\cmd\order-service\
go build -o bin\payment-service.exe .\cmd\payment-service\
go build -o bin\inventory-service.exe .\cmd\inventory-service\
go build -o bin\order-saga-orchestrator-service.exe .\cmd\order-saga-orchestrator-service\
go build -o bin\elasticsearch-service.exe .\cmd\elasticsearch-service\
echo All services built successfully!
goto :eof

:run
call :infra-up
echo Starting all microservices...
call :run-services
echo All services running!
call :show-service-status
goto :eof

:dev
call :infra-up
echo Starting development mode...
echo Starting services... (Press Ctrl+C to stop)
start /B go run cmd\order-service\main.go
timeout /t 2 /nobreak >nul
start /B go run cmd\payment-service\main.go  
timeout /t 2 /nobreak >nul
start /B go run cmd\inventory-service\main.go
timeout /t 2 /nobreak >nul
start /B go run cmd\order-saga-orchestrator-service\main.go
timeout /t 2 /nobreak >nul
start /B go run cmd\elasticsearch-service\main.go
echo Services started in background
call :show-service-status
pause
goto :eof

:stop
echo Stopping all services...
taskkill /F /IM go.exe >nul 2>&1
docker-compose down
echo All services stopped
goto :eof

:test
echo Running tests...
go test -v ./...
echo Tests completed
goto :eof

:lint
echo Running linters...
go vet ./...
echo Linting completed
goto :eof

:fmt
echo Formatting code...
go fmt ./...
echo Code formatted
goto :eof

:check
call :fmt
call :lint  
call :test
goto :eof

:health
echo Checking service health...
call :check-infrastructure
call :check-microservices
goto :eof

:status
echo Service Status:
docker-compose ps
echo.
echo Microservice Processes:
tasklist /FI "IMAGENAME eq go.exe" 2>nul
goto :eof

:logs
docker-compose logs --tail=50
goto :eof

:logs-follow  
docker-compose logs -f
goto :eof

:clean
echo Cleaning up containers and volumes...
docker-compose down -v
docker system prune -f
echo Cleanup completed
goto :eof

:reset
call :clean
call :infra-up
echo System reset completed
goto :eof

:demo
echo Running demo order flow...
echo Creating test order...
curl -X POST http://localhost:8000/api/orders -H "Content-Type: application/json" -d "{\"itemId\":\"demo-item-123\",\"quantity\":2,\"userId\":\"demo-user\",\"amount\":149.99}" || curl -X POST http://localhost:8080/orders -H "Content-Type: application/json" -d "{\"itemId\":\"demo-item-123\",\"quantity\":2,\"userId\":\"demo-user\",\"amount\":149.99}"
echo Check logs: make logs
echo Check Grafana: http://localhost:3000
goto :eof

:run-services
if not exist "logs" mkdir logs
echo Starting Order Service...
start /B cmd /C "go run cmd\order-service\main.go > logs\order-service.log 2>&1"
timeout /t 2 /nobreak >nul
echo Starting Payment Service...
start /B cmd /C "go run cmd\payment-service\main.go > logs\payment-service.log 2>&1"
timeout /t 2 /nobreak >nul
echo Starting Inventory Service...
start /B cmd /C "go run cmd\inventory-service\main.go > logs\inventory-service.log 2>&1"
timeout /t 2 /nobreak >nul
echo Starting Saga Orchestrator...
start /B cmd /C "go run cmd\order-saga-orchestrator-service\main.go > logs\orchestrator.log 2>&1"
timeout /t 2 /nobreak >nul
echo Starting Elasticsearch Service...
start /B cmd /C "go run cmd\elasticsearch-service\main.go > logs\elasticsearch-service.log 2>&1"
echo All services started in background
goto :eof

:show-urls
echo.
echo 🚀 Infrastructure URLs:
echo    Kong Gateway:     http://localhost:8000
echo    Kong Admin:       http://localhost:8001
echo    Grafana:          http://localhost:3000 (admin/admin)
echo    Loki:             http://localhost:3100
echo    MySQL:            localhost:3307
echo    Redis:            localhost:6380
echo    MongoDB:          localhost:27018
echo    Elasticsearch:    http://localhost:9201
echo.
goto :eof

:show-service-status
echo 🎯 Service Endpoints:
echo    Via Kong (Recommended):
echo      POST http://localhost:8000/api/orders
echo      GET  http://localhost:8000/api/orders/{id}
echo      GET  http://localhost:8000/health
echo.
echo    Direct Access:
echo      Order Service:        http://localhost:8080
echo      Payment Service:      http://localhost:8081
echo      Inventory Service:    http://localhost:8082
echo      Saga Orchestrator:    http://localhost:8090
echo.
echo 💡 Quick test: make demo
goto :eof

:check-infrastructure
echo Infrastructure Health:
curl -s http://localhost:8001/status >nul 2>&1 && echo   Kong Gateway:    ✓ Healthy || echo   Kong Gateway:    ✗ Down
curl -s http://localhost:3100/ready >nul 2>&1 && echo   Loki:           ✓ Ready || echo   Loki:           ✗ Down  
curl -s http://localhost:3000/api/health >nul 2>&1 && echo   Grafana:        ✓ Healthy || echo   Grafana:        ✗ Down
goto :eof

:check-microservices
echo Microservices Health:
curl -s http://localhost:8080 >nul 2>&1 && echo   Order Service:       ✓ Running || echo   Order Service:       ⚠ Not Started
curl -s http://localhost:8081 >nul 2>&1 && echo   Payment Service:     ✓ Running || echo   Payment Service:     ⚠ Not Started
curl -s http://localhost:8082 >nul 2>&1 && echo   Inventory Service:   ✓ Running || echo   Inventory Service:   ⚠ Not Started
curl -s http://localhost:8090/health >nul 2>&1 && echo   Saga Orchestrator:   ✓ Running || echo   Saga Orchestrator:   ⚠ Not Started
goto :eof