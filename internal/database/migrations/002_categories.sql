CREATE TABLE categories (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR NOT NULL UNIQUE,
    slug       VARCHAR NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
