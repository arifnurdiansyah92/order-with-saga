# Troubleshooting Guide

## Common Issues and Solutions

### 1. Loki Logging Not Working

**Symptoms:**
- No logs appearing in Grafana
- Error: "failed to create the docker plugin"

**Solutions:**
```bash
# Check if Loki is running
docker-compose ps loki

# Check Loki logs
docker-compose logs loki

# Verify Promtail is collecting logs
docker-compose logs promtail

# Test Loki API directly
curl http://localhost:3100/loki/api/v1/labels

# Check if Docker logging driver is available
docker plugin ls

# If json-file logging is used, manually forward logs
docker-compose logs -f mysql_db | curl -X POST \
  -H "Content-Type: application/json" \
  http://localhost:3100/loki/api/v1/push
```

### 2. Kong Gateway Issues

**Symptoms:**
- Services not accessible via Kong
- 502 Bad Gateway errors

**Solutions:**
```bash
# Check Kong status
curl http://localhost:8001/status

# Verify service registration
curl http://localhost:8001/services

# Check routes
curl http://localhost:8001/routes

# Test direct service access
curl http://localhost:8080/orders  # Should work
curl http://localhost:8000/api/orders  # Through Kong

# Check Kong configuration
docker-compose logs kong

# Reload Kong configuration
curl -X POST http://localhost:8001/config -d config=@kong.yml
```

### 3. Database Connection Issues

**Symptoms:**
- Services can't connect to MySQL
- Connection refused errors

**Solutions:**
```bash
# Check MySQL status
docker-compose ps mysql_db

# Test MySQL connection
mysql -h localhost -P 3307 -u root -p

# Check database initialization
docker-compose logs mysql_db

# Verify databases exist
mysql -h localhost -P 3307 -u root -p -e "SHOW DATABASES;"

# Restart MySQL if needed
docker-compose restart mysql_db
```

### 4. Redis Stream Issues

**Symptoms:**
- Events not being processed
- Consumer group errors

**Solutions:**
```bash
# Connect to Redis
redis-cli -p 6380

# Check streams exist
XINFO STREAMS order_events_saga

# List consumer groups
XINFO GROUPS order_events_saga

# Check pending messages
XPENDING order_events_saga orchestrator_group

# Reset consumer group if stuck
XGROUP DESTROY order_events_saga orchestrator_group
XGROUP CREATE order_events_saga orchestrator_group 0 MKSTREAM
```

### 5. Grafana Data Source Issues

**Symptoms:**
- Loki data source not working
- "Cannot connect to Loki" error

**Solutions:**
```bash
# Check Grafana logs
docker-compose logs grafana

# Verify Loki is accessible from Grafana
docker exec grafana curl http://loki:3100/ready

# Manually add Loki data source via API
curl -X POST http://admin:admin@localhost:3000/api/datasources \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Loki",
    "type": "loki",
    "url": "http://loki:3100",
    "access": "proxy",
    "isDefault": true
  }'
```

## Verification Commands

### Check All Services
```bash
# Infrastructure health check
docker-compose ps

# Service endpoints
curl http://localhost:8000/health          # Kong
curl http://localhost:8090/health          # Orchestrator
curl http://localhost:3100/ready           # Loki
curl http://localhost:3000/api/health      # Grafana
```

### Log Verification
```bash
# Check log ingestion
curl http://localhost:3100/loki/api/v1/query \
  -G -s --data-urlencode 'query={job="docker"}'

# View recent logs in Grafana
# Go to http://localhost:3000/explore
# Select Loki data source
# Working queries for Kong logs:
# Query: {service="kong"}           # Kong-specific logs
# Query: {job="kong_direct"}        # Alternative Kong logs  
# Query: {job="docker"}             # All Docker container logs
```

### Kong Testing
```bash
# Test order creation flow
curl -X POST http://localhost:8000/api/orders \
  -H "Content-Type: application/json" \
  -d '{"itemId":"test123","quantity":1,"userId":"user1","amount":99.99}'

# Check if request reaches service
docker-compose logs order-service
```

## Reset Commands

### Complete Reset
```bash
# Stop all services
docker-compose down

# Remove volumes (WARNING: deletes all data)
docker-compose down -v

# Clean up
docker system prune -f

# Restart
./docker/startup.sh  # or startup.bat on Windows
```

### Partial Reset
```bash
# Reset only logging stack
docker-compose restart loki promtail grafana

# Reset only Kong
docker-compose restart kong-db kong-migration kong

# Reset databases
docker-compose restart mysql_db mongodb redis
```