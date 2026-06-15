package models

import "time"

type DeviceEvent struct {
	DeviceID int       `json:"device_id"`
	Status   string    `json:"status"`
	Time     time.Time `json:"time"`
	Value    float64   `json:"value"`
}

type Event string
