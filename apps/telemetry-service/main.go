package main

import (
	"log"
	"os"

	"telemetry-service/consumers"
	"telemetry-service/db"
	"telemetry-service/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	dbURL := getEnv("CLICKHOUSE_URL", "")
	// Connecting to ClickHouse
	db.Init(dbURL)

	go consumers.ConsumeTelemetry()

	r := gin.Default()
	handlers.Register(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	log.Printf("Server starting on %s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v\n", err)
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
