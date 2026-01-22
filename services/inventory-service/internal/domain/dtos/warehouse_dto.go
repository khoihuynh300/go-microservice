package dtos

type CreateWarehouseDTO struct {
	Name     string
	Location string
}

type UpdateWarehouseDTO struct {
	ID       string
	Name     *string
	Location *string
	Status   *string
}
