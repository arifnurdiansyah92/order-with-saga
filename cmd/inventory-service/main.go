package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	// "go.mongodb.org/mongo-driver/bson" // If querying MongoDB for product details

	"github.com/arifnurdiansyah92/order-with-saga/pkg/events"
)

type Config struct {
	MongoDBURI                 string
	MongoDBName                string
	MongoProductCollection     string
	RedisAddr                  string
	RedisPassword              string
	ListenAddress              string
	InventoryCommandsStream    string // Consumes commands from this stream
	InventoryReplyEventsStream string // Publishes reply events to this stream
}

// Product structure (if needed for MongoDB interactions, might already be in pkg/events)
// type Product struct {
// 	ID string `bson:"_id"` // ItemID
// 	Name string `bson:"name"`
// }

var (
	mongoClient *mongo.Client
	redisClient *redis.Client
	appConfig   Config
	ctx         = context.Background()
	wg          sync.WaitGroup
)

func main() {
	appConfig = Config{
		MongoDBURI:                 getEnv("MONGO_URI_INVENTORY", "mongodb://localhost:27018"), // Use different ports if running System1 & System2 DBs together
		MongoDBName:                getEnv("MONGO_DB_NAME_INVENTORY_SAGA", "inventory_db_saga"),
		MongoProductCollection:     getEnv("MONGO_PRODUCT_COLLECTION_SAGA", "products_saga"),
		RedisAddr:                  getEnv("REDIS_ADDR", "localhost:6380"),
		RedisPassword:              getEnv("REDIS_PASSWORD", ""),
		ListenAddress:              getEnv("INVENTORY_SERVICE_LISTEN_ADDRESS", ":8082"),
		InventoryCommandsStream:    getEnv("INVENTORY_COMMANDS_STREAM", "inventory_commands_saga"),
		InventoryReplyEventsStream: getEnv("INVENTORY_REPLY_EVENTS_STREAM", "inventory_reply_events_saga"),
	}

	var err error
	// Initialize MongoDB Client
	mongoClient, err = mongo.Connect(ctx, options.Client().ApplyURI(appConfig.MongoDBURI))
	if err != nil {
		log.Fatalf("Error connecting to MongoDB: %v", err)
	}
	if err = mongoClient.Ping(ctx, readpref.Primary()); err != nil {
		log.Fatalf("Error pinging MongoDB: %v", err)
	}
	fmt.Println("InventoryService (Saga) connected to MongoDB!")
	// productCollection = mongoClient.Database(appConfig.MongoDBName).Collection(appConfig.MongoProductCollection)

	// Initialize Redis Client
	redisClient = redis.NewClient(&redis.Options{
		Addr:     appConfig.RedisAddr,
		Password: appConfig.RedisPassword,
		DB:       0,
	})
	_, err = redisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("InventoryService (Saga) error connecting to Redis: %v", err)
	}
	fmt.Println("InventoryService (Saga) connected to Redis!")

	consumerName := "inventoryservice-consumer-" + uuid.New().String()
	err = redisClient.XGroupCreateMkStream(ctx, appConfig.InventoryCommandsStream, "inventoryservice_group", "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		log.Printf("Warning: Error creating group for stream %s: %v. May already exist.", appConfig.InventoryCommandsStream, err)
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "healthy"})
	})
	// Add an endpoint to initialize stock for testing
	e.POST("/stock/init", initializeStockHandler)

	wg.Add(1)
	go listenForInventoryCommands(consumerName)

	go func() {
		fmt.Printf("InventoryService (Saga) API listening on port %s\n", appConfig.ListenAddress)
		if err := e.Start(appConfig.ListenAddress); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatalf("HTTP server shut down: %v", err)
		}
	}()

	wg.Wait()
	log.Println("InventoryService (Saga) shut down.")
}

func listenForInventoryCommands(consumerName string) {
	defer wg.Done()
	log.Printf("InventoryService command listener started for stream: %s, consumer: %s", appConfig.InventoryCommandsStream, consumerName)

	for {
		results, err := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    "inventoryservice_group",
			Consumer: consumerName,
			Streams:  []string{appConfig.InventoryCommandsStream, ">"},
			Count:    1,
			Block:    5 * time.Second,
			NoAck:    false,
		}).Result()

		if err != nil {
			if err == redis.Nil || err == context.DeadlineExceeded {
				continue
			}
			log.Printf("Error reading from command stream %s: %v", appConfig.InventoryCommandsStream, err)
			time.Sleep(5 * time.Second)
			continue
		}

		for _, streamData := range results {
			for _, message := range streamData.Messages {
				log.Printf("InventoryService received command: ID=%s, Values=%v", message.ID, message.Values)

				cmdWrapper := new(events.StreamMessage)
				typeField, typeOk := message.Values["type"].(string)
				payloadField, payloadOk := message.Values["payload"].(string)

				if !typeOk || !payloadOk {
					log.Printf("Invalid command structure: ID=%s. Missing type or payload.", message.ID)
					redisClient.XAck(ctx, streamData.Stream, "inventoryservice_group", message.ID)
					continue
				}
				cmdWrapper.Type = typeField
				cmdWrapper.Payload = payloadField

				switch cmdWrapper.Type {
				case "ReserveStockCommand":
					var cmdPayload events.ReserveStockCommandPayload
					if err := json.Unmarshal([]byte(cmdWrapper.Payload), &cmdPayload); err != nil {
						log.Printf("Error unmarshalling ReserveStockCommand: %v", err)
					} else {
						handleReserveStock(cmdPayload)
					}
				case "ReleaseStockCommand":
					var cmdPayload events.ReleaseStockCommandPayload
					if err := json.Unmarshal([]byte(cmdWrapper.Payload), &cmdPayload); err != nil {
						log.Printf("Error unmarshalling ReleaseStockCommand: %v", err)
					} else {
						handleReleaseStock(cmdPayload)
					}
				default:
					log.Printf("InventoryService: Unknown command type '%s' received.", cmdWrapper.Type)
				}
				redisClient.XAck(ctx, streamData.Stream, "inventoryservice_group", message.ID)
			}
		}
	}
}

func handleReserveStock(cmd events.ReserveStockCommandPayload) {
	log.Printf("Processing ReserveStockCommand for OrderID: %s, SagaID: %s, ItemID: %s, Quantity: %d",
		cmd.OrderID, cmd.SagaID, cmd.ItemID, cmd.Quantity)

	stockKey := "stock:" + cmd.ItemID
	var failureReason string

	// Check current stock from Redis
	currentStockStr, err := redisClient.Get(ctx, stockKey).Result()
	if err == redis.Nil {
		failureReason = "ITEM_NOT_FOUND_IN_STOCK"
		log.Printf("Stock not found for ItemID: %s during reservation for OrderID: %s.", cmd.ItemID, cmd.OrderID)
	} else if err != nil {
		failureReason = "REDIS_ERROR_GET_STOCK"
		log.Printf("Error getting stock for ItemID %s from Redis: %v", cmd.ItemID, err)
	} else {
		currentStock, convErr := strconv.Atoi(currentStockStr)
		if convErr != nil {
			failureReason = "INVALID_STOCK_FORMAT"
			log.Printf("Error converting stock '%s' to int for ItemID %s: %v", currentStockStr, cmd.ItemID, convErr)
		} else if currentStock < cmd.Quantity {
			failureReason = "INSUFFICIENT_STOCK"
			log.Printf("Insufficient stock for ItemID: %s. Current: %d, Requested: %d for OrderID: %s.",
				cmd.ItemID, currentStock, cmd.Quantity, cmd.OrderID)
		}
	}

	if failureReason != "" {
		failPayload := events.StockReservationFailedEventPayload{
			SagaID:   cmd.SagaID,
			OrderID:  cmd.OrderID,
			ItemID:   cmd.ItemID,
			Quantity: cmd.Quantity,
			Reason:   failureReason,
		}
		if err := publishEvent(appConfig.InventoryReplyEventsStream, "StockReservationFailedEvent", failPayload); err != nil {
			log.Printf("Failed to publish stock reservation failure event: %v", err)
		}
		return
	}

	// Attempt to decrement stock
	newStockVal, err := redisClient.DecrBy(ctx, stockKey, int64(cmd.Quantity)).Result()
	if err != nil {
		log.Printf("Error decrementing stock for ItemID %s in Redis: %v", cmd.ItemID, err)
		failPayload := events.StockReservationFailedEventPayload{
			SagaID:   cmd.SagaID,
			OrderID:  cmd.OrderID,
			ItemID:   cmd.ItemID,
			Quantity: cmd.Quantity,
			Reason:   "REDIS_ERROR_DECR_STOCK",
		}
		if err := publishEvent(appConfig.InventoryReplyEventsStream, "StockReservationFailedEvent", failPayload); err != nil {
			log.Printf("Failed to publish stock reservation failure event: %v", err)
		}
		return
	}

	log.Printf("Stock reserved successfully for OrderID: %s, ItemID: %s. New stock: %d", cmd.OrderID, cmd.ItemID, newStockVal)
	successPayload := events.StockReservedEventPayload{
		SagaID:           cmd.SagaID,
		OrderID:          cmd.OrderID,
		ItemID:           cmd.ItemID,
		QuantityReserved: cmd.Quantity,
	}
	if err := publishEvent(appConfig.InventoryReplyEventsStream, "StockReservedEvent", successPayload); err != nil {
		log.Printf("Failed to publish stock reserved event: %v", err)
	}
}

func handleReleaseStock(cmd events.ReleaseStockCommandPayload) {
	log.Printf("Processing ReleaseStockCommand (Compensation) for OrderID: %s, SagaID: %s, ItemID: %s, Quantity: %d",
		cmd.OrderID, cmd.SagaID, cmd.ItemID, cmd.Quantity)

	stockKey := "stock:" + cmd.ItemID

	// Increment stock (compensation)
	// Note: Consider if the item stock was ever initialized. If not, INCRBY might create it at 0 then increment.
	// This is generally safe for compensation as we are returning what was supposedly taken.
	_, err := redisClient.IncrBy(ctx, stockKey, int64(cmd.Quantity)).Result()
	if err != nil {
		log.Printf("CRITICAL: Error releasing (incrementing) stock for ItemID %s in Redis: %v. Manual intervention might be needed.", cmd.ItemID, err)
		failPayload := events.StockReleaseFailedEventPayload{
			SagaID:   cmd.SagaID,
			OrderID:  cmd.OrderID,
			ItemID:   cmd.ItemID,
			Quantity: cmd.Quantity,
			Reason:   "REDIS_ERROR_INCR_STOCK",
		}
		if err := publishEvent(appConfig.InventoryReplyEventsStream, "StockReleaseFailedEvent", failPayload); err != nil {
			log.Printf("Failed to publish stock release failure event: %v", err)
		}
		return
	}

	log.Printf("Stock released successfully for OrderID: %s, ItemID: %s.", cmd.OrderID, cmd.ItemID)
	successPayload := events.StockReleasedEventPayload{
		SagaID:           cmd.SagaID,
		OrderID:          cmd.OrderID,
		ItemID:           cmd.ItemID,
		QuantityReleased: cmd.Quantity,
	}
	if err := publishEvent(appConfig.InventoryReplyEventsStream, "StockReleasedEvent", successPayload); err != nil {
		log.Printf("Failed to publish stock released event: %v", err)
	}
}

// Helper endpoint to initialize stock for an item (for testing)
type InitializeStockRequest struct {
	ItemID string `json:"itemId"`
	Stock  int    `json:"stock"`
}

func initializeStockHandler(c echo.Context) error {
	req := new(InitializeStockRequest)
	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request: "+err.Error())
	}
	if req.ItemID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "itemId is required")
	}

	stockKey := "stock:" + req.ItemID
	err := redisClient.Set(ctx, stockKey, req.Stock, 0).Err()
	if err != nil {
		log.Printf("Error setting initial stock for %s: %v", req.ItemID, err)
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to initialize stock")
	}
	// Optionally, ensure product exists in MongoDB catalog too
	// count, _ := productCollection.CountDocuments(ctx, bson.M{"_id": req.ItemID})
	// if count == 0 {
	// log.Printf("Warning: Initializing stock for item %s not found in MongoDB catalog.", req.ItemID)
	// // Potentially add a minimal product entry or return a warning
	// }

	log.Printf("Stock for ItemID %s initialized to %d", req.ItemID, req.Stock)
	return c.JSON(http.StatusOK, map[string]interface{}{"itemId": req.ItemID, "stockSetTo": req.Stock})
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
		ID:     "*",
		Values: mapValues,
	}).Err()

	if err != nil {
		return fmt.Errorf("failed to publish event %s to stream %s: %w", eventType, streamName, err)
	}
	log.Printf("Event %s published to stream %s for SagaID %s (details in payload).", eventType, streamName, getSagaIDFromPayload(payload))
	return nil
}

func getSagaIDFromPayload(payload interface{}) string {
	type SagaIdentifier struct {
		SagaID string `json:"sagaId"`
	}
	var si SagaIdentifier
	payloadBytes, _ := json.Marshal(payload)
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
MongoDB 'products_saga' collection:
Stores product catalog information. The `_id` should match `ItemID`.
Example document:
{
  "_id": "item001",
  "name": "Go Gopher Plush - Saga Edition",
  "description": "A cuddly Go gopher, managed by Saga.",
  "price": 25.50
}

Redis Keys:
- "stock:item001": "50" (String value representing current available stock)
*/
