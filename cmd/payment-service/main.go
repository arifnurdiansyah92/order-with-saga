package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql" // MySQL driver
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/arifnurdiansyah92/order-with-saga/pkg/events"
)

type Config struct {
	MySQLDSN                 string
	RedisAddr                string
	ListenAddress            string
	PaymentCommandsStream    string // Consumes commands from this stream
	PaymentReplyEventsStream string // Publishes reply events to this stream
}

// PaymentTransaction structure for local DB
type PaymentTransaction struct {
	ID            string    `db:"id"`
	SagaID        string    `db:"saga_id"`
	OrderID       string    `db:"order_id"`
	Amount        float64   `db:"amount"`
	Status        string    `db:"status"`       // e.g., PROCESSING, SUCCESS, FAILED, REFUND_PENDING, REFUNDED, REFUND_FAILED
	Type          string    `db:"type"`         // e.g., "PAYMENT", "REFUND"
	ReferenceID   string    `db:"reference_id"` // For external payment gateway ID
	Reason        string    `db:"reason,omitempty"`
	TransactionAt time.Time `db:"transaction_at"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}

var (
	db          *sql.DB
	redisClient *redis.Client
	appConfig   Config
	ctx         = context.Background()
	wg          sync.WaitGroup
)

func main() {
	appConfig = Config{
		MySQLDSN:                 getEnv("MYSQL_DSN_PAYMENT", "root:rootpassword@tcp(localhost:3307)/payments_db_saga?parseTime=true"), // Use a different DB for System 1
		RedisAddr:                getEnv("REDIS_ADDR", "localhost:6380"),
		ListenAddress:            getEnv("PAYMENT_SERVICE_LISTEN_ADDRESS", ":8081"),
		PaymentCommandsStream:    getEnv("PAYMENT_COMMANDS_STREAM", "payment_commands_saga"),
		PaymentReplyEventsStream: getEnv("PAYMENT_REPLY_EVENTS_STREAM", "payment_reply_events_saga"),
	}

	var err error
	db, err = sql.Open("mysql", appConfig.MySQLDSN)
	if err != nil {
		log.Fatalf("Error connecting to MySQL: %v", err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		log.Fatalf("Error pinging MySQL: %v", err)
	}
	fmt.Println("PaymentService (Saga) connected to MySQL!")

	redisClient = redis.NewClient(&redis.Options{
		Addr:     appConfig.RedisAddr,
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       0,
	})
	_, err = redisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("PaymentService (Saga) error connecting to Redis: %v", err)
	}
	fmt.Println("PaymentService (Saga) connected to Redis!")

	consumerName := "paymentservice-consumer-" + uuid.New().String()
	err = redisClient.XGroupCreateMkStream(ctx, appConfig.PaymentCommandsStream, "paymentservice_group", "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		log.Printf("Warning: Error creating group for stream %s: %v. May already exist.", appConfig.PaymentCommandsStream, err)
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "healthy"})
	})

	wg.Add(1)
	go listenForPaymentCommands(consumerName)

	go func() {
		fmt.Printf("PaymentService (Saga) API listening on port %s\n", appConfig.ListenAddress)
		if err := e.Start(appConfig.ListenAddress); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatalf("HTTP server shut down: %v", err)
		}
	}()

	wg.Wait()
	log.Println("PaymentService (Saga) shut down.")
}

func listenForPaymentCommands(consumerName string) {
	defer wg.Done()
	log.Printf("PaymentService command listener started for stream: %s, consumer: %s", appConfig.PaymentCommandsStream, consumerName)

	for {
		results, err := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    "paymentservice_group",
			Consumer: consumerName,
			Streams:  []string{appConfig.PaymentCommandsStream, ">"},
			Count:    1,
			Block:    5 * time.Second,
			NoAck:    false,
		}).Result()

		if err != nil {
			if err == redis.Nil || err == context.DeadlineExceeded {
				continue
			}
			log.Printf("Error reading from command stream %s: %v", appConfig.PaymentCommandsStream, err)
			time.Sleep(5 * time.Second)
			continue
		}

		for _, streamData := range results {
			for _, message := range streamData.Messages {
				log.Printf("PaymentService received command: ID=%s, Values=%v", message.ID, message.Values)

				cmdWrapper := new(events.StreamMessage)
				typeField, typeOk := message.Values["type"].(string)
				payloadField, payloadOk := message.Values["payload"].(string)

				if !typeOk || !payloadOk {
					log.Printf("Invalid command structure: ID=%s. Missing type or payload.", message.ID)
					redisClient.XAck(ctx, streamData.Stream, "paymentservice_group", message.ID)
					continue
				}
				cmdWrapper.Type = typeField
				cmdWrapper.Payload = payloadField

				switch cmdWrapper.Type {
				case "ProcessPaymentCommand":
					var cmdPayload events.ProcessPaymentCommandPayload
					if err := json.Unmarshal([]byte(cmdWrapper.Payload), &cmdPayload); err != nil {
						log.Printf("Error unmarshalling ProcessPaymentCommand: %v", err)
					} else {
						handleProcessPayment(cmdPayload)
					}
				case "RefundPaymentCommand":
					var cmdPayload events.RefundPaymentCommandPayload
					if err := json.Unmarshal([]byte(cmdWrapper.Payload), &cmdPayload); err != nil {
						log.Printf("Error unmarshalling RefundPaymentCommand: %v", err)
					} else {
						handleRefundPayment(cmdPayload)
					}
				default:
					log.Printf("PaymentService: Unknown command type '%s' received.", cmdWrapper.Type)
				}
				redisClient.XAck(ctx, streamData.Stream, "paymentservice_group", message.ID)
			}
		}
	}
}

func handleProcessPayment(cmd events.ProcessPaymentCommandPayload) {
	log.Printf("Processing payment for OrderID: %s, SagaID: %s, Amount: %.2f", cmd.OrderID, cmd.SagaID, cmd.Amount)

	paymentTxID := uuid.New().String()
	referenceID := "gatewayref_" + uuid.New().String() // Simulated gateway reference
	now := time.Now()

	// Simulate payment processing logic
	paymentSucceeded := true // Assume success for now
	paymentStatus := "SUCCESS"
	reason := ""

	// Example: Simulate failure for testing
	// if cmd.Amount > 1000 {
	// 	paymentSucceeded = false
	// 	paymentStatus = "FAILED_DECLINED"
	//  reason = "Payment declined by gateway due to amount limit."
	// }

	tx := PaymentTransaction{
		ID:            paymentTxID,
		SagaID:        cmd.SagaID,
		OrderID:       cmd.OrderID,
		Amount:        cmd.Amount,
		Status:        paymentStatus,
		Type:          "PAYMENT",
		ReferenceID:   referenceID,
		Reason:        reason,
		TransactionAt: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// Save to DB
	_, err := db.Exec("INSERT INTO payment_transactions (id, saga_id, order_id, amount, status, type, reference_id, reason, transaction_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		tx.ID, tx.SagaID, tx.OrderID, tx.Amount, tx.Status, tx.Type, tx.ReferenceID, tx.Reason, tx.TransactionAt, tx.CreatedAt, tx.UpdatedAt)

	if err != nil {
		log.Printf("CRITICAL: Error saving payment transaction for OrderID %s: %v. Payment might have occurred externally.", cmd.OrderID, err)
		// Publish a failure event even if DB save fails, as the Saga needs to know.
		// The orchestrator should ideally handle this (e.g., retry command or initiate compensation)
		failPayload := events.PaymentProcessingFailedEventPayload{
			SagaID:  cmd.SagaID,
			OrderID: cmd.OrderID,
			Reason:  "Internal error saving payment record after processing.",
		}
		if err := publishEvent(appConfig.PaymentReplyEventsStream, "PaymentProcessingFailedEvent", failPayload); err != nil {
			log.Printf("Failed to publish payment failure event: %v", err)
		}
		return
	}

	if paymentSucceeded {
		log.Printf("Payment successful for OrderID: %s. PaymentTxID: %s", cmd.OrderID, paymentTxID)
		successPayload := events.PaymentProcessedEventPayload{
			SagaID:           cmd.SagaID,
			OrderID:          cmd.OrderID,
			PaymentID:        paymentTxID,
			AmountPaid:       cmd.Amount,
			PaymentTimestamp: now,
		}
		if err := publishEvent(appConfig.PaymentReplyEventsStream, "PaymentProcessedEvent", successPayload); err != nil {
			log.Printf("Failed to publish payment success event: %v", err)
		}
	} else {
		log.Printf("Payment failed for OrderID: %s. Reason: %s", cmd.OrderID, reason)
		failPayload := events.PaymentProcessingFailedEventPayload{
			SagaID:    cmd.SagaID,
			OrderID:   cmd.OrderID,
			PaymentID: paymentTxID, // Include paymentTxID even if failed, if an attempt was recorded
			Reason:    reason,
		}
		if err := publishEvent(appConfig.PaymentReplyEventsStream, "PaymentProcessingFailedEvent", failPayload); err != nil {
			log.Printf("Failed to publish payment failure event: %v", err)
		}
	}
}

func handleRefundPayment(cmd events.RefundPaymentCommandPayload) {
	log.Printf("Processing refund for OrderID: %s, SagaID: %s, OriginalPaymentID: %s", cmd.OrderID, cmd.SagaID, cmd.OriginalPaymentID)

	refundTxID := uuid.New().String()
	referenceID := "refundref_" + uuid.New().String() // Simulated gateway reference
	now := time.Now()

	// Simulate refund processing logic
	refundSucceeded := true // Assume success for now
	refundStatus := "REFUNDED"
	reason := ""

	// Example: Simulate refund failure
	// if cmd.OriginalPaymentID == "some_problematic_id" {
	// 	refundSucceeded = false
	// 	refundStatus = "REFUND_FAILED_GATEWAY"
	//  reason = "Refund declined by gateway."
	// }

	// Option 1: Create a new refund transaction record
	tx := PaymentTransaction{
		ID:            refundTxID,
		SagaID:        cmd.SagaID,
		OrderID:       cmd.OrderID,
		Amount:        cmd.Amount, // Store amount being refunded
		Status:        refundStatus,
		Type:          "REFUND",
		ReferenceID:   referenceID, // Refers to this refund operation
		Reason:        reason,
		TransactionAt: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	_, err := db.Exec("INSERT INTO payment_transactions (id, saga_id, order_id, amount, status, type, reference_id, reason, transaction_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		tx.ID, tx.SagaID, tx.OrderID, tx.Amount, tx.Status, tx.Type, tx.ReferenceID, tx.Reason, tx.TransactionAt, tx.CreatedAt, tx.UpdatedAt)

	// Option 2: Update the original payment transaction (might be more complex to track history)
	// _, err := db.Exec("UPDATE payment_transactions SET status = ?, updated_at = ?, reason = ? WHERE id = ? AND order_id = ?",
	// "REFUNDED", now, reason, cmd.OriginalPaymentID, cmd.OrderID)

	if err != nil {
		log.Printf("CRITICAL: Error saving refund transaction for OrderID %s: %v. Refund might have occurred externally.", cmd.OrderID, err)
		failPayload := events.PaymentRefundFailedEventPayload{
			SagaID:            cmd.SagaID,
			OrderID:           cmd.OrderID,
			OriginalPaymentID: cmd.OriginalPaymentID,
			Reason:            "Internal error saving refund record after processing.",
		}
		if err := publishEvent(appConfig.PaymentReplyEventsStream, "PaymentRefundFailedEvent", failPayload); err != nil {
			log.Printf("Failed to publish refund failure event: %v", err)
		}
		return
	}

	if refundSucceeded {
		log.Printf("Refund successful for OrderID: %s. RefundTxID: %s", cmd.OrderID, refundTxID)
		successPayload := events.PaymentRefundedEventPayload{
			SagaID:            cmd.SagaID,
			OrderID:           cmd.OrderID,
			OriginalPaymentID: cmd.OriginalPaymentID,
			RefundPaymentID:   refundTxID,
			AmountRefunded:    cmd.Amount, // Amount that was refunded
			RefundTimestamp:   now,
		}
		if err := publishEvent(appConfig.PaymentReplyEventsStream, "PaymentRefundedEvent", successPayload); err != nil {
			log.Printf("Failed to publish refund success event: %v", err)
		}
	} else {
		log.Printf("Refund failed for OrderID: %s. Reason: %s", cmd.OrderID, reason)
		failPayload := events.PaymentRefundFailedEventPayload{
			SagaID:            cmd.SagaID,
			OrderID:           cmd.OrderID,
			OriginalPaymentID: cmd.OriginalPaymentID,
			Reason:            reason,
		}
		if err := publishEvent(appConfig.PaymentReplyEventsStream, "PaymentRefundFailedEvent", failPayload); err != nil {
			log.Printf("Failed to publish refund failure event: %v", err)
		}
	}
}

func publishEvent(streamName string, eventType string, payload interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshalling event payload for type %s: %w", eventType, err)
	}

	streamMsg := events.StreamMessage{
		Type:    eventType,
		Payload: string(payloadBytes),
	}

	msgValues, err := json.Marshal(streamMsg)
	if err != nil {
		return fmt.Errorf("error marshalling StreamMessage for type %s: %w", eventType, err)
	}
	var mapValues map[string]interface{}
	if err := json.Unmarshal(msgValues, &mapValues); err != nil {
		log.Printf("Failed to unmarshal message values: %v", err)
		return fmt.Errorf("failed to unmarshal message values: %w", err)
	}

	err = redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: streamName,
		ID:     "*",
		Values: mapValues,
	}).Err()

	if err != nil {
		return fmt.Errorf("failed to publish event %s to stream %s: %w", eventType, streamName, err)
	}
	log.Printf("Event %s published to stream %s for SagaID %s (details in payload).", eventType, streamName, getSagaIDFromPayload(payload))
	return nil
}

// Helper to extract SagaID for logging, assuming payload has a SagaID field
func getSagaIDFromPayload(payload interface{}) string {
	type SagaIdentifier struct {
		SagaID string `json:"sagaId"`
	}
	var si SagaIdentifier
	payloadBytes, _ := json.Marshal(payload) // Marshal then Unmarshal is inefficient, but simple for this helper
	if err := json.Unmarshal(payloadBytes, &si); err != nil {
		log.Printf("Failed to unmarshal saga identifier: %v", err)
	}
	return si.SagaID
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

/*
MySQL 'payment_transactions' table DDL for System 1 (payments_db_saga):
CREATE DATABASE IF NOT EXISTS payments_db_saga;
USE payments_db_saga;

CREATE TABLE IF NOT EXISTS payment_transactions (
    id VARCHAR(36) PRIMARY KEY,        -- UUID for this transaction
    saga_id VARCHAR(36) NOT NULL,      -- Saga ID from Orchestrator
    order_id VARCHAR(36) NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    status VARCHAR(50) NOT NULL,       -- SUCCESS, FAILED_DECLINED, REFUNDED, REFUND_FAILED
    type VARCHAR(20) NOT NULL,         -- PAYMENT, REFUND
    reference_id VARCHAR(255),       -- External payment gateway transaction ID
    reason TEXT,                       -- Failure or refund reason
    transaction_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_saga_id (saga_id),
    INDEX idx_order_id (order_id),
    INDEX idx_reference_id (reference_id)
);
*/
