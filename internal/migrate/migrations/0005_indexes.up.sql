-- Frequent lookups
CREATE INDEX IF NOT EXISTS idx_matplant_material ON mrp.material_plant(material_id);

CREATE INDEX IF NOT EXISTS idx_matplant_plant ON mrp.material_plant(plant_id);

CREATE INDEX IF NOT EXISTS idx_pir_mat_plant_date ON mrp.pir(material_id, plant_id, date);

CREATE INDEX IF NOT EXISTS idx_soi_mat_date ON mrp.sales_order_items(material_id, req_date);

CREATE INDEX IF NOT EXISTS idx_stocks_mat_plant ON mrp.stocks(material_id, plant_id);

CREATE INDEX IF NOT EXISTS idx_proposals_by_date ON mrp.proposals(material_id, plant_id, finish_date);

CREATE INDEX IF NOT EXISTS idx_proposals_type ON mrp.proposals(type);

CREATE INDEX IF NOT EXISTS idx_proposals_pegging ON mrp.proposals USING GIN (pegged_json jsonb_path_ops);

CREATE INDEX IF NOT EXISTS idx_depreq_mat_date ON mrp.dep_requirements(component_material_id, required_date);