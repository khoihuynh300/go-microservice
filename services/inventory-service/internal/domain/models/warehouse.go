package models

import (
	"time"

	"github.com/google/uuid"
)

type WarehouseStatus string

const (
	WarehouseStatusActive       WarehouseStatus = "active"
	WarehouseStatusInactive     WarehouseStatus = "inactive"
	WarehouseStatusDiscontinued WarehouseStatus = "discontinued"
)

type Warehouse struct {
	ID        uuid.UUID
	Location  string
	Capacity  int32
	Status    WarehouseStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}
