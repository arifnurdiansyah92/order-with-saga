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
	MySQLDSN                      string
	RedisAddr                     string
	ListenAddress                 string
	OrderCreatedEventsStream      string // Stream OrderService publishes to
	OrderMgmtCommandsStream       string // Stream OrderService consumes commands from
	OrderNotificationEventsStream string // Optional: Stream OrderService publishes final status updates to
}

// Order Data Structure (local to OrderService)
type Order struct {
	ID        string    `json:"id" db:"id"`
	SagaID    string    `json:"sagaId" db:"saga_id"` // To correlate with the Saga instance
	ItemID    string    `json:"itemId" db:"item_id"`
	Quantity  int       `json:"quantity" db:"quantity"`
	Amount    float64   `json:"amount" db:"amount"` // Store the calculated amount
	UserID    string    `json:"userId" db:"user_id"`
	Status    string    `json:"status" db:"status"`           // e.g., PENDING_ORCHESTRATION, PROCESSING, COMPLETED, FAILED
	Reason    string    `json:"reason,omitempty" db:"reason"` // For failure reason
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

type CreateOrderRequest struct {
	ItemID   string  `json:"itemId"`
	Quantity int     `json:"quantity"`
	UserID   string  `json:"userId"` // Assuming userID comes from the request
	Amount   float64 `json:"amount"` // Assuming client sends amount or OrderService calculates it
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
		MySQLDSN:                      getEnv("MYSQL_DSN_ORDER", "root:rootpassword@tcp(localhost:3307)/orders_db_saga?parseTime=true"), // Use a different DB for System 1
		RedisAddr:                     getEnv("REDIS_ADDR", "localhost:6380"),                                                           // Same Redis as Orchestrator
		ListenAddress:                 getEnv("ORDER_SERVICE_LISTEN_ADDRESS", ":8080"),
		OrderCreatedEventsStream:      getEnv("ORDER_CREATED_EVENTS_STREAM", "order_events_saga"),                   // Orchestrator listens to this
		OrderMgmtCommandsStream:       getEnv("ORDER_MGMT_COMMANDS_STREAM", "order_mgmt_commands_saga"),             // OrderService listens to this
		OrderNotificationEventsStream: getEnv("ORDER_NOTIFICATION_EVENTS_STREAM", "order_notification_events_saga"), // Optional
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
	fmt.Println("OrderService (Saga) connected to MySQL!")

	redisClient = redis.NewClient(&redis.Options{
		Addr:     appConfig.RedisAddr,
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       0,
	})
	_, err = redisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("OrderService (Saga) error connecting to Redis: %v", err)
	}
	fmt.Println("OrderService (Saga) connected to Redis!")

	// Create consumer group for command stream (idempotent)
	consumerName := "orderservice-consumer-" + uuid.New().String()
	err = redisClient.XGroupCreateMkStream(ctx, appConfig.OrderMgmtCommandsStream, "orderservice_group", "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		log.Printf("Warning: Error creating group for stream %s: %v. May already exist.", appConfig.OrderMgmtCommandsStream, err)
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.POST("/orders", createOrderAPIHandler)
	e.GET("/orders/:orderId", getOrderAPIHandler) // For client to check status

	// Start listener for commands from orchestrator
	wg.Add(1)
	go listenForOrderManagementCommands(consumerName)

	go func() {
		fmt.Printf("OrderService (Saga) API listening on port %s\n", appConfig.ListenAddress)
		if err := e.Start(appConfig.ListenAddress); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatalf("HTTP server shut down: %v", err)
		}
	}()

	wg.Wait() // Wait for graceful shutdown of listeners if implemented
	log.Println("OrderService (Saga) shut down.")
}

func createOrderAPIHandler(c echo.Context) error {
	reqPayload := new(CreateOrderRequest)
	if err := c.Bind(reqPayload); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload: "+err.Error())
	}

	if reqPayload.ItemID == "" || reqPayload.Quantity <= 0 || reqPayload.UserID == "" || reqPayload.Amount <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "Missing required fields: itemId, quantity, userId, amount")
	}

	orderID := uuid.New().String()
	sagaID := uuid.New().String() // Saga orchestrator might also generate this, or use OrderID as SagaID
	now := time.Now()

	order := Order{
		ID:        orderID,
		SagaID:    sagaID,
		ItemID:    reqPayload.ItemID,
		Quantity:  reqPayload.Quantity,
		Amount:    reqPayload.Amount,
		UserID:    reqPayload.UserID,
		Status:    "PENDING_ORCHESTRATION", // Initial status
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 1. Save initial order to local DB
	_, err := db.Exec("INSERT INTO orders (id, saga_id, item_id, quantity, amount, user_id, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		order.ID, order.SagaID, order.ItemID, order.Quantity, order.Amount, order.UserID, order.Status, order.CreatedAt, order.UpdatedAt)
	if err != nil {
		log.Printf("Error saving order %s to DB: %v", order.ID, err)
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to initiate order (DB error)")
	}
	log.Printf("Order %s initiated with status %s. SagaID: %s", order.ID, order.Status, order.SagaID)

	// 2. Publish OrderCreatedEvent for the orchestrator
	eventPayload := events.OrderCreatedEventPayload{
		SagaID:    order.SagaID,
		OrderID:   order.ID,
		ItemID:    order.ItemID,
		Quantity:  order.Quantity,
		Amount:    order.Amount,
		UserID:    order.UserID,
		CreatedAt: order.CreatedAt,
	}
	if err := publishEvent(appConfig.OrderCreatedEventsStream, "OrderCreatedEvent", eventPayload); err != nil {
		// This is a critical failure. The order is in DB, but Saga won't start.
		// Needs robust error handling/retry/monitoring in a real system.
		log.Printf("CRITICAL: Order %s saved but failed to publish OrderCreatedEvent: %v", order.ID, err)
		// For now, update status to reflect this problem
		updateOrderStatus(order.ID, "FAILED_EVENT_PUBLISH", "", time.Now())
		return echo.NewHTTPError(http.StatusInternalServerError, "Order initiated but failed to start processing. Please contact support.")
	}

	return c.JSON(http.StatusAccepted, map[string]string{
		"message": "Order creation request accepted. Processing initiated.",
		"orderId": order.ID,
		"sagaId":  order.SagaID,
	})
}

func getOrderAPIHandler(c echo.Context) error {
	orderID := c.Param("orderId")
	var order Order
	err := db.QueryRow("SELECT id, saga_id, item_id, quantity, amount, user_id, status, reason, created_at, updated_at FROM orders WHERE id = ?", orderID).Scan(
		&order.ID, &order.SagaID, &order.ItemID, &order.Quantity, &order.Amount, &order.UserID, &order.Status, &order.Reason, &order.CreatedAt, &order.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return echo.NewHTTPError(http.StatusNotFound, "Order not found")
	}
	if err != nil {
		log.Printf("Error retrieving order %s: %v", orderID, err)
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to retrieve order")
	}
	return c.JSON(http.StatusOK, order)
}

func listenForOrderManagementCommands(consumerName string) {
	defer wg.Done()
	log.Printf("OrderService command listener started for stream: %s, consumer: %s", appConfig.OrderMgmtCommandsStream, consumerName)

	for {
		results, err := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    "orderservice_group",
			Consumer: consumerName,
			Streams:  []string{appConfig.OrderMgmtCommandsStream, ">"}, // ">" for new messages only
			Count:    1,                                                // Process one command at a time for simplicity
			Block:    5 * time.Second,
			NoAck:    false,
		}).Result()

		if err != nil {
			if err == redis.Nil || err == context.DeadlineExceeded {
				continue
			}
			log.Printf("Error reading from command stream %s: %v", appConfig.OrderMgmtCommandsStream, err)
			time.Sleep(5 * time.Second)
			continue
		}

		for _, streamData := range results {
			for _, message := range streamData.Messages {
				log.Printf("OrderService received command: ID=%s, Values=%v", message.ID, message.Values)
				cmdWrapper := new(events.StreamMessage)
				// The payload in XMessage.Values is a map[string]interface{}.
				// We need to convert it to JSON string then to StreamMessage, or directly get type/payload.
				typeField, typeOk := message.Values["type"].(string)
				payloadField, payloadOk := message.Values["payload"].(string)

				if !typeOk || !payloadOk {
					log.Printf("Invalid command structure: ID=%s. Missing type or payload.", message.ID)
					redisClient.XAck(ctx, streamData.Stream, "orderservice_group", message.ID)
					continue
				}
				cmdWrapper.Type = typeField
				cmdWrapper.Payload = payloadField

				switch cmdWrapper.Type {
				case "MarkOrderAsCompletedCommand":
					var cmdPayload events.MarkOrderAsCompletedCommandPayload
					if err := json.Unmarshal([]byte(cmdWrapper.Payload), &cmdPayload); err != nil {
						log.Printf("Error unmarshalling MarkOrderAsCompletedCommand: %v", err)
					} else {
						log.Printf("Processing MarkOrderAsCompletedCommand for OrderID: %s", cmdPayload.OrderID)
						updateOrderStatus(cmdPayload.OrderID, "COMPLETED", "", time.Now())
						// Optionally publish OrderMarkedCompletedEvent
						// publishEvent(appConfig.OrderNotificationEventsStream, "OrderMarkedCompletedEvent", events.OrderMarkedCompletedEventPayload{SagaID: cmdPayload.SagaID, OrderID: cmdPayload.OrderID})
					}
				case "MarkOrderAsFailedCommand":
					var cmdPayload events.MarkOrderAsFailedCommandPayload
					if err := json.Unmarshal([]byte(cmdWrapper.Payload), &cmdPayload); err != nil {
						log.Printf("Error unmarshalling MarkOrderAsFailedCommand: %v", err)
					} else {
						log.Printf("Processing MarkOrderAsFailedCommand for OrderID: %s, Reason: %s", cmdPayload.OrderID, cmdPayload.Reason)
						updateOrderStatus(cmdPayload.OrderID, "FAILED", cmdPayload.Reason, time.Now())
						// Optionally publish OrderMarkedFailedEvent
						// publishEvent(appConfig.OrderNotificationEventsStream, "OrderMarkedFailedEvent", events.OrderMarkedFailedEventPayload{SagaID: cmdPayload.SagaID, OrderID: cmdPayload.OrderID, Reason: cmdPayload.Reason})
					}
				default:
					log.Printf("OrderService: Unknown command type '%s' received.", cmdWrapper.Type)
				}
				redisClient.XAck(ctx, streamData.Stream, "orderservice_group", message.ID)
			}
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
		return fmt.Errorf("error unmarshalling message values: %w", err)
	}

	err = redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: streamName,
		ID:     "*", // Auto-generate ID
		Values: mapValues,
	}).Err()

	if err != nil {
		return fmt.Errorf("failed to publish event %s to stream %s: %w", eventType, streamName, err)
	}
	log.Printf("Event %s published to stream %s. Payload: %s", eventType, streamName, string(payloadBytes))
	return nil
}

func updateOrderStatus(orderID string, status string, reason string, updatedAt time.Time) {
	var err error
	if reason == "" {
		_, err = db.Exec("UPDATE orders SET status = ?, updated_at = ?, reason = NULL WHERE id = ?", status, updatedAt, orderID)
	} else {
		_, err = db.Exec("UPDATE orders SET status = ?, reason = ?, updated_at = ? WHERE id = ?", status, reason, updatedAt, orderID)
	}

	if err != nil {
		log.Printf("Error updating status for order %s to %s (Reason: '%s'): %v", orderID, status, reason, err)
	} else {
		log.Printf("Order %s status updated to %s (Reason: '%s')", orderID, status, reason)
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

/*
MySQL 'orders' table DDL for System 1 (orders_db_saga):
CREATE DATABASE IF NOT EXISTS orders_db_saga;
USE orders_db_saga;

CREATE TABLE IF NOT EXISTS orders (
    id VARCHAR(36) PRIMARY KEY,      -- UUID
    saga_id VARCHAR(36) NOT NULL,    -- UUID
    item_id VARCHAR(255) NOT NULL,
    quantity INT NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,     -- PENDING_ORCHESTRATION, PROCESSING, COMPLETED, FAILED, FAILED_EVENT_PUBLISH
    reason TEXT,                     -- Failure reason
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    INDEX idx_saga_id (saga_id)
);
*/
