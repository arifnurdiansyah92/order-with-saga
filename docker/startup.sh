#!/bin/bash

echo "🚀 Starting Order Saga Microservices Stack"
echo "=========================================="

# Create necessary directories
echo "📁 Creating data directories..."
mkdir -p data/mysql data/mongo data/elasticsearch data/redis data/loki
mkdir -p docker/grafana docker/promtail

# Start infrastructure services first
echo "🔧 Starting infrastructure services..."
docker-compose up -d mysql_db mongodb redis elasticsearch loki

# Wait for databases to be ready
echo "⏳ Waiting for databases to initialize..."
sleep 30

# Start Kong services
echo "🌉 Starting Kong API Gateway..."
docker-compose up -d kong-db
sleep 10
docker-compose up -d kong-migration
sleep 5
docker-compose up -d kong

# Start monitoring services
echo "📊 Starting monitoring services..."
docker-compose up -d promtail grafana

echo "✅ Infrastructure ready!"
echo ""
echo "📋 Service URLs:"
echo "   • Kong Gateway: http://localhost:8000"
echo "   • Kong Admin: http://localhost:8001"
echo "   • Grafana: http://localhost:3000 (admin/admin)"
echo "   • MySQL: localhost:3307"
echo "   • Redis: localhost:6380"
echo "   • MongoDB: localhost:27018"
echo "   • Elasticsearch: http://localhost:9201"
echo ""
echo "🔥 Now run your microservices:"
echo "   go run cmd/order-service/main.go"
echo "   go run cmd/payment-service/main.go"
echo "   go run cmd/inventory-service/main.go"
echo "   go run cmd/order-saga-orchestrator-service/main.go"
echo "   go run cmd/elasticsearch-service/main.go"
echo ""
echo "🧪 Test via Kong:"
echo "   curl -X POST http://localhost:8000/api/orders -H 'Content-Type: application/json' -d '{\"itemId\":\"item123\",\"quantity\":2,\"userId\":\"user456\",\"amount\":100.50}'"