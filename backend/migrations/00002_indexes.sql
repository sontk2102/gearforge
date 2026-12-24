-- +goose Up
CREATE INDEX idx_products_category ON products(category_id) WHERE is_active;
CREATE INDEX idx_products_search ON products USING gin (to_tsvector('simple', search_text));
CREATE INDEX idx_variants_product ON product_variants(product_id);
CREATE INDEX idx_orders_user ON orders(user_id, created_at DESC);
CREATE INDEX idx_orders_status ON orders(status, created_at DESC);
CREATE INDEX idx_orders_phone ON orders(customer_phone);
CREATE INDEX idx_order_items_order ON order_items(order_id);
CREATE INDEX idx_reviews_product ON reviews(product_id, status);
CREATE INDEX idx_flash_items_variant ON flash_sale_items(variant_id);
CREATE INDEX idx_audit_created ON audit_logs(created_at DESC);
CREATE INDEX idx_inventory_variant ON inventory_logs(variant_id, created_at DESC);
-- +goose Down
DROP INDEX IF EXISTS idx_inventory_variant, idx_audit_created, idx_flash_items_variant, idx_reviews_product, idx_order_items_order, idx_orders_phone, idx_orders_status, idx_orders_user, idx_variants_product, idx_products_search, idx_products_category;
