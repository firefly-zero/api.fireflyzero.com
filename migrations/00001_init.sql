-- +goose Up
-- +goose StatementBegin

CREATE TYPE visibility AS ENUM (
    'hidden',   -- Not shown in the catalog at all.
    'unlisted', -- Can only be viewed in catalog using a direct link.
    'public'    -- Can be viewed by anyone.
);

CREATE TYPE moderation AS ENUM (
    'pending',  -- Waiting for moderator's review.
    'blocked',  -- Moderator rejected the item.
    'approved'  -- Moderator approved the item.
);

CREATE TABLE products (
    -- The product ID in Stripe.
    "id"                varchar(80)     NOT NULL UNIQUE         CHECK ("id" <> ''),
    -- Human-readable (but not visible in UI) unique ID of the product.
    --
    -- Used to detect `donations` and to reference products in bundles.
    "slug"              varchar(32)     NOT NULL UNIQUE         CHECK ("slug" <> ''),
    -- How many units of the product are available in stock.
    --
    -- If zero, the product is marked as "out of stock" and cannot be purchased.
    "stock"             integer         NOT NULL DEFAULT 10000  CHECK ("stock" >= 0),
    -- If true, the item cannot be purchased on its own but can be part of a bundle.
    "hidden"            boolean         NOT NULL DEFAULT false,
    -- Short message to display as a badge next to the item in the UI.
    --
    -- Usually something like "limited edition" or "early bird".
    "badge_text"        varchar(32)     NULL DEFAULT NULL       CHECK ("badge_text" <> ''),
    -- FontAwesome icon to display with the badge.
    "badge_icon"        varchar(32)     NULL DEFAULT NULL       CHECK ("badge_icon" <> ''),
    -- List of product slugs of items in a bundle.
    --
    -- A single slug can appear several times.
    -- The products will be shown in the order as they are defined in the list.
    "products"          varchar(32)[]   NOT NULL DEFAULT '{}',
    -- Product position in the list of products.
    "position"          smallint        NOT NULL DEFAULT 1000   CHECK ("position" > 0),

    "created_at"        timestamptz     NOT NULL DEFAULT now(),
    "updated_at"        timestamptz     NOT NULL DEFAULT now()
);

CREATE TABLE publishers (
    "id"                varchar(16)     NOT NULL UNIQUE         CHECK ("id" <> ''),
    "email"             varchar(128)    NOT NULL UNIQUE         CHECK ("email" <> ''),

    "name"              varchar(40)     NOT NULL                CHECK ("name" <> ''),
    "short"             varchar(140)    NOT NULL                CHECK ("short" <> ''),
    "visibility"        visibility      NOT NULL DEFAULT 'public',
    "moderation"        moderation      NOT NULL DEFAULT 'pending',
    "links"             jsonb           NOT NULL,

    "details"           text            NULL DEFAULT NULL       CHECK ("details" <> ''),
    "pronouns"          varchar(17)     NULL DEFAULT NULL       CHECK ("pronouns" <> ''),

    "created_at"        timestamptz     NOT NULL DEFAULT now(),
    "updated_at"        timestamptz     NOT NULL DEFAULT now()
);

CREATE TABLE categories (
    "id"                smallint        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "group"             varchar(32)     NOT NULL                CHECK ("group" <> ''),
    "slug"              varchar(32)     NOT NULL                CHECK ("slug" <> ''),
    "name"              varchar(64)     NOT NULL                CHECK ("name" <> ''),
    "icon"              varchar(32)     NULL DEFAULT NULL       CHECK ("icon" <> ''),

    UNIQUE ("group", "slug")
);

CREATE TABLE apps (
    "id"                varchar(33)     NOT NULL UNIQUE         CHECK ("id" <> ''),
    "name"              varchar(40)     NOT NULL                CHECK ("name" <> ''),
    "publisher"         varchar(16)     NOT NULL REFERENCES publishers(id) ON DELETE CASCADE,
    "short"             varchar(140)    NOT NULL                CHECK ("short" <> ''),
    "details"           text            NOT NULL                CHECK ("details" <> ''),

    -- Binary mask for the number of supported players.
    "players"           smallint        NOT NULL DEFAULT 1,
    "visibility"        visibility      NOT NULL DEFAULT 'public',
    "moderation"        moderation      NOT NULL DEFAULT 'pending',

    "copublisher"       varchar(16)     NULL DEFAULT NULL REFERENCES publishers(id) ON DELETE SET NULL,
    "badge_text"        varchar(32)     NULL DEFAULT NULL       CHECK ("badge_text" <> ''),
    "badge_icon"        varchar(32)     NULL DEFAULT NULL       CHECK ("badge_icon" <> ''),
    "download"          varchar(512)    NULL DEFAULT NULL       CHECK ("download" <> ''),
    "icon"              varchar(32)     NULL DEFAULT NULL       CHECK ("icon" <> ''),
    "warning"           varchar(140)    NULL DEFAULT NULL       CHECK ("warning" <> ''),
    "links"             jsonb           NOT NULL DEFAULT '{}',

    "created_at"        timestamptz     NOT NULL DEFAULT now(),
    "updated_at"        timestamptz     NOT NULL DEFAULT now()
);

CREATE TABLE app_categories (
    "app"               varchar(33)     NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    "category"          smallint        NOT NULL REFERENCES categories(id) ON DELETE CASCADE,

    UNIQUE ("app", "category")
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE app_categories;
DROP TABLE apps;
DROP TABLE categories;
DROP TABLE publishers;
DROP TABLE products;

DROP TYPE moderation;
DROP TYPE visibility;

-- +goose StatementEnd
