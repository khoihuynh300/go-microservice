package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/khoihuynh300/go-microservice/inventory-service/internal/domain/models"
)

type InventoryTxnRepository interface {
	Repository
	CreateInventoryTransaction(ctx context.Context, txn *models.InventoryTransaction) error
	GetInventoryTransactionByID(ctx context.Context, id uuid.UUID) (*models.InventoryTransaction, error)
	ListInventoryTransactions(ctx context.Context) ([]*models.InventoryTransaction, int64, error)
	GetTransactionsByReference(ctx context.Context, referenceID string, referenceType models.ReferenceType) ([]*models.InventoryTransaction, error)
}
