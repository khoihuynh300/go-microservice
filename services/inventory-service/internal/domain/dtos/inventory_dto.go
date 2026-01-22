package dtos

type CreateInventoryDTO struct {
	ProductID   string
	Quantity    int32
	WarehouseID string
}

type UpdateInventoryDTO struct {
	ID          string
	WarehouseID *string
}

type ListInventoriesDTO struct {
	WareHouseID *string
	Page        int32
	PageSize    int32
}
