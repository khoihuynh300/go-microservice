package impl

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	sqlc "github.com/khoihuynh300/go-microservice/inventory-service/internal/db/generated"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/domain/models"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/repository"
)

type warehouseRepository struct {
	baseRepository
}

func NewWarehouseRepository() repository.WarehouseRepository {
	return &warehouseRepository{
		baseRepository: baseRepository{},
	}
}

func (r *warehouseRepository) CreateWarehouse(ctx context.Context, warehouse *models.Warehouse) error {
	now := time.Now()

	row, err := r.queries(ctx).CreateWarehouse(ctx, sqlc.CreateWarehouseParams{
		Location:  warehouse.Location,
		Capacity:  warehouse.Capacity,
		Status:    sqlc.WarehouseStatusEnum(warehouse.Status),
		CreatedAt: now,
		UpdatedAt: now,
	})

	if err != nil {
		return err
	}

	warehouse.ID = row.ID
	warehouse.CreatedAt = row.CreatedAt
	warehouse.UpdatedAt = row.UpdatedAt

	return nil
}

func (r *warehouseRepository) GetWarehouseByID(ctx context.Context, id uuid.UUID) (*models.Warehouse, error) {
	row, err := r.queries(ctx).GetWarehouseByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return r.toModel(&row), nil
}

func (r *warehouseRepository) UpdateWarehouse(ctx context.Context, warehouse *models.Warehouse) error {
	now := time.Now()

	return r.queries(ctx).UpdateWarehouse(ctx, sqlc.UpdateWarehouseParams{
		ID:        warehouse.ID,
		Location:  warehouse.Location,
		Status:    sqlc.WarehouseStatusEnum(warehouse.Status),
		Capacity:  warehouse.Capacity,
		UpdatedAt: now,
	})
}

func (r *warehouseRepository) toModel(row *sqlc.Warehouse) *models.Warehouse {
	return &models.Warehouse{
		ID:        row.ID,
		Location:  row.Location,
		Capacity:  row.Capacity,
		Status:    models.WarehouseStatus(row.Status),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
