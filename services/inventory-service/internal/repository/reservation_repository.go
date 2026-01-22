package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/domain/models"
)

type ReservationRepository interface {
	Repository
	CreateReservation(ctx context.Context, reservation *models.Reservation) error
	GetReservationByID(ctx context.Context, id uuid.UUID) (*models.Reservation, error)
	GetReservationByOrderItem(ctx context.Context, orderItemID uuid.UUID) (*models.Reservation, error)
	ListReservationsByOrder(ctx context.Context, orderID uuid.UUID) ([]*models.Reservation, error)
	ListReservationsByInventory(ctx context.Context, inventoryID uuid.UUID) ([]*models.Reservation, error)
	UpdateReservationStatus(ctx context.Context, id uuid.UUID, status string) error
	CompleteReservation(ctx context.Context, id uuid.UUID) (*models.Reservation, error)
	CancelReservation(ctx context.Context, id uuid.UUID) (*models.Reservation, error)
	GetExpiredReservations(ctx context.Context, limit int32) ([]*models.Reservation, error)
}
