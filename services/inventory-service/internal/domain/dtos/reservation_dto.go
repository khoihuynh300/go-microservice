package dtos

import "time"

type CreateReservationDTO struct {
	InventoryID string
	ProductID   string
	OrderID     string
	OrderItemID string
	Quantity    int32
	ExpiresAt   time.Time
}
