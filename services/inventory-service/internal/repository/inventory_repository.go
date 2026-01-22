package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/domain/models"
)

type InventoryRepository interface {
	Repository
	CreateInventory(ctx context.Context, inventory *models.Inventory) error
	GetInventoryByID(ctx context.Context, id uuid.UUID) (*models.Inventory, error)
	GetInventoriesByProductID(ctx context.Context, productID uuid.UUID) ([]*models.Inventory, error)
	ListInventories(ctx context.Context, WareHouseID *uuid.UUID, page, pageSize int32) ([]*models.Inventory, int64, error)
	SoftDeleteInventory(ctx context.Context, id uuid.UUID) error

	IncrementInventoryQuantity(ctx context.Context, id uuid.UUID, amount int32) (*models.Inventory, error)
	DecrementInventoryQuantity(ctx context.Context, id uuid.UUID, amount int32) (*models.Inventory, error)
	IncrementReservedQuantity(ctx context.Context, id uuid.UUID, amount int32) (*models.Inventory, error)
	DecrementReservedQuantity(ctx context.Context, id uuid.UUID, amount int32) (*models.Inventory, error)
}
