CREATE DATABASE IF NOT EXISTS smarthome;

CREATE TABLE IF NOT EXISTS telemetry (
    device_id String,
    timestamp Int64,
    value Float64,
    unit String
) ENGINE = MergeTree()
    ORDER BY (device_id, timestamp);