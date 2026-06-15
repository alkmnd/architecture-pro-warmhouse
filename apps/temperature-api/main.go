package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/temperature", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		location := query.Get("location")

		resp := getRandomTemperature(location, "")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	mux.HandleFunc("/temperature/{id}", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		location := query.Get("location")
		sensorID := strings.TrimPrefix(r.URL.Path, "/temperature/")

		resp := getRandomTemperature(location, sensorID)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	http.ListenAndServe(":8081", mux)
}

func getRandomTemperature(location string, sensorID string) *TemperatureResponse {
	// If no location is provided, use a default based on sensor ID
	if location == "" {
		switch sensorID {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		default:
			location = "Unknown"
		}
	}

	// If no sensor ID is provided, generate one based on location
	if sensorID == "" {
		switch location {
		case "Living Room":
			sensorID = "1"
		case "Bedroom":
			sensorID = "2"
		case "Kitchen":
			sensorID = "3"
		default:
			sensorID = "0"
		}
	}

	temp := rand.Float64()*40 - 10
	unit := "°C"

	statuses := []string{"processing", "stopped", "inactive"}
	status := statuses[rand.Intn(len(statuses))]

	sensorTypes := []string{"ambient", "floor", "wall"}
	sensorType := sensorTypes[rand.Intn(len(sensorTypes))]

	return &TemperatureResponse{
		Value:       temp,
		Unit:        unit,
		Timestamp:   time.Now(),
		Location:    location,
		Status:      status,
		SensorID:    sensorID,
		SensorType:  sensorType,
		Description: "",
	}
}

type TemperatureResponse struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
}
