-- name: SearchProducts :many
SELECT p.id, p.title, p.description, p.price, p.category_id, c.name AS category,
       p.seller_id, p.created_at
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE (sqlc.arg(search)::text = '' OR p.title ILIKE '%' || sqlc.arg(search)::text || '%')
  AND (sqlc.narg(category_id)::bigint IS NULL OR p.category_id = sqlc.narg(category_id)::bigint)
  AND (sqlc.narg(min_price)::numeric IS NULL OR p.price >= sqlc.narg(min_price)::numeric)
  AND (sqlc.narg(max_price)::numeric IS NULL OR p.price <= sqlc.narg(max_price)::numeric)
ORDER BY p.created_at DESC
LIMIT sqlc.arg(page_limit)::int
OFFSET sqlc.arg(page_offset)::int;

-- name: CreateProduct :one
INSERT INTO products(title, description, price, category_id, seller_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;
