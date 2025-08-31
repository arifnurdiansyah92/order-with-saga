#!/bin/bash

# Template Customization Script
# Usage: ./scripts/customize-template.sh [business-case] [your-github-username] [new-repo-name]

set -e

BUSINESS_CASE=${1:-"custom"}
GITHUB_USER=${2:-"yourusername"}
REPO_NAME=${3:-"my-saga-project"}

echo "🚀 Customizing Order-with-Saga template for: $BUSINESS_CASE"
echo "👤 GitHub User: $GITHUB_USER"
echo "📦 Repository: $REPO_NAME"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_step() {
    echo -e "${BLUE}==>${NC} $1"
}

print_success() {
    echo -e "${GREEN}✅${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}⚠️${NC} $1"
}

print_error() {
    echo -e "${RED}❌${NC} $1"
}

# Step 1: Update go.mod
print_step "Updating go.mod module name..."
OLD_MODULE="github.com/arifnurdiansyah92/order-with-saga"
NEW_MODULE="github.com/$GITHUB_USER/$REPO_NAME"

sed -i.bak "s|$OLD_MODULE|$NEW_MODULE|g" go.mod
print_success "Updated go.mod"

# Step 2: Update all import statements in Go files
print_step "Updating import statements in Go files..."
find . -name "*.go" -not -path "./vendor/*" -exec sed -i.bak "s|$OLD_MODULE|$NEW_MODULE|g" {} \;
print_success "Updated Go import statements"

# Step 3: Update README.md with new repository info
print_step "Updating README.md..."
sed -i.bak "s|arifnurdiansyah92/order-with-saga|$GITHUB_USER/$REPO_NAME|g" README.md
sed -i.bak "s|cd order-with-saga|cd $REPO_NAME|g" README.md
print_success "Updated README.md"

# Step 4: Update other documentation files
print_step "Updating documentation files..."
find docs/ -name "*.md" -exec sed -i.bak "s|arifnurdiansyah92/order-with-saga|$GITHUB_USER/$REPO_NAME|g" {} \;
sed -i.bak "s|arifnurdiansyah92/order-with-saga|$GITHUB_USER/$REPO_NAME|g" CONTRIBUTING.md
sed -i.bak "s|arifnurdiansyah92/order-with-saga|$GITHUB_USER/$REPO_NAME|g" CHANGELOG.md
print_success "Updated documentation files"

# Step 5: Business case specific customizations
case $BUSINESS_CASE in
    "hotel")
        print_step "Applying hotel booking customizations..."
        
        # Rename services
        [ -d "cmd/order-service" ] && mv cmd/order-service cmd/booking-service
        [ -d "cmd/inventory-service" ] && mv cmd/inventory-service cmd/room-service
        [ -d "cmd/order-saga-orchestrator-service" ] && mv cmd/order-saga-orchestrator-service cmd/booking-orchestrator-service
        
        # Update service references in key files
        sed -i.bak 's/order-service/booking-service/g' docker-compose.yml
        sed -i.bak 's/inventory-service/room-service/g' docker-compose.yml
        sed -i.bak 's/order-saga-orchestrator-service/booking-orchestrator-service/g' docker-compose.yml
        
        # Update Kong config
        sed -i.bak 's/order-service/booking-service/g' kong.yml
        sed -i.bak 's/inventory-service/room-service/g' kong.yml
        sed -i.bak 's/\/api\/orders/\/api\/bookings/g' kong.yml
        sed -i.bak 's/\/api\/inventory/\/api\/rooms/g' kong.yml
        
        # Update Makefile
        sed -i.bak 's/order-service/booking-service/g' Makefile
        sed -i.bak 's/inventory-service/room-service/g' Makefile
        sed -i.bak 's/order-saga-orchestrator-service/booking-orchestrator-service/g' Makefile
        
        print_success "Applied hotel booking customizations"
        print_warning "Don't forget to update database schemas in docker/mysql/init.sql"
        print_warning "Update event definitions in pkg/events/events.go"
        ;;
        
    "banking")
        print_step "Applying banking/transfer customizations..."
        
        # Rename services
        [ -d "cmd/order-service" ] && mv cmd/order-service cmd/transfer-service
        [ -d "cmd/payment-service" ] && mv cmd/payment-service cmd/account-service
        [ -d "cmd/inventory-service" ] && mv cmd/inventory-service cmd/fraud-service
        [ -d "cmd/elasticsearch-service" ] && mv cmd/elasticsearch-service cmd/audit-service
        [ -d "cmd/order-saga-orchestrator-service" ] && mv cmd/order-saga-orchestrator-service cmd/transfer-orchestrator-service
        
        # Update configuration files
        sed -i.bak 's/order-service/transfer-service/g' docker-compose.yml kong.yml Makefile
        sed -i.bak 's/payment-service/account-service/g' docker-compose.yml kong.yml Makefile
        sed -i.bak 's/inventory-service/fraud-service/g' docker-compose.yml kong.yml Makefile
        sed -i.bak 's/elasticsearch-service/audit-service/g' docker-compose.yml kong.yml Makefile
        sed -i.bak 's/order-saga-orchestrator-service/transfer-orchestrator-service/g' docker-compose.yml kong.yml Makefile
        
        # Update API paths
        sed -i.bak 's/\/api\/orders/\/api\/transfers/g' kong.yml
        sed -i.bak 's/\/api\/payments/\/api\/accounts/g' kong.yml
        sed -i.bak 's/\/api\/inventory/\/api\/fraud-check/g' kong.yml
        
        print_success "Applied banking/transfer customizations"
        print_warning "Update database schemas for transfer entities"
        print_warning "Implement fraud detection logic in fraud-service"
        ;;
        
    "manufacturing")
        print_step "Applying manufacturing customizations..."
        
        # Rename services  
        [ -d "cmd/order-service" ] && mv cmd/order-service cmd/production-service
        [ -d "cmd/payment-service" ] && mv cmd/payment-service cmd/cost-service
        [ -d "cmd/inventory-service" ] && mv cmd/inventory-service cmd/material-service
        [ -d "cmd/elasticsearch-service" ] && mv cmd/elasticsearch-service cmd/quality-service
        [ -d "cmd/order-saga-orchestrator-service" ] && mv cmd/order-saga-orchestrator-service cmd/production-orchestrator-service
        
        # Update configurations
        sed -i.bak 's/order-service/production-service/g' docker-compose.yml kong.yml Makefile
        sed -i.bak 's/payment-service/cost-service/g' docker-compose.yml kong.yml Makefile
        sed -i.bak 's/inventory-service/material-service/g' docker-compose.yml kong.yml Makefile
        sed -i.bak 's/elasticsearch-service/quality-service/g' docker-compose.yml kong.yml Makefile
        sed -i.bak 's/order-saga-orchestrator-service/production-orchestrator-service/g' docker-compose.yml kong.yml Makefile
        
        # Update API paths
        sed -i.bak 's/\/api\/orders/\/api\/production/g' kong.yml
        sed -i.bak 's/\/api\/payments/\/api\/costs/g' kong.yml
        sed -i.bak 's/\/api\/inventory/\/api\/materials/g' kong.yml
        
        print_success "Applied manufacturing customizations"
        print_warning "Update schemas for production orders and material tracking"
        ;;
        
    *)
        print_warning "No specific customizations applied for business case: $BUSINESS_CASE"
        print_warning "Available options: hotel, banking, manufacturing"
        ;;
esac

# Step 6: Clean up backup files
print_step "Cleaning up backup files..."
find . -name "*.bak" -delete 2>/dev/null || true
print_success "Cleaned up backup files"

# Step 7: Update git remote
print_step "Updating git remote..."
if git remote get-url origin >/dev/null 2>&1; then
    git remote set-url origin "https://github.com/$GITHUB_USER/$REPO_NAME.git"
    print_success "Updated git remote origin"
else
    print_warning "Git remote origin not found. You can set it manually:"
    echo "git remote add origin https://github.com/$GITHUB_USER/$REPO_NAME.git"
fi

# Step 8: Generate summary
print_step "Customization Summary"
echo ""
echo -e "${GREEN}✅ Template customized successfully!${NC}"
echo ""
echo -e "${BLUE}📋 Next Steps:${NC}"
echo "1. Review and update database schemas in docker/mysql/init.sql"
echo "2. Update event definitions in pkg/events/events.go"
echo "3. Modify service logic in cmd/*/main.go files"
echo "4. Update API documentation"
echo "5. Test the customized system:"
echo "   make run"
echo "   make health"
echo ""
echo -e "${BLUE}📚 Documentation:${NC}"
echo "- Architecture: docs/ARCHITECTURE.md"
echo "- Saga Pattern: docs/SAGA_PATTERN.md"
echo "- Customization: docs/TEMPLATE_CUSTOMIZATION.md"
echo ""
echo -e "${BLUE}🔧 Configuration Files Updated:${NC}"
echo "- go.mod (module name)"
echo "- docker-compose.yml (services)"
echo "- kong.yml (API routes)"
echo "- Makefile (build targets)"
echo "- All documentation files"
echo ""

if [ "$BUSINESS_CASE" != "custom" ]; then
    echo -e "${YELLOW}⚠️ Business-Specific TODOs:${NC}"
    echo "- Update database schemas for $BUSINESS_CASE entities"
    echo "- Implement business logic in renamed services"
    echo "- Update event definitions and saga flow"
    echo "- Add business-specific validation rules"
    echo "- Update API specifications"
fi

echo ""
echo -e "${GREEN}🎉 Happy coding with your customized saga template!${NC}"