CREATE TYPE warehouse_status_enum AS ENUM ('active', 'inactive', 'discontinued');

CREATE TABLE IF NOT EXISTS warehouses (
    id UUID PRIMARY KEY,
    location VARCHAR(255) NOT NULL,
    capacity INT NOT NULL,
    status warehouse_status_enum NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
