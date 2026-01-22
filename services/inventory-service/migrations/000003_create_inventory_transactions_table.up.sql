CREATE TYPE inventory_txn_type_status_enum AS ENUM (
    'restock', 'sale', 'return', 'transfer'
);

CREATE TYPE reference_type_enum AS ENUM (
    'order', 'transfer'
);

CREATE TABLE IF NOT EXISTS inventory_transactions (
    id UUID PRIMARY KEY,
    inventory_id UUID NOT NULL,
    product_id UUID NOT NULL,
    transaction_type inventory_txn_type_status_enum NOT NULL,
    quantity INT NOT NULL,
    previous_quantity INT NOT NULL,
    new_quantity INT NOT NULL,
    reference_id UUID,
    reference_type reference_type_enum,
    note TEXT,
    created_by UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (inventory_id) REFERENCES inventories(id) ON DELETE CASCADE
);

CREATE INDEX idx_inventory_transactions_inventory_id ON inventory_transactions(inventory_id);
CREATE INDEX idx_inventory_transactions_product_id ON inventory_transactions(product_id);
CREATE INDEX idx_inventory_transactions_reference ON inventory_transactions(reference_id, reference_type);
