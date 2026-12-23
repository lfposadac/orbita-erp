-- Compras: órdenes de compra a proveedores y su recepción, que suma inventario.
-- Igual que en ventas, los importes de cada línea los calcula PostgreSQL
-- (numeric, columnas generadas) y los totales de la orden se recalculan al
-- guardar las líneas.
CREATE TABLE purchase_orders (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    number        text NOT NULL,
    status        text NOT NULL DEFAULT 'draft'
                  CHECK (status IN ('draft', 'sent', 'partial', 'received', 'cancelled')),
    supplier_id   uuid NOT NULL REFERENCES contacts(id),
    issue_date    date NOT NULL DEFAULT current_date,
    expected_date date,
    notes         text NOT NULL DEFAULT '',
    subtotal      numeric(14,2) NOT NULL DEFAULT 0,
    tax_total     numeric(14,2) NOT NULL DEFAULT 0,
    total         numeric(14,2) NOT NULL DEFAULT 0,
    owner_id      uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, number)
);
CREATE INDEX purchase_orders_tenant_idx ON purchase_orders (tenant_id, issue_date DESC, created_at DESC);
CREATE INDEX purchase_orders_supplier_idx ON purchase_orders (tenant_id, supplier_id);

CREATE TABLE purchase_order_lines (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id      uuid NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    position      int NOT NULL,
    -- CASCADE: la API nunca borra productos (se desactivan); solo se borran al
    -- eliminar la empresa, y sin CASCADE ese borrado fallaría por el orden de
    -- los disparadores de integridad (las líneas cuelgan de la orden, no de la empresa).
    product_id    uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    description   text NOT NULL,
    qty           numeric(14,2) NOT NULL CHECK (qty > 0),
    received_qty  numeric(14,2) NOT NULL DEFAULT 0 CHECK (received_qty >= 0 AND received_qty <= qty),
    unit_cost     numeric(14,2) NOT NULL CHECK (unit_cost >= 0),
    tax_rate      numeric(5,2)  NOT NULL DEFAULT 0 CHECK (tax_rate BETWEEN 0 AND 100),
    line_subtotal numeric(14,2) GENERATED ALWAYS AS (round(qty * unit_cost, 2)) STORED,
    line_tax      numeric(14,2) GENERATED ALWAYS AS (round(round(qty * unit_cost, 2) * tax_rate / 100, 2)) STORED
);
CREATE INDEX purchase_lines_order_idx ON purchase_order_lines (order_id, position);
CREATE INDEX purchase_lines_product_idx ON purchase_order_lines (product_id);

-- El kardex muestra de qué orden de compra salió cada entrada.
ALTER TABLE stock_movements
    ADD COLUMN purchase_order_id uuid REFERENCES purchase_orders(id) ON DELETE SET NULL;
