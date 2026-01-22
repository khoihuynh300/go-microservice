package models

import (
	"time"

	"github.com/google/uuid"
)

type Inventory struct {
	ID               uuid.UUID
	ProductID        uuid.UUID
	Quantity         int32
	ReservedQuantity int32
	WarehouseID      uuid.UUID
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
