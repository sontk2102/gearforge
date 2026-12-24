# Nhật ký quyết định kỹ thuật (ADR ngắn)

1. **Modular monolith Go thay microservice.** Quy mô shop portfolio không
   cần tách dịch vụ; chia module theo nghiệp vụ trong một binary, khi nào
   một module cần scale độc lập mới tách. Backend Golang do người dùng
   chốt thay Python để luyện concurrency/transaction.
2. **chi + pgx, SQL viết tay, không ORM nặng.** Kiểm soát transaction trừ
   kho, câu truy vấn lọc/spec và idempotency rõ ràng; kể được khi phỏng vấn.
3. **Spec chuẩn hóa bằng bảng riêng, JSONB chỉ cho snapshot.** Lọc, so
   sánh, finder, build setup dùng chung một nguồn sự thật.
4. **Tồn kho ba lớp on_hand/reserved/available.** Đặt hàng giữ kho, giao
   mới trừ thực tế, hủy hoàn giữ kho đúng một lần.
5. **Voucher không chồng flash sale.** Tránh cộng dồn khuyến mãi gây lỗ
   và khó giải thích cho khách; voucher chỉ giảm phần ngoài flash sale.
6. **Checkout idempotent bằng Idempotency-Key.** Bấm đúp/mạng chập không
   tạo đơn trùng, không trừ kho hai lần.
7. **Thanh toán giả lập ghi rõ.** Không thu tiền thật, không nhận số thẻ
   thật; khi thương mại hóa mới tích hợp cổng thanh toán và đối soát thật.
8. **Ảnh mockup tải về kèm CREDITS.** Không hotlink; sản phẩm mẫu tên hư
   cấu, ảnh rõ logo hãng chỉ để mockup.
9. **Không push/deploy trong đợt này** theo chỉ đạo người dùng; chạy local
   bằng docker compose hoặc file CHAY-GEARFORGE.bat trên Windows.
