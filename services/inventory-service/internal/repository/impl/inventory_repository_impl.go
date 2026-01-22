package impl

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	sqlc "github.com/khoihuynh300/go-microservice/inventory-service/internal/db/generated"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/domain/models"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/repository"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/utils/convert"
)

type inventoryRepository struct {
	baseRepository
}

func NewInventoryRepository() repository.InventoryRepository {
	return &inventoryRepository{
		baseRepository: baseRepository{},
	}
}

func (r *inventoryRepository) CreateInventory(ctx context.Context, inventory *models.Inventory) error {
	now := time.Now()

	row, err := r.queries(ctx).CreateInventory(ctx, sqlc.CreateInventoryParams{
		ID:          uuid.New(),
		ProductID:   inventory.ProductID,
		Quantity:    inventory.Quantity,
		WarehouseID: inventory.WarehouseID,
		CreatedAt:   now,
		UpdatedAt:   now,
	})

	if err != nil {
		return err
	}

	inventory.ID = row.ID
	inventory.CreatedAt = row.CreatedAt
	inventory.UpdatedAt = row.UpdatedAt

	return nil
}

func (r *inventoryRepository) GetInventoryByID(ctx context.Context, id uuid.UUID) (*models.Inventory, error) {
	row, err := r.queries(ctx).GetInventoryByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return r.toModel(&row), nil
}

func (r *inventoryRepository) GetInventoriesByProductID(ctx context.Context, productID uuid.UUID) ([]*models.Inventory, error) {
	rows, err := r.queries(ctx).GetInventoriesByProductID(ctx, productID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	inventories := make([]*models.Inventory, 0, len(rows))
	for _, row := range rows {
		inventories = append(inventories, r.toModel(&row))
	}

	return inventories, nil
}

func (r *inventoryRepository) ListInventories(ctx context.Context, WareHouseID *uuid.UUID, page, pageSize int32) ([]*models.Inventory, int64, error) {
	row, err := r.queries(ctx).ListInventories(ctx, sqlc.ListInventoriesParams{
		Limit:       pageSize,
		Offset:      pageSize * (page - 1),
		WarehouseID: convert.PtrToUUID(WareHouseID),
	})

	if err != nil {
		return nil, 0, err
	}

	inventories := make([]*models.Inventory, 0, len(row))
	for _, dbInventory := range row {
		inventories = append(inventories, r.toModel(&dbInventory))
	}

	return inventories, 0, nil
}

func (r *inventoryRepository) SoftDeleteInventory(ctx context.Context, id uuid.UUID) error {
	now := time.Now()

	err := r.queries(ctx).SoftDeleteInventory(ctx, sqlc.SoftDeleteInventoryParams{
		ID:        id,
		DeletedAt: pgtype.Timestamptz{Time: now, Valid: true},
	})

	if err != nil {
		return err
	}

	return nil
}

func (r *inventoryRepository) IncrementInventoryQuantity(ctx context.Context, id uuid.UUID, amount int32) (*models.Inventory, error) {
	now := time.Now()

	row, err := r.queries(ctx).IncrementInventoryQuantity(ctx, sqlc.IncrementInventoryQuantityParams{
		ID:        id,
		UpdatedAt: now,
		Quantity:  amount,
	})

	if err != nil {
		return nil, err
	}

	return r.toModel(&row), nil
}

func (r *inventoryRepository) DecrementInventoryQuantity(ctx context.Context, id uuid.UUID, amount int32) (*models.Inventory, error) {
	now := time.Now()

	row, err := r.queries(ctx).DecrementInventoryQuantity(ctx, sqlc.DecrementInventoryQuantityParams{
		ID:        id,
		UpdatedAt: now,
		Quantity:  amount,
	})

	if err != nil {
		return nil, err
	}

	return r.toModel(&row), nil
}

func (r *inventoryRepository) IncrementReservedQuantity(ctx context.Context, id uuid.UUID, amount int32) (*models.Inventory, error) {
	now := time.Now()

	row, err := r.queries(ctx).IncrementReservedQuantity(ctx, sqlc.IncrementReservedQuantityParams{
		ID:               id,
		UpdatedAt:        now,
		ReservedQuantity: amount,
	})

	if err != nil {
		return nil, err
	}

	return r.toModel(&row), nil
}

func (r *inventoryRepository) DecrementReservedQuantity(ctx context.Context, id uuid.UUID, amount int32) (*models.Inventory, error) {
	now := time.Now()

	row, err := r.queries(ctx).DecrementReservedQuantity(ctx, sqlc.DecrementReservedQuantityParams{
		ID:               id,
		UpdatedAt:        now,
		ReservedQuantity: amount,
	})

	if err != nil {
		return nil, err
	}

	return r.toModel(&row), nil
}

func (r *inventoryRepository) toModel(row *sqlc.Inventory) *models.Inventory {
	return &models.Inventory{
		ID:               row.ID,
		ProductID:        row.ProductID,
		Quantity:         row.Quantity,
		ReservedQuantity: row.ReservedQuantity,
		WarehouseID:      row.WarehouseID,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}
