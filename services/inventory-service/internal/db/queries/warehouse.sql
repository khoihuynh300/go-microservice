-- name: CreateWarehouse :one
INSERT INTO warehouses (id, location, capacity, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListWarehouses :many
SELECT * FROM warehouses
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: GetWarehouseByID :one
SELECT * FROM warehouses WHERE id = $1;

-- name: UpdateWarehouse :exec
UPDATE warehouses
SET 
    location = $2, 
    status = $3, 
    capacity = $4,
    updated_at = $5
WHERE id = $1;

-- name: DeleteWarehouse :exec
DELETE FROM warehouses WHERE id = $1;
