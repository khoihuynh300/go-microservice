package models

import (
	"time"

	"github.com/google/uuid"
)

type InventoryTransactionType string

const (
	InventoryTransactionTypeRestock  InventoryTransactionType = "restock"
	InventoryTransactionTypeSale     InventoryTransactionType = "sale"
	InventoryTransactionTypeReturn   InventoryTransactionType = "return"
	InventoryTransactionTypeTransfer InventoryTransactionType = "transfer"
)

type ReferenceType string

const (
	ReferenceTypeOrder    ReferenceType = "order"
	ReferenceTypeTransfer ReferenceType = "transfer"
)

type InventoryTransaction struct {
	ID               uuid.UUID
	InventoryID      uuid.UUID
	ProductID        uuid.UUID
	TransactionType  string
	Quantity         int32
	PreviousQuantity int32
	NewQuantity      int32
	ReferenceID      string
	ReferenceType    string
	Note             string
	CreatedBy        int64
	CreatedAt        time.Time
}
