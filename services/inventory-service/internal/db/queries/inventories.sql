-- name: CreateInventory :one
INSERT INTO inventories (id, product_id, quantity, warehouse_id, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetInventoryByID :one
SELECT * FROM inventories WHERE id = $1 AND deleted_at IS NULL;

-- name: GetInventoriesByProductID :many
SELECT * FROM inventories WHERE product_id = $1 AND deleted_at IS NULL;

-- name: ListInventories :many
SELECT * FROM inventories
WHERE
    (sqlc.narg('warehouse_id')::uuid IS NULL OR warehouse_id = sqlc.narg('warehouse_id'))
    AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountInventories :one
SELECT COUNT(*) FROM inventories WHERE deleted_at IS NULL;

-- name: IncrementInventoryQuantity :one
UPDATE inventories
SET quantity = quantity + $2, updated_at = $3
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: DecrementInventoryQuantity :one
UPDATE inventories
SET quantity = quantity - $2, updated_at = $3
WHERE id = $1 AND quantity >= $2 AND deleted_at IS NULL
RETURNING *;

-- name: IncrementReservedQuantity :one
UPDATE inventories
SET reserved_quantity = reserved_quantity + $2, updated_at = $3
WHERE id = $1 AND (quantity - reserved_quantity) >= $2 AND deleted_at IS NULL
RETURNING *;

-- name: DecrementReservedQuantity :one
UPDATE inventories
SET reserved_quantity = reserved_quantity - $2, updated_at = $3
WHERE id = $1 AND reserved_quantity >= $2 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteInventory :exec
UPDATE inventories
SET deleted_at = $2
WHERE id = $1 AND deleted_at IS NULL;
