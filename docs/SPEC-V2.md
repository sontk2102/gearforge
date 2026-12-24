# GearForge v2 — Đặc tả đã chốt

Chốt ngày 2026-12-24 từ 3 phần nghiên cứu/phản biện của Muse Network
(bat_jaguar_3579: nghiên cứu web bán đồ công nghệ; Merlin của
elk_hummingbird_2463: phản biện UI/UX khách hàng; Muse của gecko_mink_1677:
phản biện admin/vận hành + 24 ảnh mockup có giấy phép). Người dùng ủy quyền
tự chốt, tự làm, backend Golang thay Python. Không push, không deploy,
thanh toán chỉ giả lập và ghi rõ.

## 1. Định vị

Shop gaming gear/đồ công nghệ cho portfolio Fullstack. Khác biệt không nằm ở
danh sách tính năng mà ở hành trình: khách tới đúng sản phẩm nhanh nhất qua
3 đường (search khi biết món, lối vào nhu cầu/ngân sách khi chưa biết chọn,
lọc spec khi rành thông số), và admin vận hành bằng bàn điều phối việc cần
xử lý thay vì tường biểu đồ.

Stack: React + Vite + TypeScript, Golang (chi + pgx, modular monolith),
PostgreSQL. Cấu trúc chi tiết ở `ARCHITECTURE.md` (gốc project) và
`docs/ARCHITECTURE.md`.

## 2. Phạm vi Must — làm ngay

Khách hàng:
- Trang chủ 3 đường tới sản phẩm: search lớn có gợi ý trực tiếp; lối vào
  theo tình huống (FPS, MOBA, làm việc + chơi, bàn nhỏ, theo ngân sách);
  danh mục lọc spec. Không carousel tự chạy, không popup giảm giá.
- Search tiếng Việt không dấu, đồng nghĩa (kb/headset/lót chuột...), lỗi
  gõ nhẹ, truy vấn nhu cầu cơ bản ("chuột fps dưới 1 triệu").
- Danh mục 6 ngành: chuột, phím, tai nghe, màn hình, ghế, lót chuột;
  khoảng 24 sản phẩm mẫu tên hư cấu, biến thể/SKU, spec chuẩn hóa theo
  danh mục, lọc theo cách khách quyết định, hiện số kết quả, chip gỡ lọc,
  sắp xếp ít lựa chọn, quick view (bottom sheet trên mobile).
- Chi tiết sản phẩm: hợp với ai / không hợp với ai, giá cuối, tồn kho,
  giao dự kiến, bảo hành/đổi trả, chính hãng/xách tay, biến thể, thông số
  đã diễn giải, phụ kiện trong hộp. Thanh mua cố định trên mobile.
- So sánh 2–3 món cùng danh mục, mở đầu bằng kết luận hợp nhu cầu nào,
  chỉ nổi bật khác biệt.
- Build Your Setup tối đa 3 bước, có "xem gợi ý ngay" sau bước 1, kết quả
  giải thích lý do chọn từng món, thay món, mua một phần, cảnh báo vượt
  ngân sách và gợi ý hạ cấp cụ thể.
- Giỏ khách vãng lai + thành viên, gộp giỏ khi đăng nhập; phí giao hiện
  sớm; voucher tự áp mã tốt nhất kèm lý do mã không dùng được.
- Checkout 1 trang, không bắt đăng ký; thanh toán giả lập COD / VietQR /
  ví điện tử, ghi rõ "giả lập, không thu tiền thật".
- Flash sale theo giờ server, quota riêng, tự tắt khi hết quota/hết hàng.
- Đơn hàng: máy trạng thái + timeline, tra cứu bằng mã đơn + số điện
  thoại, không cần tài khoản.
- Wishlist, review chỉ người đã mua (đơn đã giao) và qua duyệt mới hiện.
- Tài khoản: đăng ký/đăng nhập JWT, đơn của tôi, wishlist.

Admin:
- Dashboard bàn điều phối: doanh thu hôm nay/7 ngày, đơn chờ xác nhận,
  thanh toán giả lập thất bại, review chờ duyệt, sắp hết hàng, flash sale
  đã bán/quota, voucher sắp hết lượt, top bán chạy, top tìm kiếm 0 kết
  quả. Mỗi KPI bấm tới danh sách đã lọc tương ứng.
- Quản lý sản phẩm/biến thể/tồn kho, đơn hàng (đổi trạng thái có lý do),
  voucher, flash sale, duyệt review, người dùng và vai trò, audit log
  không sửa được, báo cáo cơ bản + xuất CSV đơn hàng/doanh thu.
- RBAC: `super_admin` (toàn quyền), `catalog`, `order_ops`, `warehouse`
  (không sửa giá), `marketing` (voucher/flash sale, không xuất dữ liệu
  khách), `auditor` (chỉ đọc). Kiểm tra quyền ở server cho mọi endpoint
  admin; tài nguyên của người khác trả 404.

## 3. Hoãn / không làm ở bản này

Thanh toán và vận chuyển thật, đa kho/ERP, loyalty/điểm thưởng, live chat,
gợi ý ML/AI hội thoại, AR/3D, cộng đồng build, đa ngôn ngữ, marketplace
nhiều người bán, review ảnh/video, 2FA admin (ghi nhận là việc nên làm khi
dùng thật), serial từng sản phẩm giá trị cao, thu cũ/trả góp thật (chỉ
hiển thị thông tin tham khảo nếu có). Không bật loyalty cùng flash sale +
voucher.

## 4. Luật nghiệp vụ — viết rõ một chiều

1. **Tồn kho ba lớp:** `stock_on_hand` (thực tế trong kho),
   `stock_reserved` (đã giữ cho đơn chưa giao/hủy), còn bán được =
   on_hand − reserved. Đặt hàng thành công: reserved tăng nguyên tử trong
   transaction với điều kiện còn bán được ≥ số lượng; không bao giờ bán
   âm. Đơn giao thành công: on_hand và reserved cùng giảm. Hủy đơn:
   reserved giảm (hoàn kho) đúng một lần. Mọi thay đổi tồn kho ghi
   `inventory_logs` với lý do, người thực hiện, số trước/sau.
2. **Server tự tính giá:** trình duyệt chỉ gửi SKU + số lượng + mã
   voucher. Giá, giảm flash sale, voucher, phí giao, tổng tiền đều do
   server tính từ database tại thời điểm đặt; đơn lưu snapshot tên/biến
   thể/giá/khuyến mãi/địa chỉ.
3. **Voucher không chồng flash sale:** món đang flash sale tính giá sale
   và không được tính vào phần giảm của voucher; voucher chỉ giảm trên
   phần còn lại của giỏ. Mỗi đơn tối đa một voucher. Hệ thống tự chọn
   voucher tốt nhất trong các mã còn hiệu lực mà khách đủ điều kiện,
   trừ khi khách tự nhập mã khác.
4. **Flash sale:** giá sale chỉ áp trong khung giờ server và khi quota
   còn; quota trừ nguyên tử cùng transaction đặt hàng; hết quota hoặc
   hết hàng thì món về giá thường, không giữ giá sale cho giỏ cũ.
5. **Checkout idempotent:** client gửi `Idempotency-Key`; cùng key gửi
   lại trả về đúng đơn đã tạo, không tạo đơn trùng, không trừ kho/voucher
   lần hai. Thanh toán giả lập cũng idempotent theo mã giao dịch.
6. **Hủy đơn hoàn đúng một lần:** chỉ hủy được ở trạng thái chờ xác nhận
   / đã thanh toán / đang đóng gói theo máy trạng thái; chuyển trạng thái
   sai luật bị từ chối. Hoàn kho, hoàn lượt voucher, hoàn quota flash sale
   xảy ra trong cùng transaction với lần hủy đầu tiên; hủy lại lần hai
   không hoàn thêm.
7. **Review:** chỉ tài khoản có đơn đã giao chứa sản phẩm mới viết được,
   mỗi món trong một đơn một review; review ở trạng thái chờ duyệt,
   admin duyệt mới hiện công khai; ẩn/xóa kèm lý do và ghi audit.
8. **Máy trạng thái đơn:** `pending` → `paid` (nếu thanh toán trước) →
   `packing` → `shipping` → `delivered`; `cancelled` từ pending/paid/
   packing; `returned` từ delivered (admin ghi nhận). COD: pending →
   packing → shipping → delivered (thu tiền khi giao). Mọi lần đổi ghi
   timeline ai/khi nào/lý do; ghi chú nội bộ tách khỏi ghi chú khách thấy.
9. **Quyền:** `super_admin` bypass kiểm tra quyền chi tiết; các vai trò
   còn lại chỉ làm đúng phạm vi; `warehouse` không sửa giá; `marketing`
   không xuất dữ liệu khách; `auditor` chỉ đọc. Mọi thao tác admin nhạy
   cảm ghi audit log (ai, làm gì, trước/sau, thời gian, lý do).
10. **Ảnh mockup:** 24 ảnh tải về lưu cùng project kèm `CREDITS.md` ghi
    tác giả/giấy phép/link nguồn; không hotlink. Ảnh rõ logo hãng chỉ
    dùng làm mockup, sản phẩm mẫu đặt tên hư cấu, không mạo danh hãng.

## 5. Hợp đồng API (tóm tắt, chi tiết ở docs/API.md)

Tiền tố `/api/v1`. Lỗi một định dạng: `{ "error": { "code", "message" } }`.
Tiền là số nguyên VNĐ. Phân trang `?page=&page_size=` kèm `total`.

- `GET /health`, `GET /health/db`
- Auth: `POST /auth/register`, `POST /auth/login`, `GET /auth/me`
- Catalog: `GET /categories`, `GET /products` (q, category, brand,
  min_price, max_price, in_stock, sort, spec filters dạng
  `spec.<key>=<value>`, page, page_size), `GET /products/{slug}`,
  `GET /search/suggest?q=`, `GET /compare?ids=1,2,3`
- Setup: `POST /setup-builder/recommend`
- Cart: `GET/POST /cart/items`, `PATCH/DELETE /cart/items/{variant_id}`
  (khách vãng lai dùng header `X-Cart-Token`, server trả token mới nếu
  chưa có; đăng nhập thì gộp giỏ khách vào giỏ thành viên)
- Promotions: `GET /flash-sales/current`, `POST /vouchers/validate`,
  `GET /vouchers/available`
- Checkout/orders: `POST /checkout` (Idempotency-Key bắt buộc),
  `GET /orders`, `GET /orders/{code}`, `POST /orders/lookup`
  (code + phone), `POST /orders/{code}/cancel`
- Wishlist: `GET/POST/DELETE /wishlist/{product_id}`
- Reviews: `GET /products/{slug}/reviews`, `POST /reviews`
- Admin: `GET /admin/dashboard`, `GET/POST/PATCH /admin/products`,
  `PATCH /admin/variants/{id}` (giá/tồn kho theo quyền),
  `GET /admin/orders`, `PATCH /admin/orders/{code}/status`,
  `GET/POST/PATCH /admin/vouchers`, `GET/POST/PATCH /admin/flash-sales`,
  `GET /admin/reviews`, `PATCH /admin/reviews/{id}`,
  `GET /admin/users`, `PATCH /admin/users/{id}/roles`,
  `GET /admin/audit-logs`, `GET /admin/reports/summary`,
  `GET /admin/reports/orders.csv`, `GET /admin/search-terms`

## 6. Giao diện

Hướng "xưởng chế tác chính xác": than chì `#17181C`, bề mặt `#22242A`,
chữ `#F4F4F0`, lime `#B7F04A` dùng tiết chế cho hành động chính/trạng thái
chọn, chữ trên lime là đen. Trang chủ/build setup nền than chì; danh mục,
chi tiết, giỏ, checkout nền sáng hơn để đọc thông số/điền form. Font Be
Vietnam Pro, nội dung chính ≥16px mobile, vùng bấm ≥44px, focus rõ,
tương phản ≥4.5:1, tôn trọng giảm chuyển động, responsive không tràn
ngang. Ảnh sản phẩm lớn, tỉ lệ cố định, tối đa 1–2 badge trên thẻ.

## 7. Kiểm chứng bắt buộc trước khi báo xong

Migration chạy trên PostgreSQL thật; `go test ./...` + `go vet`; test trừ
kho đồng thời (hai checkout tranh món cuối, chỉ một thành công), checkout
idempotent, hủy hoàn kho/voucher đúng một lần, voucher không chồng flash
sale, review chưa mua bị từ chối, RBAC warehouse không sửa được giá;
frontend build; lái thử luồng mua hàng + admin desktop/mobile, chụp
screenshot; đóng gói zip sạch và liệt kê nội dung.
