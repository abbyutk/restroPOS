-- Baja Verde: Restaurant QR Order Portal (MySQL 8.0.16+) -- v3 (no triggers)
-- Users are separate from restaurants. A user creates a restaurant and becomes its admin.
-- All business rules (creator = admin, last-admin protection) live in application code, not in the database.
-- Admins can add other users (or invite them by email) with roles: manager, chef, waiter, cashier.
--
-- Notes:
--   * Needs MySQL 8.0.16+ (expression defaults, enforced CHECK constraints). IDs are UUID strings (CHAR(36)).
--   * DDL auto-commits in MySQL, so there is no BEGIN/COMMIT wrapper; run the file top to bottom.
--   * Store and compare all DATETIME values in UTC (convert to the restaurant timezone in the app).

SET NAMES utf8mb4;

-- ========== USERS (login accounts) ==========
-- Default collation is case-insensitive, so UNIQUE(email) is case-insensitive too.
CREATE TABLE users (
    id            CHAR(36)     NOT NULL DEFAULT (UUID()),
    name          VARCHAR(120) NOT NULL,
    email         VARCHAR(255) NOT NULL,
    phone         VARCHAR(30)  NULL,
    password_hash TEXT         NOT NULL,
    is_active     TINYINT(1)   NOT NULL DEFAULT 1,
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ========== RESTAURANTS (tenants) ==========
CREATE TABLE restaurants (
    id              CHAR(36)     NOT NULL DEFAULT (UUID()),
    created_by      CHAR(36)     NOT NULL,
    name            VARCHAR(120) NOT NULL,
    slug            VARCHAR(80)  NOT NULL,
    phone           VARCHAR(30)  NULL,
    address         TEXT         NULL,
    timezone        VARCHAR(64)  NOT NULL DEFAULT 'Asia/Kolkata',
    currency        CHAR(3)      NOT NULL DEFAULT 'INR',
    tax_rate_bps    INT          NOT NULL DEFAULT 500,
    onboarding_step VARCHAR(32)  NOT NULL DEFAULT 'profile',
    is_published    TINYINT(1)   NOT NULL DEFAULT 0,
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_restaurants_slug (slug),
    KEY idx_restaurants_created_by (created_by),
    CONSTRAINT fk_restaurants_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT chk_tax_rate        CHECK (tax_rate_bps BETWEEN 0 AND 10000),
    CONSTRAINT chk_onboarding_step CHECK (onboarding_step IN ('profile', 'tables', 'menu', 'completed')),
    CONSTRAINT chk_slug_format     CHECK (REGEXP_LIKE(slug, '^[a-z0-9]+(-[a-z0-9]+)*$', 'c')),
    CONSTRAINT chk_currency_upper  CHECK (REGEXP_LIKE(currency, '^[A-Z]{3}$', 'c'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ========== RESTAURANT MEMBERS (user <-> restaurant, with role) ==========
-- One row per user per restaurant. A user can belong to many restaurants with different roles.
-- user_id uses RESTRICT so a user with memberships can't be hard-deleted; deactivate (is_active = 0) instead.
CREATE TABLE restaurant_members (
    id            CHAR(36)   NOT NULL DEFAULT (UUID()),
    restaurant_id CHAR(36)   NOT NULL,
    user_id       CHAR(36)   NOT NULL,
    role          ENUM('admin', 'manager', 'chef', 'waiter', 'cashier') NOT NULL,
    status        ENUM('active', 'suspended') NOT NULL DEFAULT 'active',
    added_by      CHAR(36)   NULL,
    created_at    DATETIME   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_member (restaurant_id, user_id),
    KEY idx_members_user (user_id),
    CONSTRAINT fk_members_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE CASCADE,
    CONSTRAINT fk_members_user       FOREIGN KEY (user_id)       REFERENCES users(id)       ON DELETE RESTRICT,
    CONSTRAINT fk_members_added_by   FOREIGN KEY (added_by)      REFERENCES users(id)       ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ========== INVITATIONS (add someone who has no account yet) ==========
CREATE TABLE restaurant_invitations (
    id            CHAR(36)     NOT NULL DEFAULT (UUID()),
    restaurant_id CHAR(36)     NOT NULL,
    email         VARCHAR(255) NOT NULL,
    role          ENUM('admin', 'manager', 'chef', 'waiter', 'cashier') NOT NULL,
    token_hash    CHAR(64)     NOT NULL,   -- SHA-256 hex of the invite token; never store the raw token
    status        ENUM('pending', 'accepted', 'revoked', 'expired') NOT NULL DEFAULT 'pending',
    invited_by    CHAR(36)     NOT NULL,
    expires_at    DATETIME     NOT NULL DEFAULT (NOW() + INTERVAL 7 DAY),
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    accepted_at   DATETIME     NULL,
    -- Emulates a partial unique index: 1 when pending, NULL otherwise (NULLs never collide)
    pending_flag  TINYINT GENERATED ALWAYS AS (IF(status = 'pending', 1, NULL)) STORED,
    PRIMARY KEY (id),
    UNIQUE KEY uq_invite_token (token_hash),
    UNIQUE KEY uq_pending_invite (restaurant_id, email, pending_flag),
    CONSTRAINT fk_invites_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE CASCADE,
    CONSTRAINT fk_invites_inviter    FOREIGN KEY (invited_by)    REFERENCES users(id)       ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ========== CATEGORIES ==========
CREATE TABLE categories (
    id            CHAR(36)    NOT NULL DEFAULT (UUID()),
    restaurant_id CHAR(36)    NOT NULL,
    name          VARCHAR(60) NOT NULL,
    sort_order    INT         NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE KEY uq_category_name (restaurant_id, name),
    KEY idx_categories_restaurant (restaurant_id, sort_order),
    CONSTRAINT fk_categories_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ========== DISHES ==========
-- dietary_tags is a JSON array, e.g. ["GF", "Vegan", "Spicy"]. Filter with: JSON_CONTAINS(dietary_tags, '"Vegan"')
CREATE TABLE dishes (
    id            CHAR(36)     NOT NULL DEFAULT (UUID()),
    restaurant_id CHAR(36)     NOT NULL,
    category_id   CHAR(36)     NULL,
    name          VARCHAR(120) NOT NULL,
    description   TEXT         NULL,
    price_cents   INT          NOT NULL,
    image_url     TEXT         NULL,
    dietary_tags  JSON         NOT NULL DEFAULT (JSON_ARRAY()),
    is_available  TINYINT(1)   NOT NULL DEFAULT 1,
    created_by    CHAR(36)     NULL,
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_dishes_restaurant_category (restaurant_id, category_id),
    KEY idx_dishes_available (restaurant_id, is_available),
    CONSTRAINT fk_dishes_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE CASCADE,
    CONSTRAINT fk_dishes_category   FOREIGN KEY (category_id)   REFERENCES categories(id)  ON DELETE SET NULL,
    CONSTRAINT fk_dishes_creator    FOREIGN KEY (created_by)    REFERENCES users(id)       ON DELETE SET NULL,
    CONSTRAINT chk_dish_price CHECK (price_cents >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ========== TABLES (dining tables + QR) ==========
CREATE TABLE `tables` (
    id            CHAR(36)    NOT NULL DEFAULT (UUID()),
    restaurant_id CHAR(36)    NOT NULL,
    table_number  VARCHAR(20) NOT NULL,
    qr_token      VARCHAR(64) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_qr_token (qr_token),
    UNIQUE KEY uq_table_number (restaurant_id, table_number),
    CONSTRAINT fk_tables_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ========== ORDERS ==========
CREATE TABLE orders (
    id                CHAR(36)   NOT NULL DEFAULT (UUID()),
    restaurant_id     CHAR(36)   NOT NULL,
    table_id          CHAR(36)   NOT NULL,
    ticket_number     INT        NOT NULL,   -- per-restaurant ticket shown on confirmation (assigned by the API)
    status            ENUM('pending', 'preparing', 'ready', 'served', 'cancelled') NOT NULL DEFAULT 'pending',
    subtotal_cents    INT        NOT NULL,
    tax_cents         INT        NOT NULL,
    total_cents       INT        NOT NULL,
    notes             TEXT       NULL,
    status_updated_by CHAR(36)   NULL,       -- staff who last moved the order
    created_at        DATETIME   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        DATETIME   NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_ticket (restaurant_id, ticket_number),
    KEY idx_orders_restaurant_status (restaurant_id, status, created_at),
    KEY idx_orders_table (table_id),
    CONSTRAINT fk_orders_restaurant FOREIGN KEY (restaurant_id)     REFERENCES restaurants(id) ON DELETE CASCADE,
    CONSTRAINT fk_orders_table      FOREIGN KEY (table_id)          REFERENCES `tables`(id)    ON DELETE RESTRICT,
    CONSTRAINT fk_orders_updater    FOREIGN KEY (status_updated_by) REFERENCES users(id)       ON DELETE SET NULL,
    CONSTRAINT chk_order_amounts  CHECK (subtotal_cents >= 0 AND tax_cents >= 0 AND total_cents >= 0),
    CONSTRAINT chk_total_matches  CHECK (total_cents = subtotal_cents + tax_cents)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ========== ORDER ITEMS (name + price are snapshots) ==========
CREATE TABLE order_items (
    id                 CHAR(36)     NOT NULL DEFAULT (UUID()),
    order_id           CHAR(36)     NOT NULL,
    dish_id            CHAR(36)     NULL,
    dish_name_snapshot VARCHAR(120) NOT NULL,
    unit_price_cents   INT          NOT NULL,
    quantity           INT          NOT NULL,
    PRIMARY KEY (id),
    KEY idx_order_items_order (order_id),
    CONSTRAINT fk_items_order FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
    CONSTRAINT fk_items_dish  FOREIGN KEY (dish_id)  REFERENCES dishes(id) ON DELETE SET NULL,
    CONSTRAINT chk_item_price CHECK (unit_price_cents >= 0),
    CONSTRAINT chk_item_qty   CHECK (quantity > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;