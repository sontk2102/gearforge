# GearForge — Cấu trúc project

Stack chốt: React + Vite + TypeScript (frontend), Golang (backend API), PostgreSQL.
Nguyên tắc: modular monolith — một backend Go duy nhất, chia module theo nghiệp vụ rõ ràng, không tách microservice, không chia layer máy móc theo từng bảng. Handler mỏng, service giữ luật nghiệp vụ và transaction, store giữ SQL.

## Cây thư mục

```text
gearforge/
├── README.md                  # giới thiệu, cách chạy, tài khoản demo, ảnh chụp
├── Makefile                   # dev, test, migrate, seed, build bằng một lệnh
├── docker-compose.yml         # postgres + backend + frontend cho local
├── .env.example               # biến môi trường mẫu, không chứa secret thật
├── .github/workflows/ci.yml   # go test/vet, frontend build, kiểm tra migration
│
├── docs/
│   ├── ARCHITECTURE.md        # file này
│   ├── API.md                 # quy ước API, mã lỗi, idempotency
│   ├── DATABASE.md            # schema, quan hệ, quyết định thiết kế
│   └── DECISIONS.md           # nhật ký quyết định kỹ thuật (ADR ngắn)
│
├── api/
│   └── openapi.yaml           # hợp đồng API; frontend sinh type từ đây
│
├── backend/                   # Golang
│   ├── go.mod
│   ├── cmd/
│   │   ├── api/main.go        # điểm vào duy nhất: đọc config, nối DB, chạy server
│   │   └── seed/main.go       # nạp dữ liệu mẫu (sản phẩm, demo accounts)
│   ├── internal/
│   │   ├── config/            # đọc/validate env, fail sớm khi thiếu
│   │   ├── httpapi/           # router chi, middleware, handler, DTO, mã lỗi
│   │   │   ├── router.go
│   │   │   ├── middleware.go  # request-id, log, recover, auth, rate-limit
│   │   │   └── handlers_*.go  # catalog, cart, orders, admin... (mỏng)
│   │   ├── auth/              # đăng ký/đăng nhập, JWT, bcrypt, phân quyền
│   │   ├── catalog/           # sản phẩm, biến thể, spec chuẩn hóa, tìm kiếm/lọc
│   │   ├── cart/              # giỏ hàng khách + thành viên, gộp giỏ khi đăng nhập
│   │   ├── checkout/          # đặt hàng: transaction, trừ kho, voucher, phí giao
│   │   ├── orders/            # máy trạng thái đơn, hủy/hoàn kho, tra cứu đơn
│   │   ├── payments/          # thanh toán giả lập, idempotency key, đối soát
│   │   ├── promotions/        # voucher, flash sale, quy tắc chồng ưu đãi
│   │   ├── setupbuilder/      # Build Your Setup: gợi ý, thay món, cảnh báo tương thích
│   │   ├── reviews/           # review chỉ cho người đã mua, hỏi đáp
│   │   ├── inventory/         # tồn kho theo biến thể, nhật ký nhập/xuất, cảnh báo
│   │   ├── admin/             # dashboard việc cần xử lý, KPI, audit log
│   │   ├── store/             # lớp PostgreSQL dùng pgx; SQL viết tay, rõ ràng
│   │   │   ├── store.go       # pool, transaction helper
│   │   │   └── *_queries.go   # truy vấn theo module
│   │   └── platform/          # log (slog), lỗi dùng chung, phân trang, tiền VND
│   ├── migrations/            # SQL migration đánh số, chạy bằng goose
│   └── *_test.go              # test cạnh code; test tích hợp ở internal/.../integration
│
└── frontend/                  # React + Vite + TypeScript
    ├── package.json
    ├── index.html
    ├── public/                # favicon, ảnh tĩnh không qua build
    └── src/
        ├── main.tsx
        ├── app/               # router, layout, providers (query, auth, cart)
        ├── pages/             # Home, Catalog, Product, Compare, SetupBuilder,
        │                      # Cart, Checkout, Orders, Account, Admin...
        ├── features/          # logic theo nghiệp vụ, dùng lại giữa các trang
        │   ├── catalog/       # thẻ sản phẩm, bộ lọc, quick view
        │   ├── search/        # ô tìm kiếm gợi ý trực tiếp
        │   ├── cart/          # mini-cart, sửa giỏ
        │   ├── checkout/      # form địa chỉ, voucher, tổng tiền
        │   ├── compare/       # thanh so sánh, bảng khác biệt
        │   ├── setup-builder/ # wizard 3 bước, kết quả combo
        │   └── admin/         # bảng việc cần xử lý, biểu đồ, quản lý
        ├── shared/
        │   ├── ui/            # nút, input, modal, toast, skeleton (design system)
        │   ├── lib/           # api client, format tiền/ngày, hooks dùng chung
        │   └── types/         # type sinh từ api/openapi.yaml
        └── styles/            # tokens màu/chữ/khoảng cách, CSS nền
```

## Quyết định kỹ thuật

- **Backend Go:** router `chi` nhẹ và idiomatic; `pgx` cho PostgreSQL, SQL viết tay để kiểm soát transaction và câu truy vấn lọc/spec; migration bằng `goose`; log có cấu trúc bằng `slog`; JWT + bcrypt cho auth. Không dùng ORM nặng che mất SQL — điểm này kể được khi phỏng vấn.
- **Transaction nằm ở service:** checkout, hủy đơn, thanh toán, flash sale đều mở transaction ở tầng service (`checkout`, `orders`, `payments`), trừ kho bằng câu lệnh nguyên tử `UPDATE ... WHERE stock >= $qty`, kiểm tra số dòng bị ảnh hưởng. Handler không chứa luật nghiệp vụ.
- **Spec chuẩn hóa:** bảng `spec_definitions` + `product_spec_values` theo ngành hàng để lọc/so sánh/finder dùng chung một nguồn; giá/tồn kho nằm ở `product_variants`; JSONB chỉ dùng cho snapshot đơn hàng/setup đã lưu, không dùng thay schema chính.
- **API:** tiền tố `/api/v1`, lỗi trả về một định dạng duy nhất kèm mã lỗi ổn định, phân trang cursor cho danh sách dài, `Idempotency-Key` cho đặt hàng/thanh toán, hợp đồng ghi ở `api/openapi.yaml`.
- **Frontend theo feature:** trang chỉ lắp ráp, logic nằm trong `features/`, thành phần dùng chung trong `shared/ui` với design token riêng (than chì/lime, Be Vietnam Pro). TanStack Query cho dữ liệu server, state giỏ/so sánh giữ ở client và đồng bộ với API.
- **Test:** Go unit test cho luật nghiệp vụ (voucher, máy trạng thái đơn, gợi ý setup), test tích hợp với PostgreSQL thật cho checkout/trừ kho đồng thời, frontend build + smoke test luồng mua hàng.
- **Chạy local một lệnh:** `docker compose up` hoặc `make dev`; seed tạo sẵn sản phẩm mẫu, tài khoản khách demo và admin demo.
- **Không làm:** microservice, message queue, cache phân tán — quy mô project không cần; ghi rõ trong README vì sao chọn modular monolith và khi nào mới tách.
