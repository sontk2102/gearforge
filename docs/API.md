# GearForge API

Base: `/api/v1`. Tiền là số nguyên VNĐ. Lỗi luôn có dạng
`{ "error": { "code": "...", "message": "..." } }` với mã ổn định
(`validation_error`, `unauthorized`, `forbidden`, `not_found`,
`out_of_stock`, `voucher_invalid`, `invalid_transition`, `conflict`...).

Auth: `Authorization: Bearer <JWT>`. Giỏ khách vãng lai: header
`X-Cart-Token` (server trả token trong response header/body khi tạo giỏ
mới; client lưu lại). Checkout bắt buộc header `Idempotency-Key`.

## Endpoint

| Method | Path | Ghi chú |
|---|---|---|
| GET | `/health`, `/health/db` | kiểm tra sống / database |
| POST | `/auth/register`, `/auth/login` | trả JWT + user + roles; login sai 5 lần/15 phút theo IP+email trả `429 too_many_attempts` kèm `Retry-After` |
| GET | `/auth/me` | cần đăng nhập |
| GET | `/categories` | 6 danh mục + số sản phẩm |
| GET | `/products` | `q, category, brand, min_price, max_price, in_stock, sort, spec.<key>, page, page_size`; trả `items,total,page,page_size,facets` |
| GET | `/products/{slug}` | chi tiết + biến thể + spec + flash sale nếu có |
| GET | `/search/suggest?q=` | gợi ý trực tiếp có ảnh/giá/tồn kho |
| GET | `/compare?ids=1,2,3` | 2–3 sản phẩm cùng danh mục, spec chuẩn hóa |
| POST | `/setup-builder/recommend` | body game/platform/budget/priorities/owned_categories/style |
| GET/POST | `/cart/items` | thêm theo `variant_id, quantity` |
| PATCH/DELETE | `/cart/items/{variant_id}` | sửa số lượng / xóa |
| GET | `/flash-sales/current` | kèm `server_time`, `ends_at`, quota còn |
| GET | `/vouchers/available` | mã đang hiệu lực |
| POST | `/vouchers/validate` | kiểm tra mã với giỏ hiện tại, trả lý do nếu không áp được |
| POST | `/checkout` | Idempotency-Key bắt buộc; body thông tin nhận hàng + `payment_method` (`cod`/`vietqr`/`wallet`, giả lập) + `voucher_code` tùy chọn |
| GET | `/orders` | đơn của tôi (đăng nhập) |
| GET | `/orders/{code}` | chi tiết + timeline (chủ đơn hoặc admin) |
| POST | `/orders/lookup` | `{code, phone}` cho khách vãng lai, sai trả 404 |
| POST | `/orders/{code}/cancel` | hủy khi còn hủy được, hoàn kho/voucher/quota một lần |
| GET/POST/DELETE | `/wishlist`, `/wishlist/{product_id}` | cần đăng nhập |
| GET | `/products/{slug}/reviews` | chỉ review đã duyệt |
| POST | `/reviews` | chỉ đơn đã giao chứa sản phẩm, chờ duyệt |

## Admin (RBAC ở server)

| Method | Path | Vai trò |
|---|---|---|
| GET | `/admin/dashboard` | KPI + hàng đợi việc cần xử lý |
| GET/POST | `/admin/products` | super_admin, catalog |
| PATCH | `/admin/products/{id}` | super_admin, catalog |
| PATCH | `/admin/variants/{id}` | giá: super_admin/catalog; tồn kho: thêm warehouse |
| GET | `/admin/orders?status=` | super_admin, order_ops, warehouse, auditor |
| PATCH | `/admin/orders/{code}/status` | super_admin, order_ops (kèm lý do) |
| GET/POST/PATCH | `/admin/vouchers`, `/admin/flash-sales` | super_admin, marketing |
| GET/PATCH | `/admin/reviews`, `/admin/reviews/{id}` | super_admin, order_ops |
| GET/PATCH | `/admin/users`, `/admin/users/{id}/roles` | super_admin |
| GET | `/admin/audit-logs` | super_admin, auditor |
| GET | `/admin/reports/summary`, `/admin/reports/orders.csv` | super_admin, auditor (marketing không xuất CSV) |
| GET | `/admin/search-terms` | super_admin, catalog, marketing |

Luật nghiệp vụ đầy đủ: `docs/SPEC-V2.md` mục 4.
