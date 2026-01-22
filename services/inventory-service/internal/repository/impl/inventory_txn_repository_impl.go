package impl

import (
	"context"

	"github.com/google/uuid"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/domain/models"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/repository"
)

type inventoryTxnRepository struct {
	baseRepository
}

func NewInventoryTxnRepository() repository.InventoryTxnRepository {
	return &inventoryTxnRepository{
		baseRepository: baseRepository{},
	}
}

func (r *inventoryTxnRepository) CreateInventoryTransaction(ctx context.Context, txn *models.InventoryTransaction) error {
	return nil
}

func (r *inventoryTxnRepository) GetInventoryTransactionByID(ctx context.Context, id uuid.UUID) (*models.InventoryTransaction, error) {
	return nil, nil
}

func (r *inventoryTxnRepository) ListInventoryTransactions(ctx context.Context) ([]*models.InventoryTransaction, int64, error) {
	return nil, 0, nil
}

func (r *inventoryTxnRepository) GetTransactionsByReference(ctx context.Context, referenceID string, referenceType models.ReferenceType) ([]*models.InventoryTransaction, error) {
	return nil, nil
}
