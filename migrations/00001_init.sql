-- +goose Up
-- +goose StatementBegin

CREATE TABLE products (
    "id"                varchar(80)     NOT NULL UNIQUE         CHECK ("id" <> ''),
    "slug"              varchar(32)     NOT NULL UNIQUE         CHECK ("slug" <> ''),
    "stock"             integer         NOT NULL DEFAULT 10000  CHECK ("stock" >= 0),
    "hidden"            boolean         NOT NULL DEFAULT false,
    "badge_text"        varchar(32)     NULL DEFAULT NULL       CHECK ("badge_text" <> ''),
    "badge_icon"        varchar(32)     NULL DEFAULT NULL       CHECK ("badge_icon" <> ''),
    "short"             varchar(512)    NOT NULL                CHECK ("short" <> ''),
    "products"          varchar(32)[]   NOT NULL DEFAULT '{}',
    "position"          smallint        NOT NULL DEFAULT 1000   CHECK ("position" > 0),

    "created_at"        timestamptz     NOT NULL DEFAULT now(),
    "updated_at"        timestamptz     NOT NULL DEFAULT now()
);

CREATE TABLE publishers (
    "id"                varchar(16)     NOT NULL UNIQUE         CHECK ("id" <> ''),
    "email"             varchar(128)    NOT NULL UNIQUE         CHECK ("email" <> ''),

    "name"              varchar(40)     NOT NULL                CHECK ("name" <> ''),
    "short"             varchar(140)    NOT NULL                CHECK ("short" <> ''),

    "links"             jsonb           NOT NULL DEFAULT '{}',
    "about"             text            NULL DEFAULT NULL       CHECK ("about" <> ''),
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
    "author"            varchar(16)     NOT NULL REFERENCES publishers(id) ON DELETE CASCADE,
    "short"             varchar(140)    NOT NULL                CHECK ("short" <> ''),
    "desc"              text            NOT NULL                CHECK ("desc" <> ''),

    "coauthor"          varchar(16)     NULL DEFAULT NULL REFERENCES publishers(id) ON DELETE SET NULL,
    "badge_text"        varchar(32)     NULL DEFAULT NULL       CHECK ("badge_text" <> ''),
    "badge_icon"        varchar(32)     NULL DEFAULT NULL       CHECK ("badge_icon" <> ''),
    "download"          varchar(512)    NULL DEFAULT NULL       CHECK ("download" <> ''),
    "icon"              varchar(32)     NULL DEFAULT NULL       CHECK ("icon" <> ''),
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

-- +goose StatementEnd
