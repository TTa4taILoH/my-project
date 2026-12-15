CREATE TABLE users (
 id BIGSERIAL PRIMARY KEY,
 email TEXT NOT NULL UNIQUE,
 password_hash TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE categories (
 id BIGSERIAL PRIMARY KEY,
 name TEXT NOT NULL UNIQUE
);
CREATE TABLE products (
 id BIGSERIAL PRIMARY KEY,
 title TEXT NOT NULL CHECK (length(trim(title)) BETWEEN 2 AND 160),
 description TEXT NOT NULL DEFAULT '',
 price NUMERIC(12,2) NOT NULL CHECK (price >= 0),
 category_id BIGINT NOT NULL REFERENCES categories(id),
 seller_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE product_images (
 id BIGSERIAL PRIMARY KEY,
 product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
 object_key TEXT NOT NULL UNIQUE,
 content_type TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Trigram index accelerates case-insensitive substring searches (ILIKE '%term%').
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX products_title_trgm_idx ON products USING gin (title gin_trgm_ops);
CREATE INDEX products_category_idx ON products(category_id);
CREATE INDEX products_price_idx ON products(price);
CREATE INDEX products_created_idx ON products(created_at DESC);
CREATE INDEX product_images_product_idx ON product_images(product_id);
INSERT INTO categories(name) VALUES ('Электроника'),('Одежда'),('Дом и сад'),('Спорт'),('Книги'),('Другое');
