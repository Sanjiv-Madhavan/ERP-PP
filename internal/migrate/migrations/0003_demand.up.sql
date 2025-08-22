-- PIRs (release flag makes it "real" for MRP)
CREATE TABLE IF NOT EXISTS mrp.pir (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE CASCADE,
    plant_id uuid NOT NULL REFERENCES mrp.plants(id) ON DELETE CASCADE,
    date date NOT NULL,
    quantity mrp.qty NOT NULL,
    version text NOT NULL DEFAULT 'V1',
    is_released boolean NOT NULL DEFAULT true,
    UNIQUE(material_id, plant_id, date, version)
);

-- Sales orders & items
CREATE TABLE IF NOT EXISTS mrp.sales_orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    so_number text NOT NULL,
    plant_id uuid NOT NULL REFERENCES mrp.plants(id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS mrp.sales_order_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    so_id uuid NOT NULL REFERENCES mrp.sales_orders(id) ON DELETE CASCADE,
    material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE RESTRICT,
    req_date date NOT NULL,
    quantity mrp.qty NOT NULL CHECK (quantity > 0),
    status text NOT NULL DEFAULT 'OPEN'
);