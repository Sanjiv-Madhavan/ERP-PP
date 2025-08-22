-- Plants
CREATE TABLE IF NOT EXISTS mrp.plants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text UNIQUE NOT NULL,
    name text NOT NULL,
    timezone text NOT NULL DEFAULT 'UTC'
);

-- Materials
CREATE TABLE IF NOT EXISTS mrp.materials (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text UNIQUE NOT NULL,
    description text NOT NULL,
    type text NOT NULL CHECK (type IN ('ROH', 'HALB', 'FERT', 'VERP')),
    uom text NOT NULL DEFAULT 'EA'
);

-- Per-plant planning (MRP 1–4 fields you care about)
CREATE TABLE IF NOT EXISTS mrp.material_plant (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE RESTRICT,
    plant_id uuid NOT NULL REFERENCES mrp.plants(id) ON DELETE RESTRICT,
    -- MRP1
    mrp_type text NOT NULL CHECK (mrp_type IN ('PD', 'VB', 'TIMEPHASED')),
    lot_size_proc text NOT NULL CHECK (lot_size_proc IN ('LFL', 'FIXED', 'PERIODIC_WEEK')),
    min_lot mrp.qty DEFAULT 0,
    max_lot mrp.qty DEFAULT 0,
    multiple_of mrp.qty DEFAULT 0,
    rounding mrp.qty DEFAULT 0,
    -- MRP2
    procurement_type text NOT NULL CHECK (procurement_type IN ('E', 'F', 'X')),
    special_proc text,
    inhouse_days int NOT NULL DEFAULT 0,
    gr_days int NOT NULL DEFAULT 0,
    purch_proc_days int NOT NULL DEFAULT 0,
    -- MRP3
    strategy text NOT NULL CHECK (strategy IN ('MTS40', 'MTO20')),
    cons_mode text NOT NULL CHECK (cons_mode IN ('BACKWARD_FORWARD')),
    cons_back_days int NOT NULL DEFAULT 5,
    cons_fwd_days int NOT NULL DEFAULT 2,
    time_fence_days int NOT NULL DEFAULT 0,
    firming_type text DEFAULT 'NONE',
    safety_stock mrp.qty DEFAULT 0,
    coverage_days int DEFAULT 0,
    -- MRP4-ish
    primary_prod_version text,
    UNIQUE(material_id, plant_id)
);

-- BOMs
CREATE TABLE IF NOT EXISTS mrp.bom_headers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE RESTRICT,
    plant_id uuid NOT NULL REFERENCES mrp.plants(id) ON DELETE RESTRICT,
    usage int NOT NULL DEFAULT 1,
    -- 1=Production
    base_qty mrp.qty NOT NULL CHECK (base_qty > 0),
    status text NOT NULL DEFAULT 'RELEASED',
    valid_from date NOT NULL DEFAULT CURRENT_DATE,
    valid_to date,
    UNIQUE(material_id, plant_id, usage)
);

CREATE TABLE IF NOT EXISTS mrp.bom_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    header_id uuid NOT NULL REFERENCES mrp.bom_headers(id) ON DELETE CASCADE,
    component_material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE RESTRICT,
    qty_per mrp.qty NOT NULL CHECK (qty_per > 0),
    scrap_pct mrp.pct DEFAULT 0,
    is_phantom boolean NOT NULL DEFAULT false,
    is_bulk boolean NOT NULL DEFAULT false,
    op_offset_days int NOT NULL DEFAULT 0,
    issue_sl text,
    UNIQUE(header_id, component_material_id)
);

-- Routings (simplified)
CREATE TABLE IF NOT EXISTS mrp.routings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE RESTRICT,
    plant_id uuid NOT NULL REFERENCES mrp.plants(id) ON DELETE RESTRICT,
    total_lead_time_days int NOT NULL DEFAULT 0,
    float_before_days int NOT NULL DEFAULT 0,
    float_after_days int NOT NULL DEFAULT 0,
    UNIQUE(material_id, plant_id)
);

-- On-hand (unrestricted)
CREATE TABLE IF NOT EXISTS mrp.stocks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE RESTRICT,
    plant_id uuid NOT NULL REFERENCES mrp.plants(id) ON DELETE RESTRICT,
    quantity mrp.qty NOT NULL DEFAULT 0,
    UNIQUE(material_id, plant_id)
);

-- Vendors & Sources
CREATE TABLE IF NOT EXISTS mrp.vendors (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text UNIQUE NOT NULL,
    name text NOT NULL
);

CREATE TABLE IF NOT EXISTS mrp.sources (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id uuid NOT NULL REFERENCES mrp.materials(id) ON DELETE CASCADE,
    vendor_id uuid NOT NULL REFERENCES mrp.vendors(id) ON DELETE RESTRICT,
    planned_delivery_days int NOT NULL DEFAULT 0,
    min_order_qty mrp.qty DEFAULT 0,
    lot_multiple mrp.qty DEFAULT 0,
    is_active boolean NOT NULL DEFAULT true
);