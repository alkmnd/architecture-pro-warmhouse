package consumers

import (
	"encoding/json"
	"log"
	"os"

	"telemetry-service/db"
	"telemetry-service/models"

	"github.com/streadway/amqp"
)

func ConnectToRabbitMQ() (*amqp.Connection, error) {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		url = "amqp://guest:guest@localhost:5672/"
	}

	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	return conn, nil
}

func ConsumeTelemetry() {
	conn, err := ConnectToRabbitMQ()
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to create chanel: %v", err)
	}
	defer ch.Close()

	err = ch.ExchangeDeclare("telemetry_events", "direct", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to declare exchange: %v", err)
	}

	q, err := ch.QueueDeclare("telemetry_queue", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	err = ch.QueueBind(q.Name, "data", "telemetry_events", false, nil)
	if err != nil {
		log.Fatalf("Binding: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to read from queue: %v", err)
	}

	for msg := range msgs {
		var data models.TelemetryData
		if err := json.Unmarshal(msg.Body, &data); err != nil {
			log.Printf("Failed to parse JSON: %v", err)
			msg.Ack(false)
			continue
		}

		if err := db.Create(data); err != nil {
			log.Printf("Failed to save: %v", err)
			msg.Nack(false, false)
			continue
		}

		msg.Ack(false)
	}
}
