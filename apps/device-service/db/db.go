package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"device-service/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB represents the database connection
type DB struct {
	Pool *pgxpool.Pool
}

// New creates a new DB instance
func New(connString string) (*DB, error) {
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	// Test the connection
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return &DB{Pool: pool}, nil
}

// Close closes the database connection
func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}

// CreateSensor creates a new sensor in the database
func (db *DB) CreateSensor(ctx context.Context, s models.SensorCreate) (models.Sensor, error) {
	query := `
		INSERT INTO sensors (name, type, location, unit, status, last_updated, created_at)
		VALUES ($1, $2, $3, $4, 'inactive', $5, $5)
		RETURNING id, name, type, location, value, unit, status, last_updated, created_at
	`

	now := time.Now()
	var sensor models.Sensor
	err := db.Pool.QueryRow(ctx, query,
		s.Name,
		s.Type,
		s.Location,
		s.Unit,
		now,
	).Scan(
		&sensor.ID,
		&sensor.Name,
		&sensor.Type,
		&sensor.Location,
		&sensor.Value,
		&sensor.Unit,
		&sensor.Status,
		&sensor.LastUpdated,
		&sensor.CreatedAt,
	)
	if err != nil {
		return models.Sensor{}, fmt.Errorf("error creating sensor: %w", err)
	}

	return sensor, nil
}

// DeleteSensor deletes a sensor by its ID
func (db *DB) DeleteSensor(ctx context.Context, id int) error {
	query := "DELETE FROM sensors WHERE id = $1"
	result, err := db.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error deleting sensor: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("sensor not found")
	}

	return nil
}

// UpdateSensorValue updates the value and status of a sensor
func (db *DB) UpdateSensorValue(ctx context.Context, id int, value float64, status string) error {
	query := `
		UPDATE sensors
		SET value = $1, status = $2, last_updated = $3
		WHERE id = $4
	`

	result, err := db.Pool.Exec(ctx, query, value, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("error updating sensor value: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("sensor not found")
	}

	return nil
}
