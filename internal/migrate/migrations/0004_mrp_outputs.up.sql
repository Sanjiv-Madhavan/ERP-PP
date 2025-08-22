-- Proposals created by MRP
CREATE TABLE IF NOT EXISTS mrp.proposals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE RESTRICT,
    plant_id uuid NOT NULL REFERENCES mrp.plants(id) ON DELETE RESTRICT,
    type mrp.proposal_type NOT NULL,
    qty mrp.qty NOT NULL CHECK (qty > 0),
    start_date date,
    finish_date date,
    status text NOT NULL DEFAULT 'PROPOSED',
    -- PROPOSED|CONVERTED|CANCELLED
    pegged_json jsonb,
    -- store pegging links (who/what this covers)
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Dependent requirements (info + anchor for child netting)
CREATE TABLE IF NOT EXISTS mrp.dep_requirements (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_proposal_id uuid REFERENCES mrp.proposals(id) ON DELETE CASCADE,
    component_material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE RESTRICT,
    plant_id uuid NOT NULL REFERENCES mrp.plants(id) ON DELETE RESTRICT,
    required_date date NOT NULL,
    qty mrp.qty NOT NULL
);

-- Optional: mock conversions (PO/ProdOrder)
CREATE TABLE IF NOT EXISTS mrp.prod_orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    proposal_id uuid UNIQUE NOT NULL REFERENCES mrp.proposals(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS mrp.purchase_orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    proposal_id uuid UNIQUE NOT NULL REFERENCES mrp.proposals(id) ON DELETE CASCADE,
    vendor_id uuid NOT NULL REFERENCES mrp.vendors(id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now()
);