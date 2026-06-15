package models

type TelemetryData struct {
	DeviceID  string  `json:"device_id"`
	Timestamp int64   `json:"timestamp"`
	Status    string  `json:"status"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit"`
}
