# GearForge Backend (Go)

Modular monolith: chi + pgx, PostgreSQL, JWT + bcrypt. Tiền nguyên VNĐ.
Thanh toán **giả lập**, không thu tiền thật. Dữ liệu/tài khoản seed là demo.

## Chạy local

```bash
# PostgreSQL chạy sẵn, tạo DB gearforge
export DATABASE_URL=postgres://gearforge:gearforge@localhost:5432/gearforge?sslmode=disable
export JWT_SECRET=change-me
export PORT=8080 SEED_DEMO=true
go run ./cmd/api        # tự migrate + seed demo
# hoặc chỉ seed:
go run ./cmd/seed
```

Env: `DATABASE_URL`, `PORT` (8080), `JWT_SECRET`, `SEED_DEMO` (mặc định true),
`MIGRATIONS_DIR` (mặc định `./migrations`, fallback `backend/migrations` và cạnh binary),
`CORS_ORIGINS` (mặc định `http://localhost:5173,http://127.0.0.1:5173`; cùng origin luôn được phép).

## Tài khoản demo (seed)

| Email | Mật khẩu | Vai trò |
|---|---|---|
| admin@gearforge.local | Admin@123456 | super_admin |
| customer@gearforge.local | Customer@123456 | customer |
| warehouse@gearforge.local | Warehouse@123456 | warehouse |

Voucher demo: `GEAR10`, `FREESHIP`, `SETUP500`. Flash sale demo tự tạo khi seed
nếu chưa có đợt đang diễn ra (bắt đầu trước 1h, kết thúc sau 12h).

## API

Tiền tố `/api/v1`, lỗi `{error:{code,message}}`, phân trang `?page=&page_size=` kèm `total`.
Checkout bắt buộc header `Idempotency-Key`. Giỏ khách dùng header `X-Cart-Token`
(server trả token qua header + body `cart_token`). Chi tiết endpoint theo SPEC-V2 mục 5.

Luật chính: tồn kho 3 lớp (on_hand/reserved/available) trừ giữ kho nguyên tử;
voucher không chồng phần flash sale; flash sale theo giờ server + quota nguyên tử;
hủy đơn hoàn kho/voucher/quota đúng một lần; review chỉ đơn đã giao + chờ duyệt;
RBAC super_admin bypass, warehouse không sửa giá, marketing không xuất CSV, auditor chỉ đọc.

## Test

```bash
go vet ./...
go test ./...   # unit; integration tự skip nếu thiếu DATABASE_URL_TEST
DATABASE_URL_TEST=postgres://... go test ./...  # integration trên DB test riêng (sẽ migrate+seed)
```

## Docker

```bash
docker build -t gearforge-backend .
docker run -p 8080:8080 -e DATABASE_URL=... -e JWT_SECRET=... gearforge-backend
```
