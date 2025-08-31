@echo off
echo 🚀 Starting Order Saga Microservices Stack
echo ==========================================

echo 📁 Creating data directories...
if not exist "data\mysql" mkdir data\mysql
if not exist "data\mongo" mkdir data\mongo
if not exist "data\elasticsearch" mkdir data\elasticsearch
if not exist "data\redis" mkdir data\redis
if not exist "data\loki" mkdir data\loki

echo 🔧 Starting infrastructure services...
docker-compose up -d mysql_db mongodb redis elasticsearch loki

echo ⏳ Waiting for databases to initialize...
timeout /t 30 /nobreak >nul

echo 🌉 Starting Kong API Gateway...
docker-compose up -d kong-db
timeout /t 10 /nobreak >nul
docker-compose up -d kong-migration
timeout /t 5 /nobreak >nul
docker-compose up -d kong

echo 📊 Starting monitoring services...
docker-compose up -d promtail grafana

echo ✅ Infrastructure ready!
echo.
echo 📋 Service URLs:
echo    • Kong Gateway: http://localhost:8000
echo    • Kong Admin: http://localhost:8001
echo    • Grafana: http://localhost:3000 (admin/admin)
echo    • MySQL: localhost:3307
echo    • Redis: localhost:6380
echo    • MongoDB: localhost:27018
echo    • Elasticsearch: http://localhost:9201
echo.
echo 🔥 Now run your microservices:
echo    go run cmd/order-service/main.go
echo    go run cmd/payment-service/main.go
echo    go run cmd/inventory-service/main.go
echo    go run cmd/order-saga-orchestrator-service/main.go
echo    go run cmd/elasticsearch-service/main.go
echo.
echo 🧪 Test via Kong:
echo    curl -X POST http://localhost:8000/api/orders -H "Content-Type: application/json" -d "{\"itemId\":\"item123\",\"quantity\":2,\"userId\":\"user456\",\"amount\":100.50}"

pause