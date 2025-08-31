package events

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestStreamMessage_MarshalUnmarshal(t *testing.T) {
	// Test StreamMessage serialization/deserialization
	original := StreamMessage{
		Type:    "OrderCreatedEvent",
		Payload: `{"sagaId":"test-saga-123","orderId":"order-456"}`,
	}

	// Marshal to JSON
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Failed to marshal StreamMessage: %v", err)
	}

	// Unmarshal back
	var unmarshaled StreamMessage
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal StreamMessage: %v", err)
	}

	// Verify
	if original.Type != unmarshaled.Type {
		t.Errorf("Type mismatch: expected %s, got %s", original.Type, unmarshaled.Type)
	}
	if original.Payload != unmarshaled.Payload {
		t.Errorf("Payload mismatch: expected %s, got %s", original.Payload, unmarshaled.Payload)
	}
}

func TestOrderCreatedEventPayload_Validation(t *testing.T) {
	sagaID := uuid.New().String()
	orderID := uuid.New().String()
	timestamp := time.Now()

	payload := OrderCreatedEventPayload{
		SagaID:    sagaID,
		OrderID:   orderID,
		ItemID:    "item-123",
		Quantity:  2,
		Amount:    99.99,
		UserID:    "user-456",
		CreatedAt: timestamp,
	}

	// Test JSON serialization
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to marshal OrderCreatedEventPayload: %v", err)
	}

	// Test JSON deserialization
	var unmarshaled OrderCreatedEventPayload
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal OrderCreatedEventPayload: %v", err)
	}

	// Verify all fields
	if payload.SagaID != unmarshaled.SagaID {
		t.Errorf("SagaID mismatch: expected %s, got %s", payload.SagaID, unmarshaled.SagaID)
	}
	if payload.OrderID != unmarshaled.OrderID {
		t.Errorf("OrderID mismatch: expected %s, got %s", payload.OrderID, unmarshaled.OrderID)
	}
	if payload.ItemID != unmarshaled.ItemID {
		t.Errorf("ItemID mismatch: expected %s, got %s", payload.ItemID, unmarshaled.ItemID)
	}
	if payload.Quantity != unmarshaled.Quantity {
		t.Errorf("Quantity mismatch: expected %d, got %d", payload.Quantity, unmarshaled.Quantity)
	}
	if payload.Amount != unmarshaled.Amount {
		t.Errorf("Amount mismatch: expected %.2f, got %.2f", payload.Amount, unmarshaled.Amount)
	}
	if payload.UserID != unmarshaled.UserID {
		t.Errorf("UserID mismatch: expected %s, got %s", payload.UserID, unmarshaled.UserID)
	}
}

func TestPaymentProcessedEventPayload_Serialization(t *testing.T) {
	sagaID := uuid.New().String()
	orderID := uuid.New().String()
	paymentID := uuid.New().String()
	timestamp := time.Now()

	payload := PaymentProcessedEventPayload{
		SagaID:           sagaID,
		OrderID:          orderID,
		PaymentID:        paymentID,
		AmountPaid:       150.75,
		PaymentTimestamp: timestamp,
	}

	// Test round-trip JSON serialization
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to marshal PaymentProcessedEventPayload: %v", err)
	}

	var unmarshaled PaymentProcessedEventPayload
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal PaymentProcessedEventPayload: %v", err)
	}

	// Verify critical fields
	if payload.SagaID != unmarshaled.SagaID {
		t.Errorf("SagaID mismatch: expected %s, got %s", payload.SagaID, unmarshaled.SagaID)
	}
	if payload.PaymentID != unmarshaled.PaymentID {
		t.Errorf("PaymentID mismatch: expected %s, got %s", payload.PaymentID, unmarshaled.PaymentID)
	}
	if payload.AmountPaid != unmarshaled.AmountPaid {
		t.Errorf("AmountPaid mismatch: expected %.2f, got %.2f", payload.AmountPaid, unmarshaled.AmountPaid)
	}
}

func TestStockReservedEventPayload_Serialization(t *testing.T) {
	payload := StockReservedEventPayload{
		SagaID:           "saga-123",
		OrderID:          "order-456",
		ItemID:           "item-789",
		QuantityReserved: 5,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to marshal StockReservedEventPayload: %v", err)
	}

	var unmarshaled StockReservedEventPayload
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal StockReservedEventPayload: %v", err)
	}

	if payload.QuantityReserved != unmarshaled.QuantityReserved {
		t.Errorf("QuantityReserved mismatch: expected %d, got %d", payload.QuantityReserved, unmarshaled.QuantityReserved)
	}
}

func TestProcessPaymentCommandPayload_Serialization(t *testing.T) {
	payload := ProcessPaymentCommandPayload{
		SagaID:  "saga-123",
		OrderID: "order-456",
		Amount:  249.99,
		UserID:  "user-789",
	}

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to marshal ProcessPaymentCommandPayload: %v", err)
	}

	var unmarshaled ProcessPaymentCommandPayload
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal ProcessPaymentCommandPayload: %v", err)
	}

	if payload.Amount != unmarshaled.Amount {
		t.Errorf("Amount mismatch: expected %.2f, got %.2f", payload.Amount, unmarshaled.Amount)
	}
}

func TestReserveStockCommandPayload_Validation(t *testing.T) {
	tests := []struct {
		name    string
		payload ReserveStockCommandPayload
		valid   bool
	}{
		{
			name: "Valid payload",
			payload: ReserveStockCommandPayload{
				SagaID:   "saga-123",
				OrderID:  "order-456",
				ItemID:   "item-789",
				Quantity: 3,
			},
			valid: true,
		},
		{
			name: "Empty SagaID",
			payload: ReserveStockCommandPayload{
				SagaID:   "",
				OrderID:  "order-456",
				ItemID:   "item-789",
				Quantity: 3,
			},
			valid: false,
		},
		{
			name: "Zero quantity",
			payload: ReserveStockCommandPayload{
				SagaID:   "saga-123",
				OrderID:  "order-456",
				ItemID:   "item-789",
				Quantity: 0,
			},
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.payload)
			if err != nil && tt.valid {
				t.Errorf("Expected valid payload to marshal successfully: %v", err)
				return
			}

			if err == nil {
				var unmarshaled ReserveStockCommandPayload
				err = json.Unmarshal(data, &unmarshaled)
				if err != nil && tt.valid {
					t.Errorf("Expected valid payload to unmarshal successfully: %v", err)
				}

				// Validate required fields for valid payloads
				if tt.valid {
					if unmarshaled.SagaID == "" {
						t.Error("SagaID should not be empty for valid payload")
					}
					if unmarshaled.Quantity <= 0 {
						t.Error("Quantity should be positive for valid payload")
					}
				}
			}
		})
	}
}

func TestEventPayloadWithStreamMessage_Integration(t *testing.T) {
	// Test complete flow: Event -> JSON -> StreamMessage -> JSON -> Event
	originalEvent := OrderCreatedEventPayload{
		SagaID:    "saga-integration-test",
		OrderID:   "order-integration-test",
		ItemID:    "item-integration",
		Quantity:  1,
		Amount:    29.99,
		UserID:    "user-integration",
		CreatedAt: time.Now(),
	}

	// Step 1: Marshal event to JSON
	eventJSON, err := json.Marshal(originalEvent)
	if err != nil {
		t.Fatalf("Failed to marshal event: %v", err)
	}

	// Step 2: Create StreamMessage
	streamMsg := StreamMessage{
		Type:    "OrderCreatedEvent",
		Payload: string(eventJSON),
	}

	// Step 3: Marshal StreamMessage
	streamJSON, err := json.Marshal(streamMsg)
	if err != nil {
		t.Fatalf("Failed to marshal StreamMessage: %v", err)
	}

	// Step 4: Unmarshal StreamMessage
	var reconstructedStreamMsg StreamMessage
	err = json.Unmarshal(streamJSON, &reconstructedStreamMsg)
	if err != nil {
		t.Fatalf("Failed to unmarshal StreamMessage: %v", err)
	}

	// Step 5: Unmarshal payload back to event
	var reconstructedEvent OrderCreatedEventPayload
	err = json.Unmarshal([]byte(reconstructedStreamMsg.Payload), &reconstructedEvent)
	if err != nil {
		t.Fatalf("Failed to unmarshal event from payload: %v", err)
	}

	// Verify the round-trip worked
	if originalEvent.SagaID != reconstructedEvent.SagaID {
		t.Errorf("SagaID lost in round-trip: expected %s, got %s", originalEvent.SagaID, reconstructedEvent.SagaID)
	}
	if originalEvent.Amount != reconstructedEvent.Amount {
		t.Errorf("Amount lost in round-trip: expected %.2f, got %.2f", originalEvent.Amount, reconstructedEvent.Amount)
	}
}

// Benchmark tests for performance
func BenchmarkStreamMessage_Marshal(b *testing.B) {
	msg := StreamMessage{
		Type:    "OrderCreatedEvent",
		Payload: `{"sagaId":"test","orderId":"test","amount":100.50}`,
	}

	for i := 0; i < b.N; i++ {
		_, err := json.Marshal(msg)
		if err != nil {
			b.Fatalf("Marshal failed: %v", err)
		}
	}
}

func BenchmarkStreamMessage_Unmarshal(b *testing.B) {
	data := []byte(`{"type":"OrderCreatedEvent","payload":"{\"sagaId\":\"test\",\"orderId\":\"test\",\"amount\":100.50}"}`)

	for i := 0; i < b.N; i++ {
		var msg StreamMessage
		err := json.Unmarshal(data, &msg)
		if err != nil {
			b.Fatalf("Unmarshal failed: %v", err)
		}
	}
}
