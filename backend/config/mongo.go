package config

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectDatabase() {
	isProd := os.Getenv("PROD") == "YES"

	// Command Monitor
	monitor := &event.CommandMonitor{
		Started: func(ctx context.Context, evt *event.CommandStartedEvent) {
			if !isProd {
				cmdStr := evt.Command.String()
				if len(cmdStr) > 500 {
					cmdStr = cmdStr[:500] + "...(truncated)"
				}
				log.Printf("[MongoDB] ▶ Command Started\n  ↪︎ Type: %s\n  ↪︎ Command: %s\n", evt.CommandName, cmdStr)
			}
		},
		Failed: func(ctx context.Context, evt *event.CommandFailedEvent) {
			log.Printf("[MongoDB] ❌ Command Failed\n  ↪︎ Type: %s\n  ↪︎ Failure: %v\n", evt.CommandName, evt.Failure)
		},
		Succeeded: func(ctx context.Context, evt *event.CommandSucceededEvent) {
			if !isProd {
				log.Printf("[MongoDB] ✅ Command Succeeded\n  ↪︎ Type: %s\n  ↪︎ Duration: %v\n", evt.CommandName, evt.Duration)
			}
		},
	}

	MONGO_URL := os.Getenv("MONGO_URL")
	if MONGO_URL == "" {
		log.Fatal("MONGO_URL is not configured")
	}

	MONGO_DB := os.Getenv("MONGO_DB")
	if MONGO_DB == "" {
		log.Fatal("MONGO_DB is not configured")
	}

	// MongoDB Connection Options
	clientOptions := options.Client().
		ApplyURI(MONGO_URL).
		SetMonitor(monitor)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatalf("[MongoDB] ❌ Connection Error: %v", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("[MongoDB] ❌ Ping Error: %v", err)
	}

	DB = client.Database(MONGO_DB)
	log.Printf("✅ Connected to MongoDB:  %s", MONGO_DB)
}

func GetCollection(name string) *mongo.Collection {
	if os.Getenv("PROD") != "YES" {
		log.Printf("[MongoDB] 📦 Accessing collection: %s", name)
	}
	return DB.Collection(name)
}
