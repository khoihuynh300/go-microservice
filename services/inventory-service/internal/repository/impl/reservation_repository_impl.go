package impl

import (
	"context"

	"github.com/google/uuid"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/domain/models"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/repository"
)

type reservationRepository struct {
	baseRepository
}

func NewReservationRepository() repository.ReservationRepository {
	return &reservationRepository{
		baseRepository: baseRepository{},
	}
}

func (r *reservationRepository) CreateReservation(ctx context.Context, reservation *models.Reservation) error {
	return nil
}

func (r *reservationRepository) GetReservationByID(ctx context.Context, id uuid.UUID) (*models.Reservation, error) {
	return nil, nil
}

func (r *reservationRepository) GetReservationByOrderItem(ctx context.Context, orderItemID uuid.UUID) (*models.Reservation, error) {
	return nil, nil
}

func (r *reservationRepository) ListReservationsByOrder(ctx context.Context, orderID uuid.UUID) ([]*models.Reservation, error) {
	return nil, nil
}

func (r *reservationRepository) ListReservationsByInventory(ctx context.Context, inventoryID uuid.UUID) ([]*models.Reservation, error) {
	return nil, nil
}

func (r *reservationRepository) UpdateReservationStatus(ctx context.Context, id uuid.UUID, status string) error {
	return nil
}

func (r *reservationRepository) CompleteReservation(ctx context.Context, id uuid.UUID) (*models.Reservation, error) {
	return nil, nil
}

func (r *reservationRepository) CancelReservation(ctx context.Context, id uuid.UUID) (*models.Reservation, error) {
	return nil, nil
}

func (r *reservationRepository) GetExpiredReservations(ctx context.Context, limit int32) ([]*models.Reservation, error) {
	return nil, nil
}
