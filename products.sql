-- name: SearchProducts :many
SELECT p.id, p.title, p.description, p.price, p.category_id, c.name AS category,
       p.seller_id, p.created_at
FROM products p JOIN categories c ON c.id = p.category_id
WHERE ($1::text = '' OR p.title ILIKE '%' || $1 || '%')
  AND ($2::bigint IS NULL OR p.category_id = $2)
  AND ($3::numeric IS NULL OR p.price >= $3)
  AND ($4::numeric IS NULL OR p.price <= $4)
ORDER BY p.created_at DESC
LIMIT $5 OFFSET $6;

-- name: CreateProduct :one
INSERT INTO products(title, description, price, category_id, seller_id)
VALUES ($1,$2,$3,$4,$5) RETURNING *;
