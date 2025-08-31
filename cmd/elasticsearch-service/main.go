package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/olivere/elastic/v7" // Using a popular Go client for Elasticsearch

	"github.com/arifnurdiansyah92/order-with-saga/pkg/events"
)

type Config struct {
	RedisAddr           string
	ElasticsearchAddr   string
	ListenAddress       string
	ESCommandsStream    string
	ESReplyEventsStream string
}

var (
	redisClient *redis.Client
	esClient    *elastic.Client
	appConfig   Config
	ctx         = context.Background()
	wg          sync.WaitGroup
)

func main() {
	appConfig = Config{
		RedisAddr:           getEnv("REDIS_ADDR", "localhost:6380"),
		ElasticsearchAddr:   getEnv("ELASTICSEARCH_ADDR", "http://localhost:9201"),
		ESCommandsStream:    getEnv("ES_COMMANDS_STREAM", "es_commands_saga"),
		ESReplyEventsStream: getEnv("ES_REPLY_EVENTS_STREAM", "es_reply_events_saga"),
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
	fmt.Println("Elasticsearch Service connected to Redis!")

	// Initialize Elasticsearch Client
	esClient, err = elastic.NewClient(
		elastic.SetURL(appConfig.ElasticsearchAddr),
		elastic.SetSniff(false), // Set to true in production if your cluster size changes
		elastic.SetHealthcheck(true),
	)
	if err != nil {
		log.Fatalf("Error connecting to Elasticsearch: %v", err)
	}
	fmt.Println("Elasticsearch Service connected to Elasticsearch!")
	ensureIndexExists("orders")

	// Create consumer group for the command stream
	consumerName := "es-service-consumer-" + uuid.New().String()
	err = redisClient.XGroupCreateMkStream(ctx, appConfig.ESCommandsStream, "es_service_group", "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		log.Printf("Warning: Error creating group for stream %s: %v. May already exist.", appConfig.ESCommandsStream, err)
	}

	// Start event listener goroutine
	wg.Add(1)
	go listenForCommands(consumerName)

	// Wait for listener goroutine to complete
	wg.Wait()
	log.Println("Elasticsearch Service shut down.")
}

func listenForCommands(consumerName string) {
	defer wg.Done()
	log.Printf("Elasticsearch Service listener started for stream: %s", appConfig.ESCommandsStream)

	for {
		results, err := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    "es_service_group",
			Consumer: consumerName,
			Streams:  []string{appConfig.ESCommandsStream, ">"},
			Count:    10,
			Block:    5 * time.Second,
			NoAck:    false,
		}).Result()

		if err != nil {
			if err == redis.Nil || err == context.DeadlineExceeded {
				continue
			}
			log.Printf("Error reading from command stream: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		for _, streamData := range results {
			for _, message := range streamData.Messages {
				processCommand(message)
				redisClient.XAck(ctx, streamData.Stream, "es_service_group", message.ID)
			}
		}
	}
}

func processCommand(msg redis.XMessage) {
	log.Printf("Processing command message ID %s: Values: %v", msg.ID, msg.Values)

	commandType, okType := msg.Values["type"].(string)
	payloadStr, okPayload := msg.Values["payload"].(string)

	if !okType || !okPayload {
		log.Printf("Message ID %s has missing 'type' or 'payload' field. Skipping.", msg.ID)
		return
	}

	switch commandType {
	case "IndexOrderCommand":
		var payload events.IndexOrderCommandPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			log.Printf("Error unmarshalling IndexOrderCommand payload: %v", err)
			// Optionally publish a failure event
			return
		}
		handleIndexOrder(payload)
	default:
		log.Printf("Unknown command type '%s' received", commandType)
	}
}

func handleIndexOrder(payload events.IndexOrderCommandPayload) {
	log.Printf("Indexing order ID %s", payload.OrderID)

	_, err := esClient.Index().
		Index("orders").
		Id(payload.OrderID). // Use OrderID as the document ID
		BodyJson(payload.Order).
		Do(ctx)

	if err != nil {
		log.Printf("Error indexing order %s: %v", payload.OrderID, err)
		// Publish failure event
		replyPayload := events.OrderIndexingFailedEventPayload{
			SagaID:  payload.SagaID,
			OrderID: payload.OrderID,
			Reason:  err.Error(),
		}
		publishReplyEvent("OrderIndexingFailedEvent", replyPayload)
		return
	}

	log.Printf("Successfully indexed order ID %s", payload.OrderID)
	// Publish success event
	replyPayload := events.OrderIndexedEventPayload{
		SagaID:  payload.SagaID,
		OrderID: payload.OrderID,
	}
	publishReplyEvent("OrderIndexedEvent", replyPayload)
}

func publishReplyEvent(eventType string, payload interface{}) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling reply event payload for type %s: %v", eventType, err)
		return
	}

	err = redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: appConfig.ESReplyEventsStream,
		Values: map[string]interface{}{
			"type":    eventType,
			"payload": string(payloadBytes),
		},
	}).Err()

	if err != nil {
		log.Printf("CRITICAL: Failed to publish reply event %s to stream %s: %v", eventType, appConfig.ESReplyEventsStream, err)
	} else {
		log.Printf("Reply event %s published to stream %s.", eventType, appConfig.ESReplyEventsStream)
	}
}

func ensureIndexExists(indexName string) {
	exists, err := esClient.IndexExists(indexName).Do(ctx)
	if err != nil {
		log.Fatalf("Error checking if index exists: %v", err)
	}
	if !exists {
		// Create the index if it does not exist
		_, err := esClient.CreateIndex(indexName).Do(ctx)
		if err != nil {
			log.Fatalf("Error creating index: %v", err)
		}
		log.Printf("Index '%s' created", indexName)
	} else {
		log.Printf("Index '%s' already exists", indexName)
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
