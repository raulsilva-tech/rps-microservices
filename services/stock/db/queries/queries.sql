-- name: ListProducts :many
SELECT * FROM products;

-- name: GetProduct :one
SELECT * FROM products WHERE id = $1;

-- name: CreateProduct :one
INSERT INTO products (name, created_at, updated_at)
VALUES ($1, $2, $3)
RETURNING id, name, created_at, updated_at;

-- name: UpdateProduct :exec
UPDATE products
SET name = $1,
    updated_at = $2
WHERE id = $3;

-- name: DeleteProduct :exec
DELETE FROM products WHERE id = $1;

-- name: ListStocks :many
SELECT * FROM stocks;

-- name: GetStock :one
SELECT * FROM stocks WHERE id = $1;

-- name: CreateStock :one
INSERT INTO stocks (name, created_at, updated_at)
VALUES ($1, $2, $3)
RETURNING id, name, created_at, updated_at;

-- name: UpdateStock :exec
UPDATE stocks
SET name = $1,
    updated_at = $2
WHERE id = $3;

-- name: DeleteStock :exec
DELETE FROM stocks WHERE id = $1;


-- name: ListStockProducts :many
SELECT * FROM stock_products;

-- name: GetStockProduct :one
SELECT * FROM stock_products WHERE stock_id = $1 and product_id = $2;

-- name: CreateStockProduct :one
INSERT INTO stock_products (stock_id,product_id,balance, created_at, updated_at)
VALUES ($1, $2, $3,$4,$5)
RETURNING stock_id,product_id, balance, created_at, updated_at;

-- name: UpdateStockProduct :exec
UPDATE stock_products
SET balance = $1,
    updated_at = $2
WHERE stock_id = $3 and product_id = $4;

-- name: DeleteStockProduct :exec
DELETE FROM stock_products WHERE stock_id = $1 and product_id = $2;
