# GearForge — Database

PostgreSQL 16. SQL viết tay qua pgx, migration đánh số trong
`backend/migrations` (định dạng goose, server tự chạy khi khởi động).

## Bảng chính

- `users`, `user_roles` — tài khoản, bcrypt password hash, vai trò
  (`super_admin`, `catalog`, `order_ops`, `warehouse`, `marketing`,
  `auditor`; khách thường không có role admin).
- `categories`, `brands`, `products` — sản phẩm mẫu tên hư cấu, trạng thái
  nháp/đã đăng/ẩn, `search_text` đã bỏ dấu cho tìm kiếm tiếng Việt.
- `product_variants` — SKU, giá, `stock_on_hand`, `stock_reserved`;
  còn bán được = on_hand − reserved, ràng buộc CHECK không âm.
- `spec_definitions`, `product_spec_values` — spec chuẩn hóa theo danh
  mục, nguồn chung cho lọc/so sánh/finder/build setup.
- `carts`, `cart_items` — giỏ khách vãng lai theo token, giỏ thành viên
  theo user; đăng nhập thì gộp.
- `vouchers`, `voucher_redemptions` — điều kiện, trần giảm, lượt tổng,
  lượt/người; hoàn lượt khi hủy đơn đúng một lần.
- `flash_sales`, `flash_sale_items` — khung giờ server, giá sale, quota
  và quota đã bán trừ nguyên tử.
- `orders`, `order_items`, `order_events` — snapshot tên/biến thể/giá/
  khuyến mãi/địa chỉ, máy trạng thái, timeline ai/khi nào/lý do,
  `idempotency_key` duy nhất.
- `payments` — thanh toán giả lập COD/VietQR/ví, mã giao dịch duy nhất,
  ghi rõ giả lập.
- `reviews` — gắn `order_item_id` duy nhất, trạng thái chờ duyệt/đã
  duyệt/ẩn kèm lý do.
- `wishlists`, `inventory_logs`, `audit_logs`, `search_terms`.

## Quyết định

- JSONB chỉ cho snapshot đơn/setup, không thay schema chính.
- Trừ kho bằng UPDATE nguyên tử có điều kiện còn bán được, kiểm tra số
  dòng bị ảnh hưởng, nằm trong transaction của service checkout.
- Index cho slug, SKU, category, search_text (trigram nếu có extension),
  trạng thái đơn, thời gian tạo.
