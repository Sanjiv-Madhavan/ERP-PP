-- Schema + extensions + helper domains/enums
CREATE SCHEMA IF NOT EXISTS mrp;

-- UUID generation
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Useful for JSONB GIN (optional but handy)
CREATE EXTENSION IF NOT EXISTS btree_gin;

CREATE EXTENSION IF NOT EXISTS citext;

-- Domains: reusable types with validation
CREATE DOMAIN mrp.qty AS numeric(18, 3) CHECK (VALUE >= 0);

CREATE DOMAIN mrp.pct AS numeric(6, 5) CHECK (
    VALUE >= 0
    AND VALUE < 1
);

-- Enums (small, stable sets)
DO $$
BEGIN
    CREATE TYPE mrp.proposal_type AS ENUM ('PLANNED_ORDER', 'PURCHASE_REQ', 'STO_REQ');
EXCEPTION
    WHEN duplicate_object THEN NULL;
END
$$;


-- Roles & Users (auth basics)
CREATE TABLE IF NOT EXISTS mrp.users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email citext UNIQUE NOT NULL,
    password_hash text NOT NULL,
    full_name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS mrp.roles (name text PRIMARY KEY);

INSERT INTO
    mrp.roles(name)
VALUES
    ('admin'),
('planner'),
('buyer'),
('viewer') ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS mrp.user_roles (
    user_id uuid REFERENCES mrp.users(id) ON DELETE CASCADE,
    role_name text REFERENCES mrp.roles(name) ON DELETE RESTRICT,
    PRIMARY KEY(user_id, role_name)
);

-- Refresh-token sessions (revocable)
CREATE TABLE IF NOT EXISTS mrp.sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES mrp.users(id) ON DELETE CASCADE,
    refresh_token_hash text NOT NULL,
    user_agent text,
    ip inet,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);