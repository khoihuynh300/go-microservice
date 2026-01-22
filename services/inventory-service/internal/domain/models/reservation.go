package models

import (
	"time"

	"github.com/google/uuid"
)

type ReservationStatus string

const (
	ReservationStatusActive    ReservationStatus = "active"
	ReservationStatusCompleted ReservationStatus = "completed"
	ReservationStatusCancelled ReservationStatus = "cancelled"
	ReservationStatusExpired   ReservationStatus = "expired"
)

type Reservation struct {
	ID          uuid.UUID
	InventoryID uuid.UUID
	ProductID   uuid.UUID
	OrderID     uuid.UUID
	OrderItemID uuid.UUID
	Quantity    int32
	Status      ReservationStatus
	ExpiresAt   time.Time
	CompletedAt *time.Time
	CancelledAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
