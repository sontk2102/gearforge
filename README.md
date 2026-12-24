# GearForge

Shop gaming gear / đồ công nghệ — project portfolio Fullstack.
Frontend **React + Vite + TypeScript**, backend **Golang** (chi + pgx,
modular monolith), **PostgreSQL**. Thanh toán trong bản này là **giả lập**,
không thu tiền thật.

Điểm chính: khách tới đúng sản phẩm nhanh qua 3 đường (search tiếng Việt
không dấu, lối vào nhu cầu/ngân sách, lọc spec chuẩn hóa), Build Your
Setup 3 bước có giải thích, so sánh 2–3 món theo khác biệt, checkout khách
vãng lai idempotent, tồn kho ba lớp chống bán vượt kho, admin là bàn điều
phối việc cần xử lý với RBAC + audit log.

## Chạy nhanh trên Windows

1. Cài Docker Desktop và mở nó lên, chờ biểu tượng Docker báo đang chạy.
2. Giải nén thư mục project.
3. Bấm đúp `CHAY-GEARFORGE.bat`.
4. Chờ vài phút lần đầu (tải image + build). Trình duyệt tự mở
   http://localhost:5173
5. Dừng: đóng cửa sổ lệnh rồi chạy `docker compose down` trong thư mục
   project, hoặc bấm Ctrl+C trong cửa sổ đang chạy.

## Chạy bằng dòng lệnh

```bash
docker compose up --build
# Frontend: http://localhost:5173
# API:      http://localhost:8080/api/v1/health
```

Không dùng Docker: cần PostgreSQL 16, Go 1.23+, Node 20+.

```bash
# backend
cd backend
DATABASE_URL=postgres://gearforge:gearforge_local_only@localhost:5432/gearforge?sslmode=disable go run ./cmd/api
# frontend (cửa sổ khác)
cd frontend && npm install && npm run dev
```

## Tài khoản demo (chỉ dùng local, đổi mật khẩu khi dùng thật)

| Vai trò | Email | Mật khẩu |
|---|---|---|
| Super Admin | admin@gearforge.local | Admin@123456 |
| Khách demo | customer@gearforge.local | Customer@123456 |
| Kho (warehouse) | warehouse@gearforge.local | Warehouse@123456 |

Voucher mẫu: `GEAR10`, `FREESHIP`, `SETUP500` (giỏ tự áp mã tốt nhất).

## Cấu trúc

Xem `ARCHITECTURE.md` và `docs/` (SPEC-V2, API, DATABASE, DECISIONS).
Ảnh mockup và giấy phép: `CREDITS.md`. Sản phẩm mẫu đặt tên hư cấu,
không mạo danh hãng; ảnh rõ logo hãng chỉ dùng làm mockup.

## Kiểm chứng

```bash
make test   # go test ./... + frontend build
make vet
```

CI ở `.github/workflows/ci.yml` chạy go vet/test với PostgreSQL thật và
frontend build. Bản này chưa push GitHub, chưa deploy.
