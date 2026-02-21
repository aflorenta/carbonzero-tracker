CREATE TABLE IF NOT EXISTS activities (
    id UUID PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    activity_type VARCHAR(50) NOT NULL,
    distance DOUBLE PRECISION NOT NULL,
    co2_emissions DOUBLE PRECISION NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL
);

-- Convert to hypertable for TimescaleDB (if enabled)
-- SELECT create_hypertable('activities', 'timestamp', if_not_exists => TRUE);
