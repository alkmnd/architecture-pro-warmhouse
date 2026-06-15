package services

import (
	"device-service/models"
	"encoding/json"

	"github.com/streadway/amqp"
)

func PublishEvent(ch *amqp.Channel, event models.DeviceEvent) error {
	body, _ := json.Marshal(event)

	return ch.Publish(
		"device_events",
		"status",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
}
