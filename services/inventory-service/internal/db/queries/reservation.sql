-- name: CreateReservation :one
INSERT INTO reservations (
    id,
    inventory_id,
    product_id,
    order_id,
    order_item_id,
    quantity,
    expires_at,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: GetReservationByID :one
SELECT * FROM reservations WHERE id = $1;

-- name: GetReservationByOrderItem :one
SELECT * FROM reservations WHERE order_item_id = $1;

-- name: ListReservationsByOrderID :many
SELECT * FROM reservations 
WHERE order_id = $1
ORDER BY created_at DESC;

-- name: ListReservationsByInventory :many
SELECT * FROM reservations 
WHERE inventory_id = $1 AND status = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountReservationsByInventory :one
SELECT COUNT(*) FROM reservations
WHERE inventory_id = $1 AND status = $2;

-- name: CompleteReservation :one
UPDATE reservations
SET 
    status = 'completed',
    completed_at = $2
WHERE id = $1
RETURNING *;

-- name: CancelReservation :one
UPDATE reservations
SET 
    status = 'cancelled',
    cancelled_at = $2
WHERE id = $1
RETURNING *;
