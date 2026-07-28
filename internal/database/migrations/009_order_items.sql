CREATE TABLE order_items (
    id           BIGSERIAL PRIMARY KEY,
    order_id     BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    variant_id   BIGINT REFERENCES product_variants(id) ON DELETE SET NULL,
    product_name VARCHAR NOT NULL,
    size         VARCHAR NOT NULL,
    color_name   VARCHAR NOT NULL,
    color_hex    CHAR(7) NOT NULL,
    quantity     INT NOT NULL,
    price        BIGINT NOT NULL
);
