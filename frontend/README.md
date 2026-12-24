# GearForge Frontend

React + Vite + TypeScript, react-router-dom, @tanstack/react-query, CSS thuần với design tokens
(than chì `#17181C`, lime `#B7F04A`, font Be Vietnam Pro).

## Chạy

```bash
npm install
npm run dev     # http://localhost:5173, proxy /api -> http://localhost:8080
npm run build   # tsc + vite build
```

API base: `VITE_API_URL` nếu có, mặc định `/api/v1`.

## Tài khoản demo hiển thị ở trang đăng nhập

Trang `/login` có nút bấm thử nhanh với 2 tài khoản — **backend seed cần tạo đúng 2 tài khoản này**:

- Khách demo: `demo@gearforge.local` / `demo123`
- Admin demo: `admin@gearforge.local` / `admin123` (role `super_admin`)

## Hợp đồng API đã giả định (theo SPEC-V2 mục 5)

Client normalize linh hoạt nhiều biến thể tên trường (vd `image_url`/`image`, `stock`/`available_stock`,
list bọc trong `items`/`data`/`products` kèm `total`), lỗi dạng `{error:{code,message}}`.

Payload gửi đi đáng chú ý:

- Giỏ: `POST /cart/items {variant_id, quantity}`, `PATCH /cart/items/{variant_id} {quantity}`,
  header `X-Cart-Token` lưu từ response header/body `cart_token`.
- Voucher: `POST /vouchers/validate {code}`; tự áp mã tốt nhất từ `GET /vouchers/available`.
- Checkout: `POST /checkout` + header `Idempotency-Key` sinh 1 lần/phiên checkout (lưu sessionStorage,
  xóa sau khi đặt thành công); body gồm `customer_name, phone, email, address, note, payment_method`
  (`cod|vietqr|wallet`), `voucher_code`. Giá/tổng do server tính từ giỏ.
- Setup: `POST /setup-builder/recommend {game_type, platform, budget, owned_categories, priorities, style}`;
  kết quả kỳ vọng `items[]` mỗi món có `reason` + `alternatives[]`.
- Review: `POST /reviews {product_id, order_code, rating, title, content}`.
- Admin: các endpoint `/admin/*` theo SPEC; đổi trạng thái đơn `PATCH /admin/orders/{code}/status {status, reason}`,
  duyệt review `PATCH /admin/reviews/{id} {status: approved|rejected, reason}`,
  roles `PATCH /admin/users/{id}/roles {roles[]}`, xuất CSV `GET /admin/reports/orders.csv`
  và `GET /admin/reports/revenue.csv` (gửi kèm Bearer token, tải blob).
- Ảnh sản phẩm lấy từ trường `image_url` của API (vd `/images/mouse-1.jpg` trong `public/images/`).

## Cấu trúc

`src/app` (router, layout, store auth/giỏ/so sánh/wishlist/toast), `src/pages` (Home, Catalog, Product,
Compare, Setup, Cart, Checkout, Orders, Auth, Admin), `src/shared` (api client, normalize dữ liệu,
component dùng chung), `src/styles/index.css` (toàn bộ design system, responsive, reduced-motion).
