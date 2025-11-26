CREATE TABLE products (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, 
    name  VARCHAR(200) NOT NULL , 
    created_at timestamp without time zone,
    updated_at timestamp without time zone
);

CREATE TABLE stocks (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, 
    name  VARCHAR(200) NOT NULL , 
    created_at timestamp without time zone,
    updated_at timestamp without time zone
);

CREATE TABLE stock_products (
    stock_id   BIGINT NOT NULL,
    product_id BIGINT NOT NULL,
    balance  NUMERIC(15,4) NOT NULL , 
    created_at timestamp without time zone,
    updated_at timestamp without time zone,

    PRIMARY KEY (stock_id, product_id),

    FOREIGN KEY (stock_id) REFERENCES stocks(id) ON DELETE CASCADE,
    FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
);