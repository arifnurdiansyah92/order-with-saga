package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/arifnurdiansyah92/order-with-saga/internal/orchestrator"
	"github.com/arifnurdiansyah92/order-with-saga/pkg/events"
)

type Config struct {
	RedisAddr     string
	ListenAddress string
	// Stream names
	OrderEventsStream          string // Orchestrator consumes OrderCreatedEvent from here
	PaymentReplyEventsStream   string // Orchestrator consumes payment replies
	InventoryReplyEventsStream string // Orchestrator consumes inventory replies
	ESReplyEventsStream        string // Orchestrator consumes ES indexing replies (optional step)

	// Command stream names (Orchestrator publishes to these)
	PaymentCommandsStream   string
	InventoryCommandsStream string
	OrderMgmtCommandsStream string // For OrderService to update final status
	ESCommandsStream        string // Optional step
}

var (
	redisClient *redis.Client
	appConfig   Config
	ctx         = context.Background()
	wg          sync.WaitGroup // To wait for goroutines on shutdown
)

func main() {
	appConfig = Config{
		RedisAddr:                  getEnv("REDIS_ADDR", "localhost:6380"), // Use a different port from your System2 Redis if running simultaneously
		ListenAddress:              getEnv("ORCHESTRATOR_LISTEN_ADDRESS", ":8090"),
		OrderEventsStream:          getEnv("ORDER_EVENTS_STREAM", "order_events_saga"),
		PaymentReplyEventsStream:   getEnv("PAYMENT_REPLY_EVENTS_STREAM", "payment_reply_events_saga"),
		InventoryReplyEventsStream: getEnv("INVENTORY_REPLY_EVENTS_STREAM", "inventory_reply_events_saga"),
		ESReplyEventsStream:        getEnv("ES_REPLY_EVENTS_STREAM", "es_reply_events_saga"),
		PaymentCommandsStream:      getEnv("PAYMENT_COMMANDS_STREAM", "payment_commands_saga"),
		InventoryCommandsStream:    getEnv("INVENTORY_COMMANDS_STREAM", "inventory_commands_saga"),
		OrderMgmtCommandsStream:    getEnv("ORDER_MGMT_COMMANDS_STREAM", "order_mgmt_commands_saga"),
		ESCommandsStream:           getEnv("ES_COMMANDS_STREAM", "es_commands_saga"),
	}

	// Initialize Redis Client
	redisClient = redis.NewClient(&redis.Options{
		Addr:     appConfig.RedisAddr,
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       0,
	})
	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Error connecting to Redis: %v", err)
	}
	fmt.Println("Saga Orchestrator connected to Redis!")

	// Create consumer groups for all reply streams (idempotent)
	// Important: Each service needs a unique consumer name if multiple instances run.
	// For the orchestrator, we can use a fixed consumer name since usually only one orchestrator instance handles a saga instance.
	consumerName := "orchestrator-consumer-" + uuid.New().String() // Or a fixed name if single orchestrator instance
	streamsToListen := []string{
		appConfig.OrderEventsStream,
		appConfig.PaymentReplyEventsStream,
		appConfig.InventoryReplyEventsStream,
		appConfig.ESReplyEventsStream, // Add if doing ES as part of saga
	}

	for _, stream := range streamsToListen {
		err := redisClient.XGroupCreateMkStream(ctx, stream, "orchestrator_group", "0").Err()
		if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
			log.Printf("Warning: Error creating group for stream %s: %v. May already exist.", stream, err)
		}
	}

	// Echo instance (for health check or admin API)
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "healthy"})
	})

	// Start event listener goroutine
	wg.Add(1)
	go listenForEvents(consumerName, streamsToListen)

	// Start Echo server in a goroutine so it doesn't block shutdown
	go func() {
		fmt.Printf("Saga Orchestrator HTTP server listening on port %s\n", appConfig.ListenAddress)
		if err := e.Start(appConfig.ListenAddress); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatalf("HTTP server shut down: %v", err)
		}
	}()

	// Wait for listener goroutine to complete (e.g., on SIGINT/SIGTERM - proper shutdown handling needed for production)
	wg.Wait()
	log.Println("Saga Orchestrator shut down.")
}

func listenForEvents(consumerName string, streams []string) {
	defer wg.Done()
	log.Printf("Orchestrator event listener started for streams: %v, consumer: %s", streams, consumerName)

	// Prepare stream names for XReadGroup (e.g., ["stream1", "stream2", ">", ">"])
	xReadStreams := make([]string, len(streams)*2)
	for i, s := range streams {
		xReadStreams[i] = s
		xReadStreams[i+len(streams)] = ">" // Read only new messages
	}

	for {
		// In a real app, handle signals for graceful shutdown
		results, err := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    "orchestrator_group",
			Consumer: consumerName,
			Streams:  xReadStreams,
			Count:    10, // Process up to 10 messages per read
			Block:    5 * time.Second,
			NoAck:    false, // We will explicitly ACK
		}).Result()

		if err != nil {
			if err == redis.Nil || err == context.DeadlineExceeded { // redis.Nil for timeout
				continue
			}
			log.Printf("Error reading from streams: %v", err)
			time.Sleep(5 * time.Second) // Backoff on persistent errors
			continue
		}

		for _, streamData := range results {
			for _, message := range streamData.Messages {
				processMessage(streamData.Stream, message)
				// Acknowledge message after processing
				err := redisClient.XAck(ctx, streamData.Stream, "orchestrator_group", message.ID).Err()
				if err != nil {
					log.Printf("Error acknowledging message ID %s from stream %s: %v", message.ID, streamData.Stream, err)
				}
			}
		}
	}
}

func processMessage(streamName string, msg redis.XMessage) {
	log.Printf("Processing message ID %s from stream %s: Values: %v", msg.ID, streamName, msg.Values)

	eventType, okType := msg.Values["type"].(string)
	payloadStr, okPayload := msg.Values["payload"].(string)

	if !okType || !okPayload {
		log.Printf("Message ID %s from stream %s has missing 'type' or 'payload' field. Skipping.", msg.ID, streamName)
		return
	}

	// This is where the core Saga State Machine logic goes.
	// It will be a large switch statement or a set of handlers based on eventType and current Saga state.
	switch eventType {
	case "OrderCreatedEvent":
		var payload events.OrderCreatedEventPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			log.Printf("Error unmarshalling OrderCreatedEvent payload: %v", err)
			return
		}
		handleOrderCreated(payload)

	case "PaymentProcessedEvent":
		var payload events.PaymentProcessedEventPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			log.Printf("Error unmarshalling PaymentProcessedEvent payload: %v", err)
			return
		}
		handlePaymentProcessed(payload)

	case "PaymentProcessingFailedEvent":
		var payload events.PaymentProcessingFailedEventPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			log.Printf("Error unmarshalling PaymentProcessingFailedEvent payload: %v", err)
			return
		}
		handlePaymentProcessingFailed(payload)

	case "StockReservedEvent":
		var payload events.StockReservedEventPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			log.Printf("Error unmarshalling StockReservedEvent payload: %v", err)
			return
		}
		handleStockReserved(payload)

	case "StockReservationFailedEvent":
		var payload events.StockReservationFailedEventPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			log.Printf("Error unmarshalling StockReservationFailedEvent payload: %v", err)
			return
		}
		handleStockReservationFailed(payload)

	case "PaymentRefundedEvent":
		var payload events.PaymentRefundedEventPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			log.Printf("Error unmarshalling PaymentRefundedEvent payload: %v", err)
			return
		}
		handlePaymentRefunded(payload)

	case "OrderIndexedEvent":
		var payload events.OrderIndexedEventPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			log.Printf("Error unmarshalling OrderIndexedEvent payload: %v", err)
			return
		}
		handleOrderIndexed(payload)

	case "OrderIndexingFailedEvent":
		var payload events.OrderIndexingFailedEventPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			log.Printf("Error unmarshalling OrderIndexingFailedEvent payload: %v", err)
			return
		}
		handleOrderIndexingFailed(payload)

	// ... Add cases for other events:
	// StockReservedEvent, StockReservationFailedEvent,
	// PaymentRefundedEvent, StockReleasedEvent, etc.
	// OrderReadyForIndexingEvent / OrderIndexedEvent (if ES is part of saga)

	default:
		log.Printf("Orchestrator: Unknown event type '%s' received from stream %s", eventType, streamName)
	}
}

// --- Saga Logic Handlers (to be expanded in internal/orchestrator/handler.go) ---
func handleOrderCreated(payload events.OrderCreatedEventPayload) {
	log.Printf("Orchestrator handling OrderCreatedEvent for OrderID: %s", payload.OrderID)
	saga := orchestrator.CreateSagaInstance(payload) // Creates and stores in memory

	// Update Saga State and Publish next command
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateAwaitingPayment)
	cmdPayload := events.ProcessPaymentCommandPayload{
		SagaID:  saga.SagaID,
		OrderID: saga.OrderID,
		Amount:  saga.Amount,
		UserID:  saga.UserID,
	}
	publishCommand(appConfig.PaymentCommandsStream, "ProcessPaymentCommand", cmdPayload)
}

func handlePaymentProcessed(payload events.PaymentProcessedEventPayload) {
	log.Printf("Orchestrator handling PaymentProcessedEvent for OrderID: %s", payload.OrderID)
	saga, exists := orchestrator.GetSagaInstance(payload.OrderID)
	if !exists || saga.State != orchestrator.SagaStateAwaitingPayment {
		log.Printf("Saga not found or in unexpected state for PaymentProcessedEvent. OrderID: %s, State: %s", payload.OrderID, saga.State)
		return
	}
	orchestrator.UpdateSagaPaymentID(saga.OrderID, payload.PaymentID)                  // Store payment ID for potential compensation
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStatePaymentCompleted) // Intermediate state
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateAwaitingStock)

	cmdPayload := events.ReserveStockCommandPayload{
		SagaID:   saga.SagaID,
		OrderID:  saga.OrderID,
		ItemID:   saga.ItemID,
		Quantity: saga.Quantity,
	}
	publishCommand(appConfig.InventoryCommandsStream, "ReserveStockCommand", cmdPayload)
}

func handlePaymentProcessingFailed(payload events.PaymentProcessingFailedEventPayload) {
	log.Printf("Orchestrator handling PaymentProcessingFailedEvent for OrderID: %s, Reason: %s", payload.OrderID, payload.Reason)
	saga, exists := orchestrator.GetSagaInstance(payload.OrderID)
	if !exists || saga.State != orchestrator.SagaStateAwaitingPayment {
		log.Printf("Saga not found or in unexpected state for PaymentProcessingFailedEvent. OrderID: %s", payload.OrderID)
		return
	}
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStatePaymentFailed)
	// Saga has failed. Mark Order as failed via OrderService.
	// No compensations needed yet as only OrderService's local transaction happened.
	cmdPayload := events.MarkOrderAsFailedCommandPayload{
		SagaID:  saga.SagaID,
		OrderID: saga.OrderID,
		Reason:  "Payment processing failed: " + payload.Reason,
	}
	publishCommand(appConfig.OrderMgmtCommandsStream, "MarkOrderAsFailedCommand", cmdPayload)
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateFailed) // Final failed state
}

func handleStockReserved(payload events.StockReservedEventPayload) {
	log.Printf("Orchestrator handling StockReservedEvent for OrderID: %s", payload.OrderID)
	saga, exists := orchestrator.GetSagaInstance(payload.OrderID)
	if !exists || saga.State != orchestrator.SagaStateAwaitingStock {
		log.Printf("Saga not found or in unexpected state for StockReservedEvent. OrderID: %s, State: %s", payload.OrderID, saga.State)
		return
	}
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateStockReserved)

	// Saga is successful up to this point. Trigger Elasticsearch indexing.
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateAwaitingIndexing)
	esIndexCmd := events.IndexOrderCommandPayload{
		SagaID:  saga.SagaID,
		OrderID: saga.OrderID,
		Order: events.OrderForIndexing{
			OrderID:  saga.OrderID,
			UserID:   saga.UserID,
			ItemID:   saga.ItemID,
			Quantity: saga.Quantity,
			Amount:   saga.Amount,
			Status:   "COMPLETED", // Assuming status is completed at this stage
		},
	}
	publishCommand(appConfig.ESCommandsStream, "IndexOrderCommand", esIndexCmd)
}

func handleStockReservationFailed(payload events.StockReservationFailedEventPayload) {
	log.Printf("Orchestrator handling StockReservationFailedEvent for OrderID: %s, Reason: %s", payload.OrderID, payload.Reason)
	saga, exists := orchestrator.GetSagaInstance(payload.OrderID)
	if !exists || saga.State != orchestrator.SagaStateAwaitingStock {
		log.Printf("Saga not found or in unexpected state for StockReservationFailedEvent. OrderID: %s", payload.OrderID)
		return
	}
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateStockReservationFailed)

	// Initiate compensation for Payment
	log.Printf("Initiating compensation for payment for OrderID: %s due to stock reservation failure.", saga.OrderID)
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateCompensatingPayment)
	refundCmd := events.RefundPaymentCommandPayload{
		SagaID:            saga.SagaID,
		OrderID:           saga.OrderID,
		OriginalPaymentID: saga.PaymentID, // Assumes PaymentID was stored in saga instance after payment success
		Amount:            saga.Amount,
	}
	publishCommand(appConfig.PaymentCommandsStream, "RefundPaymentCommand", refundCmd)
	// Next states will be handled when PaymentRefundedEvent or PaymentRefundFailedEvent comes.
}

func handlePaymentRefunded(payload events.PaymentRefundedEventPayload) {
	log.Printf("Orchestrator handling PaymentRefundedEvent for OrderID: %s", payload.OrderID)
	saga, exists := orchestrator.GetSagaInstance(payload.OrderID)
	if !exists || saga.State != orchestrator.SagaStateCompensatingPayment {
		log.Printf("Saga not found or in unexpected state for PaymentRefundedEvent. OrderID: %s, State: %s", payload.OrderID, saga.State)
		// This could be a retryable error or a critical failure.
		// For now, we log and stop. A more robust system might have retry logic or alerts.
		return
	}
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStatePaymentRefunded)

	// Now that payment is confirmed refunded, mark the order as failed.
	cmdPayload := events.MarkOrderAsFailedCommandPayload{
		SagaID:  saga.SagaID,
		OrderID: saga.OrderID,
		Reason:  "Order failed and payment was successfully refunded.", // Or a more specific reason from a previous step
	}
	publishCommand(appConfig.OrderMgmtCommandsStream, "MarkOrderAsFailedCommand", cmdPayload)
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateFailed) // Final failed state
	log.Printf("SAGA FAILED (and compensated) for OrderID: %s", saga.OrderID)
}

func handleOrderIndexed(payload events.OrderIndexedEventPayload) {
	log.Printf("Orchestrator handling OrderIndexedEvent for OrderID: %s", payload.OrderID)
	saga, exists := orchestrator.GetSagaInstance(payload.OrderID)
	if !exists || saga.State != orchestrator.SagaStateAwaitingIndexing {
		log.Printf("Saga not found or in unexpected state for OrderIndexedEvent. OrderID: %s, State: %s", payload.OrderID, saga.State)
		return
	}
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateCompleted) // Final success state
	log.Printf("SAGA COMPLETED for OrderID: %s", saga.OrderID)

	// Mark order as completed in the OrderService
	cmdPayload := events.MarkOrderAsCompletedCommandPayload{
		SagaID:  saga.SagaID,
		OrderID: saga.OrderID,
	}
	publishCommand(appConfig.OrderMgmtCommandsStream, "MarkOrderAsCompletedCommand", cmdPayload)
}

func handleOrderIndexingFailed(payload events.OrderIndexingFailedEventPayload) {
	log.Printf("Orchestrator handling OrderIndexingFailedEvent for OrderID: %s, Reason: %s", payload.OrderID, payload.Reason)
	// This is a critical failure. The order is processed and paid for, but cannot be indexed.
	// This requires manual intervention or a more sophisticated recovery process.
	// For now, we will log the error and mark the saga as failed.
	saga, exists := orchestrator.GetSagaInstance(payload.OrderID)
	if !exists {
		log.Printf("Saga not found for OrderIndexingFailedEvent. OrderID: %s", payload.OrderID)
		return
	}
	orchestrator.UpdateSagaState(saga.OrderID, orchestrator.SagaStateFailed)
	log.Printf("CRITICAL: Saga for OrderID %s failed during indexing. Manual intervention required.", saga.OrderID)
}

// Add handlers for compensation replies:
// handlePaymentRefunded, handlePaymentRefundFailed,
// handleStockReleased, handleStockReleaseFailed
// handleOrderIndexed, handleOrderIndexingFailed (if ES is part of saga)

func publishCommand(streamName string, commandType string, payload interface{}) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling command payload for type %s: %v", commandType, err)
		return
	}

	streamMsg := events.StreamMessage{
		Type:    commandType,
		Payload: string(payloadBytes), // Store payload as string to simplify XADD values
	}
	// XADD requires map[string]interface{}
	msgValues, err := json.Marshal(streamMsg)
	if err != nil {
		log.Printf("Error marshalling StreamMessage for type %s: %v", commandType, err)
		return
	}
	var mapValues map[string]interface{}
	if err := json.Unmarshal(msgValues, &mapValues); err != nil {
		log.Printf("Error unmarshalling message values: %v", err)
		return
	}

	err = redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: streamName,
		ID:     "*",
		Values: mapValues, // map[string]interface{}{"type": commandType, "payload": string(payloadBytes)},
	}).Err()

	if err != nil {
		log.Printf("CRITICAL: Failed to publish command %s to stream %s: %v", commandType, streamName, err)
		// Implement retry or dead-letter queue for critical commands
	} else {
		log.Printf("Command %s published to stream %s. Payload: %s", commandType, streamName, string(payloadBytes))
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
