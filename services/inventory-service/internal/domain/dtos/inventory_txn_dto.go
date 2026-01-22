package dtos

type CreateInventoryTxnDTO struct {
	InventoryID      string
	ProductID        string
	TransactionType  string
	Quantity         int32
	PreviousQuantity int32
	NewQuantity      int32
	ReferenceID      string
	ReferenceType    string
	Note             string
	CreatedBy        string
}

type ListInventoryTxnsDTO struct {
	InventoryID     *string
	ProductID       *string
	TransactionType *string
	Page            int32
	PageSize        int32
}
