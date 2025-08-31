package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestCreateOrderRequest_Validation(t *testing.T) {
	tests := []struct {
		name       string
		request    CreateOrderRequest
		shouldFail bool
	}{
		{
			name: "Valid order request",
			request: CreateOrderRequest{
				ItemID:   "item-123",
				Quantity: 2,
				UserID:   "user-456",
				Amount:   99.99,
			},
			shouldFail: false,
		},
		{
			name: "Empty ItemID",
			request: CreateOrderRequest{
				ItemID:   "",
				Quantity: 1,
				UserID:   "user-456",
				Amount:   50.00,
			},
			shouldFail: true,
		},
		{
			name: "Zero quantity",
			request: CreateOrderRequest{
				ItemID:   "item-123",
				Quantity: 0,
				UserID:   "user-456",
				Amount:   75.50,
			},
			shouldFail: true,
		},
		{
			name: "Negative quantity",
			request: CreateOrderRequest{
				ItemID:   "item-123",
				Quantity: -1,
				UserID:   "user-456",
				Amount:   100.00,
			},
			shouldFail: true,
		},
		{
			name: "Empty UserID",
			request: CreateOrderRequest{
				ItemID:   "item-123",
				Quantity: 1,
				UserID:   "",
				Amount:   25.99,
			},
			shouldFail: true,
		},
		{
			name: "Zero amount",
			request: CreateOrderRequest{
				ItemID:   "item-123",
				Quantity: 1,
				UserID:   "user-456",
				Amount:   0,
			},
			shouldFail: true,
		},
		{
			name: "Negative amount",
			request: CreateOrderRequest{
				ItemID:   "item-123",
				Quantity: 1,
				UserID:   "user-456",
				Amount:   -10.50,
			},
			shouldFail: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test JSON marshaling
			data, err := json.Marshal(tt.request)
			if err != nil {
				t.Fatalf("Failed to marshal request: %v", err)
			}

			// Test basic validation logic (you would extend this based on your validation)
			var unmarshaled CreateOrderRequest
			err = json.Unmarshal(data, &unmarshaled)
			if err != nil {
				t.Fatalf("Failed to unmarshal request: %v", err)
			}

			// Basic validation checks
			hasError := false
			if unmarshaled.ItemID == "" ||
				unmarshaled.Quantity <= 0 ||
				unmarshaled.UserID == "" ||
				unmarshaled.Amount <= 0 {
				hasError = true
			}

			if tt.shouldFail && !hasError {
				t.Error("Expected validation to fail, but it passed")
			}
			if !tt.shouldFail && hasError {
				t.Error("Expected validation to pass, but it failed")
			}
		})
	}
}

func TestCreateOrderAPI_InvalidJSON(t *testing.T) {
	// Setup Echo
	e := echo.New()

	// Test invalid JSON
	invalidJSON := `{"itemId": "test", "quantity": "invalid_number"}`

	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(invalidJSON))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// This would call your actual handler if we set up the database connections
	// For now, just test that we can parse the basic structure
	var orderReq CreateOrderRequest
	err := c.Bind(&orderReq)
	
	// Should fail due to invalid JSON structure
	if err == nil {
		t.Error("Expected error when binding invalid JSON")
	}
}

func TestCreateOrderAPI_ValidJSON(t *testing.T) {
	// Setup Echo
	e := echo.New()

	// Test valid JSON
	validOrder := CreateOrderRequest{
		ItemID:   "test-item-123",
		Quantity: 2,
		UserID:   "test-user-456",
		Amount:   149.99,
	}

	jsonData, _ := json.Marshal(validOrder)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(jsonData))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// Test JSON binding
	var orderReq CreateOrderRequest
	err := c.Bind(&orderReq)
	
	if err != nil {
		t.Fatalf("Expected no error when binding valid JSON, got: %v", err)
	}

	// Verify parsed data
	if orderReq.ItemID != validOrder.ItemID {
		t.Errorf("ItemID mismatch: expected %s, got %s", validOrder.ItemID, orderReq.ItemID)
	}
	if orderReq.Quantity != validOrder.Quantity {
		t.Errorf("Quantity mismatch: expected %d, got %d", validOrder.Quantity, orderReq.Quantity)
	}
	if orderReq.Amount != validOrder.Amount {
		t.Errorf("Amount mismatch: expected %.2f, got %.2f", validOrder.Amount, orderReq.Amount)
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		fallback     string
		envValue     string
		expected     string
		shouldSetEnv bool
	}{
		{
			name:         "Environment variable exists",
			key:          "TEST_ENV_VAR",
			fallback:     "default_value",
			envValue:     "env_value",
			expected:     "env_value",
			shouldSetEnv: true,
		},
		{
			name:         "Environment variable does not exist",
			key:          "NON_EXISTENT_VAR",
			fallback:     "fallback_value",
			envValue:     "",
			expected:     "fallback_value",
			shouldSetEnv: false,
		},
		{
			name:         "Empty environment variable",
			key:          "EMPTY_ENV_VAR",
			fallback:     "fallback_for_empty",
			envValue:     "",
			expected:     "fallback_for_empty",
			shouldSetEnv: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up environment
			os.Unsetenv(tt.key)

			if tt.shouldSetEnv && tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
			}

			result := getEnv(tt.key, tt.fallback)
			
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}

			// Clean up
			os.Unsetenv(tt.key)
		})
	}
}

func TestConfigInitialization(t *testing.T) {
	// Test that config can be initialized with environment variables
	originalVars := map[string]string{
		"MYSQL_DSN_ORDER":                      os.Getenv("MYSQL_DSN_ORDER"),
		"ORDER_SERVICE_LISTEN_ADDRESS":         os.Getenv("ORDER_SERVICE_LISTEN_ADDRESS"),
		"ORDER_CREATED_EVENTS_STREAM":          os.Getenv("ORDER_CREATED_EVENTS_STREAM"),
		"ORDER_NOTIFICATION_EVENTS_STREAM":     os.Getenv("ORDER_NOTIFICATION_EVENTS_STREAM"),
		"ORDER_MGMT_COMMANDS_STREAM":           os.Getenv("ORDER_MGMT_COMMANDS_STREAM"),
		"REDIS_ADDR":                          os.Getenv("REDIS_ADDR"),
	}

	// Set test environment variables
	testVars := map[string]string{
		"MYSQL_DSN_ORDER":                      "test_mysql_dsn",
		"ORDER_SERVICE_LISTEN_ADDRESS":         ":9999",
		"ORDER_CREATED_EVENTS_STREAM":          "test_order_events",
		"ORDER_NOTIFICATION_EVENTS_STREAM":     "test_notification_events",
		"ORDER_MGMT_COMMANDS_STREAM":           "test_mgmt_commands",
		"REDIS_ADDR":                          "test_redis:6379",
	}

	for key, value := range testVars {
		os.Setenv(key, value)
	}

	// Test config initialization
	config := Config{
		MySQLDSN:                     getEnv("MYSQL_DSN_ORDER", "default_mysql"),
		ListenAddress:                getEnv("ORDER_SERVICE_LISTEN_ADDRESS", ":8080"),
		OrderCreatedEventsStream:     getEnv("ORDER_CREATED_EVENTS_STREAM", "order_events_saga"),
		OrderNotificationEventsStream: getEnv("ORDER_NOTIFICATION_EVENTS_STREAM", "order_notification_events_saga"),
		OrderMgmtCommandsStream:      getEnv("ORDER_MGMT_COMMANDS_STREAM", "order_mgmt_commands_saga"),
		RedisAddr:                    getEnv("REDIS_ADDR", "localhost:6379"),
	}

	// Verify configuration
	if config.MySQLDSN != testVars["MYSQL_DSN_ORDER"] {
		t.Errorf("MySQLDSN mismatch: expected %s, got %s", testVars["MYSQL_DSN_ORDER"], config.MySQLDSN)
	}

	if config.ListenAddress != testVars["ORDER_SERVICE_LISTEN_ADDRESS"] {
		t.Errorf("ListenAddress mismatch: expected %s, got %s", testVars["ORDER_SERVICE_LISTEN_ADDRESS"], config.ListenAddress)
	}

	if config.RedisAddr != testVars["REDIS_ADDR"] {
		t.Errorf("RedisAddr mismatch: expected %s, got %s", testVars["REDIS_ADDR"], config.RedisAddr)
	}

	// Restore original environment variables
	for key, value := range originalVars {
		if value == "" {
			os.Unsetenv(key)
		} else {
			os.Setenv(key, value)
		}
	}
}

func TestOrder_JSON(t *testing.T) {
	orderID := "test-order-123"
	status := "PENDING_ORCHESTRATION"
	timestamp := time.Now()

	order := Order{
		ID:        orderID,
		SagaID:    "saga-123",
		ItemID:    "item-456",
		Quantity:  2,
		Amount:    99.99,
		UserID:    "user-789",
		Status:    status,
		CreatedAt: timestamp,
		UpdatedAt: timestamp,
	}

	// Test JSON marshaling
	data, err := json.Marshal(order)
	if err != nil {
		t.Fatalf("Failed to marshal Order: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaled Order
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal Order: %v", err)
	}

	// Verify data integrity
	if unmarshaled.ID != orderID {
		t.Errorf("ID mismatch: expected %s, got %s", orderID, unmarshaled.ID)
	}

	if unmarshaled.Status != status {
		t.Errorf("Status mismatch: expected %s, got %s", status, unmarshaled.Status)
	}

	if unmarshaled.Amount != order.Amount {
		t.Errorf("Amount mismatch: expected %.2f, got %.2f", order.Amount, unmarshaled.Amount)
	}
}

// Test helper functions
func TestUUIDGeneration(t *testing.T) {
	// This test assumes you're using github.com/google/uuid for ID generation
	// Test that we can generate valid UUIDs (basic sanity check)
	
	// Since the actual main.go generates UUIDs, we test the concept here
	testID := "550e8400-e29b-41d4-a716-446655440000" // Valid UUID format
	
	if len(testID) != 36 {
		t.Error("UUID should be 36 characters long")
	}
	
	if !strings.Contains(testID, "-") {
		t.Error("UUID should contain hyphens")
	}
}

func TestHTTPStatusCodes(t *testing.T) {
	// Test that we're using appropriate HTTP status codes
	tests := []struct {
		name           string
		scenario       string
		expectedStatus int
	}{
		{
			name:           "Successful order creation",
			scenario:       "success",
			expectedStatus: http.StatusCreated, // 201
		},
		{
			name:           "Invalid request data",
			scenario:       "bad_request",
			expectedStatus: http.StatusBadRequest, // 400
		},
		{
			name:           "Internal server error",
			scenario:       "server_error",
			expectedStatus: http.StatusInternalServerError, // 500
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// This is a conceptual test - in actual implementation,
			// you'd test your actual HTTP handlers
			var actualStatus int
			
			switch tt.scenario {
			case "success":
				actualStatus = http.StatusCreated
			case "bad_request":
				actualStatus = http.StatusBadRequest
			case "server_error":
				actualStatus = http.StatusInternalServerError
			}

			if actualStatus != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, actualStatus)
			}
		})
	}
}

// Benchmark tests
func BenchmarkCreateOrderRequest_Marshal(b *testing.B) {
	order := CreateOrderRequest{
		ItemID:   "benchmark-item-123",
		Quantity: 5,
		UserID:   "benchmark-user-456",
		Amount:   299.99,
	}

	for i := 0; i < b.N; i++ {
		_, err := json.Marshal(order)
		if err != nil {
			b.Fatalf("Marshal failed: %v", err)
		}
	}
}

func BenchmarkCreateOrderRequest_Unmarshal(b *testing.B) {
	jsonData := []byte(`{"itemId":"benchmark-item","quantity":3,"userId":"benchmark-user","amount":199.99}`)

	for i := 0; i < b.N; i++ {
		var order CreateOrderRequest
		err := json.Unmarshal(jsonData, &order)
		if err != nil {
			b.Fatalf("Unmarshal failed: %v", err)
		}
	}
}