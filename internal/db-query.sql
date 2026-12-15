-- Baja Verde: Restaurant QR Order Portal (PostgreSQL) -- v2
-- Users are separate from restaurants. A user creates a restaurant and automatically becomes its admin.
-- Admins can add other users (or invite them by email) with roles: manager, chef, waiter, cashier.
-- Requires PostgreSQL 13+. On older versions: CREATE EXTENSION IF NOT EXISTS pgcrypto;

BEGIN;

-- ========== ENUMS ==========
CREATE TYPE member_role       AS ENUM ('admin', 'manager', 'chef', 'waiter', 'cashier');
CREATE TYPE member_status     AS ENUM ('active', 'suspended');
CREATE TYPE invitation_status AS ENUM ('pending', 'accepted', 'revoked', 'expired');
CREATE TYPE order_status      AS ENUM ('pending', 'preparing', 'ready', 'served', 'cancelled');

-- ========== USERS (login accounts) ==========
CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          VARCHAR(120) NOT NULL,
    email         VARCHAR(255) NOT NULL,
    phone         VARCHAR(30),
    password_hash TEXT         NOT NULL,
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
-- Case-insensitive unique email without needing the citext extension
CREATE UNIQUE INDEX uq_users_email_lower ON users (LOWER(email));

-- ========== RESTAURANTS (tenants) ==========
CREATE TABLE restaurants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_by      UUID         NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    name            VARCHAR(120) NOT NULL,
    slug            VARCHAR(80)  NOT NULL UNIQUE,
    phone           VARCHAR(30),
    address         TEXT,
    timezone        VARCHAR(64)  NOT NULL DEFAULT 'Asia/Kolkata',
    currency        CHAR(3)      NOT NULL DEFAULT 'INR',
    tax_rate_bps    INT          NOT NULL DEFAULT 500 CHECK (tax_rate_bps BETWEEN 0 AND 10000),
    onboarding_step VARCHAR(32)  NOT NULL DEFAULT 'profile'
                    CHECK (onboarding_step IN ('profile', 'tables', 'menu', 'completed')),
    is_published    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT slug_format    CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT currency_upper CHECK (currency = UPPER(currency))
);
CREATE INDEX idx_restaurants_created_by ON restaurants (created_by);

-- ========== RESTAURANT MEMBERS (user <-> restaurant, with role) ==========
-- One row per user per restaurant. A user can belong to many restaurants with different roles.
CREATE TABLE restaurant_members (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id UUID          NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    user_id       UUID          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role          member_role   NOT NULL,
    status        member_status NOT NULL DEFAULT 'active',
    added_by      UUID          REFERENCES users(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    UNIQUE (restaurant_id, user_id)
);
CREATE INDEX idx_members_user ON restaurant_members (user_id);

-- ========== INVITATIONS (add someone who has no account yet, or confirm before they join) ==========
CREATE TABLE restaurant_invitations (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id UUID              NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    email         VARCHAR(255)      NOT NULL,
    role          member_role       NOT NULL,
    token_hash    TEXT              NOT NULL UNIQUE,      -- store a hash, never the raw token
    status        invitation_status NOT NULL DEFAULT 'pending',
    invited_by    UUID              NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at    TIMESTAMPTZ       NOT NULL DEFAULT NOW() + INTERVAL '7 days',
    created_at    TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    accepted_at   TIMESTAMPTZ
);
-- Only one pending invite per email per restaurant
CREATE UNIQUE INDEX uq_pending_invite
    ON restaurant_invitations (restaurant_id, LOWER(email)) WHERE status = 'pending';

-- ========== AUTOMATION: creator becomes admin ==========
CREATE FUNCTION add_creator_as_admin() RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO restaurant_members (restaurant_id, user_id, role, status, added_by)
    VALUES (NEW.id, NEW.created_by, 'admin', 'active', NEW.created_by);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_restaurant_creator_admin
AFTER INSERT ON restaurants
FOR EACH ROW EXECUTE FUNCTION add_creator_as_admin();

-- ========== SAFETY: a restaurant can never be left without an active admin ==========
CREATE FUNCTION protect_last_admin() RETURNS TRIGGER AS $$
BEGIN
    IF OLD.role = 'admin' AND OLD.status = 'active'
       AND (TG_OP = 'DELETE' OR NEW.role <> 'admin' OR NEW.status <> 'active') THEN
        -- Allow when the whole restaurant is being deleted (cascade)
        IF NOT EXISTS (SELECT 1 FROM restaurants WHERE id = OLD.restaurant_id) THEN
            RETURN COALESCE(NEW, OLD);
        END IF;
        IF NOT EXISTS (
            SELECT 1 FROM restaurant_members
            WHERE restaurant_id = OLD.restaurant_id
              AND role = 'admin' AND status = 'active' AND id <> OLD.id
        ) THEN
            RAISE EXCEPTION 'Restaurant must keep at least one active admin';
        END IF;
    END IF;
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_protect_last_admin
BEFORE UPDATE OR DELETE ON restaurant_members
FOR EACH ROW EXECUTE FUNCTION protect_last_admin();

-- ========== CATEGORIES ==========
CREATE TABLE categories (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id UUID        NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    name          VARCHAR(60) NOT NULL,
    sort_order    INT         NOT NULL DEFAULT 0,
    UNIQUE (restaurant_id, name)
);
CREATE INDEX idx_categories_restaurant ON categories (restaurant_id, sort_order);

-- ========== DISHES ==========
CREATE TABLE dishes (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id UUID         NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    category_id   UUID         REFERENCES categories(id) ON DELETE SET NULL,
    name          VARCHAR(120) NOT NULL,
    description   TEXT,
    price_cents   INT          NOT NULL CHECK (price_cents >= 0),
    image_url     TEXT,
    dietary_tags  TEXT[]       NOT NULL DEFAULT '{}',
    is_available  BOOLEAN      NOT NULL DEFAULT TRUE,
    created_by    UUID         REFERENCES users(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_dishes_restaurant_category ON dishes (restaurant_id, category_id);
CREATE INDEX idx_dishes_available ON dishes (restaurant_id) WHERE is_available;
CREATE INDEX idx_dishes_tags ON dishes USING GIN (dietary_tags);

-- ========== TABLES (dining tables + QR) ==========
CREATE TABLE tables (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id UUID        NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    table_number  VARCHAR(20) NOT NULL,
    qr_token      VARCHAR(64) NOT NULL UNIQUE,
    UNIQUE (restaurant_id, table_number)
);

-- ========== ORDERS ==========
CREATE TABLE orders (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id  UUID         NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    table_id       UUID         NOT NULL REFERENCES tables(id) ON DELETE RESTRICT,
    ticket_number  INT          NOT NULL,   -- per-restaurant ticket shown on confirmation (assigned by the API)
    status         order_status NOT NULL DEFAULT 'pending',
    subtotal_cents INT          NOT NULL CHECK (subtotal_cents >= 0),
    tax_cents      INT          NOT NULL CHECK (tax_cents >= 0),
    total_cents    INT          NOT NULL CHECK (total_cents >= 0),
    notes          TEXT,
    status_updated_by UUID      REFERENCES users(id) ON DELETE SET NULL,  -- staff who last moved the order
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (restaurant_id, ticket_number),
    CONSTRAINT total_matches CHECK (total_cents = subtotal_cents + tax_cents)
);
CREATE INDEX idx_orders_restaurant_status ON orders (restaurant_id, status, created_at DESC);
CREATE INDEX idx_orders_table ON orders (table_id);

-- ========== ORDER ITEMS (name + price are snapshots) ==========
CREATE TABLE order_items (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id           UUID         NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    dish_id            UUID         REFERENCES dishes(id) ON DELETE SET NULL,
    dish_name_snapshot VARCHAR(120) NOT NULL,
    unit_price_cents   INT          NOT NULL CHECK (unit_price_cents >= 0),
    quantity           INT          NOT NULL CHECK (quantity > 0)
);
CREATE INDEX idx_order_items_order ON order_items (order_id);

COMMIT;