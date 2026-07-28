CREATE TABLE products (
    id               BIGSERIAL PRIMARY KEY,
    category_id      BIGINT REFERENCES categories(id),
    name             VARCHAR NOT NULL,
    slug             VARCHAR NOT NULL UNIQUE,
    description      TEXT,
    price            BIGINT NOT NULL,
    discount_percent INT NOT NULL DEFAULT 0 CHECK (discount_percent BETWEEN 0 AND 90),
    image_url        VARCHAR,
    is_active        BOOLEAN NOT NULL DEFAULT true,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
