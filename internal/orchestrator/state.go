package orchestrator

import (
	"log"
	"sync"
	"time"

	"github.com/arifnurdiansyah92/order-with-saga/pkg/events"
	"github.com/google/uuid"
)

const (
	SagaStateStarted                   = "STARTED"
	SagaStateAwaitingPayment           = "AWAITING_PAYMENT"
	SagaStatePaymentCompleted          = "PAYMENT_COMPLETED"
	SagaStatePaymentFailed             = "PAYMENT_FAILED"
	SagaStateAwaitingStock             = "AWAITING_STOCK"
	SagaStateStockReserved             = "STOCK_RESERVED"
	SagaStateStockReservationFailed    = "STOCK_RESERVATION_FAILED"
	SagaStateAwaitingIndexing          = "AWAITING_INDEXING"  // Optional step
	SagaStateIndexingCompleted         = "INDEXING_COMPLETED" // Optional step
	SagaStateIndexingFailed            = "INDEXING_FAILED"    // Optional step
	SagaStateCompleted                 = "COMPLETED"
	SagaStateFailed                    = "FAILED"
	SagaStateCompensatingPayment       = "COMPENSATING_PAYMENT"
	SagaStatePaymentRefunded           = "PAYMENT_REFUNDED"
	SagaStateCompensatingStock         = "COMPENSATING_STOCK"
	SagaStateCompensatingIndexing      = "COMPENSATING_INDEXING" // Optional
	SagaStateCompensationFailedPayment = "COMPENSATION_FAILED_PAYMENT"
	SagaStateCompensationFailedStock   = "COMPENSATION_FAILED_STOCK"
	SagaStateCompensated               = "COMPENSATED"
)

type SagaInstance struct {
	SagaID    string    `json:"sagaId"`
	OrderID   string    `json:"orderId"`
	ItemID    string    `json:"itemId"`
	Quantity  int       `json:"quantity"`
	Amount    float64   `json:"amount"`
	UserID    string    `json:"userId"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	// Store any data needed for compensation steps
	PaymentID string `json:"paymentId,omitempty"`
}

// In-memory store for active Sagas (replace with persistent store for production)
var (
	activeSagas = make(map[string]*SagaInstance)
	sagasLock   = &sync.RWMutex{}
)

func CreateSagaInstance(payload events.OrderCreatedEventPayload) *SagaInstance {
	sagasLock.Lock()
	defer sagasLock.Unlock()

	sagaID := uuid.New().String()
	instance := &SagaInstance{
		SagaID:    sagaID,
		OrderID:   payload.OrderID,
		ItemID:    payload.ItemID,
		Quantity:  payload.Quantity,
		Amount:    payload.Amount,
		UserID:    payload.UserID,
		State:     SagaStateStarted,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	activeSagas[instance.OrderID] = instance // Using OrderID as key for simplicity here
	log.Printf("Saga instance created: ID=%s for OrderID=%s", instance.SagaID, instance.OrderID)
	return instance
}

func GetSagaInstance(orderID string) (*SagaInstance, bool) {
	sagasLock.RLock()
	defer sagasLock.RUnlock()
	instance, exists := activeSagas[orderID]
	return instance, exists
}

func UpdateSagaState(orderID string, newState string) (*SagaInstance, bool) {
	sagasLock.Lock()
	defer sagasLock.Unlock()
	instance, exists := activeSagas[orderID]
	if exists {
		instance.State = newState
		instance.UpdatedAt = time.Now()
		log.Printf("Saga for OrderID=%s updated to state: %s", orderID, newState)
		return instance, true
	}
	return nil, false
}

// Add more functions as needed, e.g., for updating specific fields like PaymentID
func UpdateSagaPaymentID(orderID string, paymentID string) {
	sagasLock.Lock()
	defer sagasLock.Unlock()
	if instance, exists := activeSagas[orderID]; exists {
		instance.PaymentID = paymentID
		instance.UpdatedAt = time.Now()
	}
}
