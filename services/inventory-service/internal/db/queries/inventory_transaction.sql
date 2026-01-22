-- name: CreateInventoryTransaction :one
INSERT INTO inventory_transactions (
    id,
    inventory_id,
    product_id,
    transaction_type,
    quantity,
    previous_quantity,
    new_quantity,
    reference_id,
    reference_type,
    note,
    created_by,
    created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING *;

-- name: GetInventoryTransaction :one
SELECT * FROM inventory_transactions WHERE id = $1;

-- name: ListInventoryTransactions :many
SELECT * FROM inventory_transactions
WHERE 
    inventory_id = COALESCE(sqlc.narg('inventory_id'), inventory_id)
    AND product_id = COALESCE(sqlc.narg('product_id'), product_id)
    AND transaction_type = COALESCE(sqlc.narg('transaction_type'), transaction_type)
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountInventoryTransactions :one
SELECT COUNT(*) FROM inventory_transactions
WHERE 
    inventory_id = COALESCE(sqlc.narg('inventory_id'), inventory_id)
    AND product_id = COALESCE(sqlc.narg('product_id'), product_id)
    AND transaction_type = COALESCE(sqlc.narg('transaction_type'), transaction_type);

-- name: GetTransactionByReference :many
SELECT * FROM inventory_transactions
WHERE reference_id = $1 AND reference_type = $2
ORDER BY created_at DESC;

-- name: GetProductTransactionHistory :many
SELECT * FROM inventory_transactions
WHERE product_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountProductTransactionHistory :one
SELECT COUNT(*) FROM inventory_transactions
WHERE product_id = $1;
