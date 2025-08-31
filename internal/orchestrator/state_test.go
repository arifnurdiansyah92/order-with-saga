package orchestrator

import (
	"testing"
	"time"

	"github.com/arifnurdiansyah92/order-with-saga/pkg/events"
)

func TestCreateSagaInstance(t *testing.T) {
	// Clear any existing sagas
	clearSagas()

	payload := events.OrderCreatedEventPayload{
		SagaID:    "existing-saga-id", // This should be ignored and new one generated
		OrderID:   "test-order-123",
		ItemID:    "test-item-456",
		Quantity:  3,
		Amount:    149.99,
		UserID:    "test-user-789",
		CreatedAt: time.Now(),
	}

	saga := CreateSagaInstance(payload)

	// Verify saga was created correctly
	if saga == nil {
		t.Fatal("CreateSagaInstance returned nil")
	}

	if saga.SagaID == "" {
		t.Error("SagaID should not be empty")
	}

	if saga.SagaID == payload.SagaID {
		t.Error("New SagaID should be generated, not use the one from payload")
	}

	if saga.OrderID != payload.OrderID {
		t.Errorf("OrderID mismatch: expected %s, got %s", payload.OrderID, saga.OrderID)
	}

	if saga.ItemID != payload.ItemID {
		t.Errorf("ItemID mismatch: expected %s, got %s", payload.ItemID, saga.ItemID)
	}

	if saga.Quantity != payload.Quantity {
		t.Errorf("Quantity mismatch: expected %d, got %d", payload.Quantity, saga.Quantity)
	}

	if saga.Amount != payload.Amount {
		t.Errorf("Amount mismatch: expected %.2f, got %.2f", payload.Amount, saga.Amount)
	}

	if saga.UserID != payload.UserID {
		t.Errorf("UserID mismatch: expected %s, got %s", payload.UserID, saga.UserID)
	}

	if saga.State != SagaStateStarted {
		t.Errorf("Initial state should be %s, got %s", SagaStateStarted, saga.State)
	}

	if saga.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}

	if saga.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set")
	}

	// Verify saga is stored in memory
	retrieved, exists := GetSagaInstance(payload.OrderID)
	if !exists {
		t.Error("Saga should exist in memory after creation")
	}

	if retrieved.SagaID != saga.SagaID {
		t.Error("Retrieved saga should match created saga")
	}
}

func TestGetSagaInstance(t *testing.T) {
	clearSagas()

	orderID := "test-order-get-saga"

	// Test getting non-existent saga
	_, exists := GetSagaInstance(orderID)
	if exists {
		t.Error("Should not find saga that doesn't exist")
	}

	// Create a saga
	payload := events.OrderCreatedEventPayload{
		OrderID:   orderID,
		ItemID:    "item-123",
		Quantity:  1,
		Amount:    50.00,
		UserID:    "user-123",
		CreatedAt: time.Now(),
	}

	created := CreateSagaInstance(payload)

	// Test getting existing saga
	retrieved, exists := GetSagaInstance(orderID)
	if !exists {
		t.Error("Should find saga that exists")
	}

	if retrieved.SagaID != created.SagaID {
		t.Error("Retrieved saga ID should match created saga ID")
	}

	if retrieved.State != SagaStateStarted {
		t.Errorf("Retrieved saga state should be %s", SagaStateStarted)
	}
}

func TestUpdateSagaState(t *testing.T) {
	clearSagas()

	orderID := "test-order-update-state"
	payload := events.OrderCreatedEventPayload{
		OrderID:   orderID,
		ItemID:    "item-123",
		Quantity:  1,
		Amount:    75.50,
		UserID:    "user-123",
		CreatedAt: time.Now(),
	}

	// Create saga
	created := CreateSagaInstance(payload)
	originalUpdateTime := created.UpdatedAt

	// Small delay to ensure time difference
	time.Sleep(1 * time.Millisecond)

	// Test updating existing saga
	updated, exists := UpdateSagaState(orderID, SagaStateAwaitingPayment)
	if !exists {
		t.Error("Should successfully update existing saga")
	}

	if updated.State != SagaStateAwaitingPayment {
		t.Errorf("State should be updated to %s, got %s", SagaStateAwaitingPayment, updated.State)
	}

	if !updated.UpdatedAt.After(originalUpdateTime) {
		t.Error("UpdatedAt should be updated when state changes")
	}

	// Verify the change persisted
	retrieved, _ := GetSagaInstance(orderID)
	if retrieved.State != SagaStateAwaitingPayment {
		t.Error("State change should persist in memory")
	}

	// Test updating non-existent saga
	_, exists = UpdateSagaState("non-existent-order", SagaStateFailed)
	if exists {
		t.Error("Should not be able to update non-existent saga")
	}
}

func TestUpdateSagaPaymentID(t *testing.T) {
	clearSagas()

	orderID := "test-order-payment-id"
	paymentID := "payment-12345"

	payload := events.OrderCreatedEventPayload{
		OrderID:   orderID,
		ItemID:    "item-123",
		Quantity:  2,
		Amount:    99.99,
		UserID:    "user-123",
		CreatedAt: time.Now(),
	}

	// Create saga
	created := CreateSagaInstance(payload)
	originalUpdateTime := created.UpdatedAt

	if created.PaymentID != "" {
		t.Error("PaymentID should be empty initially")
	}

	// Small delay to ensure time difference
	time.Sleep(1 * time.Millisecond)

	// Update payment ID
	UpdateSagaPaymentID(orderID, paymentID)

	// Verify update
	retrieved, exists := GetSagaInstance(orderID)
	if !exists {
		t.Fatal("Saga should still exist after updating payment ID")
	}

	if retrieved.PaymentID != paymentID {
		t.Errorf("PaymentID should be updated to %s, got %s", paymentID, retrieved.PaymentID)
	}

	if !retrieved.UpdatedAt.After(originalUpdateTime) {
		t.Error("UpdatedAt should be updated when PaymentID changes")
	}

	// Test updating non-existent saga (should not panic)
	UpdateSagaPaymentID("non-existent-order", "some-payment-id")
}

func TestSagaStateTransitions(t *testing.T) {
	clearSagas()

	orderID := "test-order-transitions"
	payload := events.OrderCreatedEventPayload{
		OrderID:   orderID,
		ItemID:    "item-123",
		Quantity:  1,
		Amount:    100.00,
		UserID:    "user-123",
		CreatedAt: time.Now(),
	}

	// Create saga and test happy path transitions
	CreateSagaInstance(payload)

	// Test typical successful flow
	transitions := []string{
		SagaStateAwaitingPayment,
		SagaStatePaymentCompleted,
		SagaStateAwaitingStock,
		SagaStateStockReserved,
		SagaStateAwaitingIndexing,
		SagaStateIndexingCompleted,
		SagaStateCompleted,
	}

	for _, expectedState := range transitions {
		updated, exists := UpdateSagaState(orderID, expectedState)
		if !exists {
			t.Fatalf("Failed to update saga to state %s", expectedState)
		}

		if updated.State != expectedState {
			t.Errorf("Expected state %s, got %s", expectedState, updated.State)
		}
	}
}

func TestSagaCompensationFlow(t *testing.T) {
	clearSagas()

	orderID := "test-order-compensation"
	payload := events.OrderCreatedEventPayload{
		OrderID:   orderID,
		ItemID:    "item-123",
		Quantity:  1,
		Amount:    200.00,
		UserID:    "user-123",
		CreatedAt: time.Now(),
	}

	CreateSagaInstance(payload)

	// Simulate failure after payment completed
	UpdateSagaState(orderID, SagaStateAwaitingPayment)
	UpdateSagaState(orderID, SagaStatePaymentCompleted)
	UpdateSagaPaymentID(orderID, "payment-to-refund")

	// Stock reservation fails, trigger compensation
	UpdateSagaState(orderID, SagaStateStockReservationFailed)
	UpdateSagaState(orderID, SagaStateCompensatingPayment)
	UpdateSagaState(orderID, SagaStatePaymentRefunded)
	UpdateSagaState(orderID, SagaStateFailed)

	// Verify final state
	final, exists := GetSagaInstance(orderID)
	if !exists {
		t.Fatal("Saga should exist after compensation flow")
	}

	if final.State != SagaStateFailed {
		t.Errorf("Final state should be %s after compensation, got %s", SagaStateFailed, final.State)
	}

	if final.PaymentID != "payment-to-refund" {
		t.Error("PaymentID should be preserved during compensation")
	}
}

func TestConcurrentSagaOperations(t *testing.T) {
	clearSagas()

	// Test concurrent saga creation
	numGoroutines := 10
	done := make(chan bool, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			payload := events.OrderCreatedEventPayload{
				OrderID:   "concurrent-order-" + string(rune(index+'0')),
				ItemID:    "item-concurrent",
				Quantity:  1,
				Amount:    float64(index * 10),
				UserID:    "user-concurrent",
				CreatedAt: time.Now(),
			}

			saga := CreateSagaInstance(payload)
			if saga == nil {
				t.Errorf("Failed to create saga for order %s", payload.OrderID)
			}

			// Test concurrent state updates
			UpdateSagaState(payload.OrderID, SagaStateAwaitingPayment)
			UpdateSagaPaymentID(payload.OrderID, "payment-"+string(rune(index+'0')))

			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		<-done
	}

	// Verify all sagas were created correctly
	for i := 0; i < numGoroutines; i++ {
		orderID := "concurrent-order-" + string(rune(i+'0'))
		saga, exists := GetSagaInstance(orderID)
		if !exists {
			t.Errorf("Saga for order %s should exist", orderID)
			continue
		}

		if saga.State != SagaStateAwaitingPayment {
			t.Errorf("Saga for order %s should be in AWAITING_PAYMENT state", orderID)
		}

		expectedPaymentID := "payment-" + string(rune(i+'0'))
		if saga.PaymentID != expectedPaymentID {
			t.Errorf("Payment ID mismatch for order %s: expected %s, got %s", orderID, expectedPaymentID, saga.PaymentID)
		}
	}
}

func TestSagaStateConstants(t *testing.T) {
	// Verify all state constants are defined
	expectedStates := []string{
		SagaStateStarted,
		SagaStateAwaitingPayment,
		SagaStatePaymentCompleted,
		SagaStatePaymentFailed,
		SagaStateAwaitingStock,
		SagaStateStockReserved,
		SagaStateStockReservationFailed,
		SagaStateAwaitingIndexing,
		SagaStateIndexingCompleted,
		SagaStateIndexingFailed,
		SagaStateCompleted,
		SagaStateFailed,
		SagaStateCompensatingPayment,
		SagaStatePaymentRefunded,
		SagaStateCompensatingStock,
		SagaStateCompensatingIndexing,
		SagaStateCompensationFailedPayment,
		SagaStateCompensationFailedStock,
		SagaStateCompensated,
	}

	for _, state := range expectedStates {
		if state == "" {
			t.Error("State constant should not be empty")
		}
	}
}

// Helper function to clear sagas for testing
func clearSagas() {
	sagasLock.Lock()
	defer sagasLock.Unlock()
	activeSagas = make(map[string]*SagaInstance)
}

// Benchmark tests
func BenchmarkCreateSagaInstance(b *testing.B) {
	clearSagas()

	payload := events.OrderCreatedEventPayload{
		OrderID:   "benchmark-order",
		ItemID:    "benchmark-item",
		Quantity:  1,
		Amount:    100.00,
		UserID:    "benchmark-user",
		CreatedAt: time.Now(),
	}

	for i := 0; i < b.N; i++ {
		// Use different order IDs for each iteration
		payload.OrderID = "benchmark-order-" + string(rune(i%1000))
		CreateSagaInstance(payload)
	}
}

func BenchmarkGetSagaInstance(b *testing.B) {
	clearSagas()

	// Pre-create a saga
	payload := events.OrderCreatedEventPayload{
		OrderID:   "benchmark-order",
		ItemID:    "benchmark-item",
		Quantity:  1,
		Amount:    100.00,
		UserID:    "benchmark-user",
		CreatedAt: time.Now(),
	}
	CreateSagaInstance(payload)

	for i := 0; i < b.N; i++ {
		GetSagaInstance("benchmark-order")
	}
}

func BenchmarkUpdateSagaState(b *testing.B) {
	clearSagas()

	// Pre-create a saga
	payload := events.OrderCreatedEventPayload{
		OrderID:   "benchmark-order",
		ItemID:    "benchmark-item",
		Quantity:  1,
		Amount:    100.00,
		UserID:    "benchmark-user",
		CreatedAt: time.Now(),
	}
	CreateSagaInstance(payload)

	states := []string{
		SagaStateAwaitingPayment,
		SagaStatePaymentCompleted,
		SagaStateAwaitingStock,
		SagaStateStockReserved,
	}

	for i := 0; i < b.N; i++ {
		state := states[i%len(states)]
		UpdateSagaState("benchmark-order", state)
	}
}
