-- Plant
INSERT INTO
    mrp.plants(code, name, timezone)
VALUES
    ('P100', 'Main Plant', 'Europe/London') ON CONFLICT (code) DO NOTHING;

-- Materials
INSERT INTO
    mrp.materials(code, description, type, uom)
VALUES
    (
        'DRINK-100',
        'Soda 330ml - FG',
        'FERT',
        'EA'
    ),
    (
        'SYRUP-BASE',
        'Syrup base - HALB',
        'HALB',
        'L'
    ),
    (
        'BOTTLE-GLASS',
        'Glass bottle 330ml - ROH',
        'ROH',
        'EA'
    ),
    (
        'CAP-PLASTIC',
        'Plastic cap - ROH',
        'ROH',
        'EA'
    ),
    (
        'LABEL-STD',
        'Standard label - ROH',
        'ROH',
        'EA'
    ) ON CONFLICT (code) DO NOTHING;

-- Material/Plant settings (strategy 40 MTS)
INSERT INTO
    mrp.material_plant(
        material_id,
        plant_id,
        mrp_type,
        lot_size_proc,
        procurement_type,
        inhouse_days,
        gr_days,
        purch_proc_days,
        strategy,
        cons_mode,
        cons_back_days,
        cons_fwd_days,
        safety_stock
    )
SELECT
    m.id,
    (
        SELECT
            id
        FROM
            mrp.plants
        WHERE
            code = 'P100'
    ),
    'PD',
    'LFL',
    CASE
        m.code
        WHEN 'DRINK-100' THEN 'E'
        WHEN 'SYRUP-BASE' THEN 'E'
        ELSE 'F'
    END,
    3,
    1,
    1,
    'MTS40',
    'BACKWARD_FORWARD',
    5,
    2,
    10
FROM
    mrp.materials m ON CONFLICT (material_id, plant_id) DO NOTHING;

-- BOM header (usage 1 = production)
INSERT INTO
    mrp.bom_headers(material_id, plant_id, usage, base_qty, status)
SELECT
    m.id,
    (
        SELECT
            id
        FROM
            mrp.plants
        WHERE
            code = 'P100'
    ),
    1,
    1,
    'RELEASED'
FROM
    mrp.materials m
WHERE
    m.code = 'DRINK-100' ON CONFLICT DO NOTHING;

-- BOM items (use a local CTE just for this INSERT)
WITH hdr AS (
    SELECT
        h.id
    FROM
        mrp.bom_headers h
        JOIN mrp.materials m ON m.id = h.material_id
    WHERE
        m.code = 'DRINK-100'
        AND h.plant_id = (
            SELECT
                id
            FROM
                mrp.plants
            WHERE
                code = 'P100'
        )
)
INSERT INTO
    mrp.bom_items(
        header_id,
        component_material_id,
        qty_per,
        scrap_pct,
        is_phantom,
        is_bulk,
        op_offset_days
    )
SELECT
    h.id,
    m.id,
    CASE
        m.code
        WHEN 'BOTTLE-GLASS' THEN 1
        WHEN 'CAP-PLASTIC' THEN 1
        WHEN 'LABEL-STD' THEN 1
        WHEN 'SYRUP-BASE' THEN 1.2
    END,
    0.00,
    false,
    false,
    1
FROM
    hdr h
    CROSS JOIN mrp.materials m
WHERE
    m.code IN (
        'BOTTLE-GLASS',
        'CAP-PLASTIC',
        'LABEL-STD',
        'SYRUP-BASE'
    ) ON CONFLICT DO NOTHING;

-- Routing (FG = 3d total)
INSERT INTO
    mrp.routings(
        material_id,
        plant_id,
        total_lead_time_days,
        float_before_days,
        float_after_days
    )
SELECT
    m.id,
    (
        SELECT
            id
        FROM
            mrp.plants
        WHERE
            code = 'P100'
    ),
    3,
    0,
    1
FROM
    mrp.materials m
WHERE
    m.code = 'DRINK-100' ON CONFLICT DO NOTHING;

-- Opening stocks
INSERT INTO
    mrp.stocks(material_id, plant_id, quantity)
SELECT
    m.id,
    (
        SELECT
            id
        FROM
            mrp.plants
        WHERE
            code = 'P100'
    ),
    CASE
        m.code
        WHEN 'DRINK-100' THEN 20
        WHEN 'BOTTLE-GLASS' THEN 30
        WHEN 'CAP-PLASTIC' THEN 20
        WHEN 'LABEL-STD' THEN 10
        ELSE 0
    END
FROM
    mrp.materials m ON CONFLICT (material_id, plant_id) DO
UPDATE
SET
    quantity = EXCLUDED.quantity;

-- PIRs (100 each week for next 3 Mondays)
INSERT INTO
    mrp.pir(
        material_id,
        plant_id,
        date,
        quantity,
        version,
        is_released
    )
SELECT
    m.id,
    (
        SELECT
            id
        FROM
            mrp.plants
        WHERE
            code = 'P100'
    ),
    (date_trunc('week', CURRENT_DATE) :: date) + i * 7,
    100,
    'V1',
    true
FROM
    mrp.materials m,
    generate_series(0, 2) i
WHERE
    m.code = 'DRINK-100';

-- One sales order (60 this week Friday)
WITH so AS (
    INSERT INTO
        mrp.sales_orders(so_number, plant_id)
    SELECT
        'SO-1001',
        (
            SELECT
                id
            FROM
                mrp.plants
            WHERE
                code = 'P100'
        ) RETURNING id,
        plant_id
)
INSERT INTO
    mrp.sales_order_items(so_id, material_id, req_date, quantity)
SELECT
    s.id,
    m.id,
    (date_trunc('week', CURRENT_DATE) :: date + 4),
    60
FROM
    so s
    JOIN mrp.materials m ON m.code = 'DRINK-100';