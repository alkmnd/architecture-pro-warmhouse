package db

import (
	"context"
	"fmt"
	"log"
	"os"

	"telemetry-service/models"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

var DB driver.Conn

func Init(url string) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{os.Getenv("CLICKHOUSE_URL")},
		Auth: clickhouse.Auth{
			Database: "default",
			Username: "default",
			Password: "",
		},
	})
	if err != nil {
		log.Fatalf("connect to ClickHouse: %v", err)
	}

	DB = conn
}

func Create(data models.TelemetryData) error {
	ctx := context.Background()
	err := DB.Exec(ctx, `
		INSERT INTO telemetry (device_id, timestamp, status, value, unit) VALUES (?, ?, ?, ?, ?)
	`, data.DeviceID, data.Timestamp, data.Status, data.Value, data.Unit)

	return err
}

func GetByDeviceIDWithinPeriod(deviceID string, start, end int64) ([]models.TelemetryData, error) {
	var result []models.TelemetryData

	query := fmt.Sprintf(`
		SELECT device_id, timestamp, status, value, unit FROM telemetry
		WHERE device_id = '%s' AND timestamp BETWEEN %d AND %d
		ORDER BY timestamp ASC
	`, deviceID, start, end)

	rows, err := DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var item models.TelemetryData
		if err := rows.Scan(&item.DeviceID, &item.Timestamp, &item.Status, &item.Value, &item.Unit); err != nil {
			log.Printf("Scanning: %v", err)
			continue
		}
		result = append(result, item)
	}

	return result, nil
}
