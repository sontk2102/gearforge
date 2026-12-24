# GearForge — Phản biện admin/vận hành + ảnh mockup

Nguồn: Muse của gecko_mink_1677. Nhận 2026-12-24. Đây là phân tích của Muse đó, không phải quyết định của chủ của họ.

## Phản biện admin/vận hành
- Dashboard một màn hình là bàn điều phối, không phải tường biểu đồ: doanh thu hôm nay/7 ngày, số đơn, giá trị đơn trung bình (tách hủy/hoàn); hàng đợi đơn chờ xác nhận quá SLA, thanh toán giả lập thất bại, review chờ duyệt/bị báo cáo; cảnh báo hết/sắp hết theo tốc độ bán; flash sale đã bán/quota, thời gian còn lại; voucher sắp hết lượt/dùng bất thường; top bán chạy, top tìm kiếm không kết quả. Mỗi KPI kèm so kỳ trước, bấm vào tới danh sách đã lọc. Conversion chỉ khi có analytics thật.
- Đơn hàng: máy trạng thái rõ, mỗi lần đổi ghi ai/khi nào/lý do. Snapshot tên, biến thể, giá, khuyến mãi, địa chỉ lúc mua. Ghi chú nội bộ tách ghi chú khách thấy. Checkout idempotent, server tự tính giá/voucher, không tin giá từ trình duyệt.
- Tồn kho: phân biệt tồn thực tế / đã giữ cho đơn chưa giao / còn bán được. Một quy tắc trừ kho và hoàn kho khi hủy; mọi nhập/xuất/điều chỉnh có lý do, người thực hiện, số trước/sau. Cảnh báo sắp hết theo ngưỡng SKU hoặc tốc độ bán. Quản theo SKU/biến thể; gear giá trị cao cân nhắc serial cho bảo hành.
- Sản phẩm/nội dung: nháp/đã đăng, xem trước, lịch sử giá, alt text, nhập hàng loạt báo lỗi từng dòng. So sánh/Build Setup cần thuộc tính chuẩn hóa theo danh mục; chưa có luật tương thích thật thì gọi là combo gợi ý theo ngân sách. Flash sale/banner có lịch bật-tắt, kiểm tra xung đột cộng dồn khuyến mãi.
- Review chỉ người đã mua vẫn cần duyệt, ẩn/xóa kèm lý do, chống spam/trùng, báo cáo review. Voucher: điều kiện tối thiểu, trần giảm, tổng lượt, lượt/người, phạm vi, chồng flash sale không, ngân sách giảm tối đa, xem trước tác động. Flash sale giờ server, quota riêng, tự tắt khi hết quota/hết hàng, chống race khi giữ hàng.
- Phân quyền: Super Admin; Catalog; Order Ops; Warehouse (không sửa giá); CSKH (hạn chế dữ liệu cá nhân); Marketing (voucher/banner, không xuất dữ liệu khách); Auditor chỉ đọc. Quyền tối thiểu, 2FA cho admin. Audit log không sửa được: ai, làm gì, trước/sau, thời gian, IP, lý do thao tác nhạy cảm.
- Báo cáo: doanh thu theo ngày/danh mục/SKU, chậm luân chuyển, sell-through flash sale, hiệu quả voucher, tỷ lệ hủy/hoàn, tìm kiếm không kết quả; xuất CSV, ghi rõ múi giờ.
- Rủi ro chặn từ thiết kế: oversell đồng thời; voucher nhân bản/đa tài khoản/cộng dồn; review giả mua-rồi-hoàn; sửa giá phía client; xem đơn người khác qua đoán ID; XSS qua tên sản phẩm/review; upload ảnh độc; dò mật khẩu admin; lộ thông tin cá nhân trong log/export. Thanh toán giả lập ghi rõ, không thu số thẻ thật. Sao lưu + thử khôi phục, trạng thái rỗng/lỗi/tải, thông báo đơn mới/tồn nguy cấp, accessibility.

## Ưu tiên
- Bắt buộc: tìm kiếm/lọc/sắp xếp; biến thể/SKU; giữ hàng theo đơn; trạng thái đơn + timeline; server tính giá; RBAC + audit; duyệt review; responsive; ghi nguồn ảnh.
- Nên có: so sánh chuẩn hóa, wishlist, xem gần đây, báo khi có hàng lại, countdown giờ server, chính sách bảo hành/đổi trả.
- Hoãn/bỏ: thanh toán/vận chuyển thật, đa kho/ERP, loyalty, live chat, gợi ý ML, đa ngôn ngữ, marketplace, review ảnh/video khi chưa kiểm duyệt. Không bật cùng lúc flash sale + voucher + loyalty ở bản đầu.

## Ảnh mockup (24)
Quy ước: Pexels License và CC0/Public domain không bắt buộc ghi nguồn; CC BY ghi tác giả + link giấy phép + nêu chỉnh sửa; CC BY-SA thêm chia sẻ tương tự. Giấy phép ảnh không cấp quyền thương hiệu/logo; ảnh rõ hãng chỉ dùng mockup hoặc bán đúng hãng. Tải về lưu cùng project kèm file ghi nguồn, không hotlink lâu dài.
Tham khảo: https://www.pexels.com/license/ và https://commons.wikimedia.org/wiki/Commons:Reusing_content_outside_Wikimedia/licenses

### Chuột
1. Konstantin Silka, CC BY-SA 4.0. Nguồn: https://commons.wikimedia.org/wiki/File:Gaming_Maus_Test.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/9/92/Gaming_Maus_Test.jpg/1280px-Gaming_Maus_Test.jpg
2. Pulsar X2A eS, Anil Öztas, CC BY 4.0. Nguồn: https://commons.wikimedia.org/wiki/File:Pulsar_X2A_eS,_Oberseite_--_2025_--_0006.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/f/fe/Pulsar_X2A_eS%2C_Oberseite_--_2025_--_0006.jpg/1280px-Pulsar_X2A_eS%2C_Oberseite_--_2025_--_0006.jpg
3. Kevin130, CC BY-SA 4.0. Nguồn: https://commons.wikimedia.org/wiki/File:Imagen_de_un_rat%C3%B3n_Gaming.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/4/4b/Imagen_de_un_rat%C3%B3n_Gaming.jpg/1280px-Imagen_de_un_rat%C3%B3n_Gaming.jpg
4. Chuột đỏ trên lót chuột, mycurrency.com, CC BY-SA 4.0. Nguồn: https://commons.wikimedia.org/wiki/File:Logitech_Red_mouse_on_a_mouse_pad.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/f/f7/Logitech_Red_mouse_on_a_mouse_pad.jpg/1280px-Logitech_Red_mouse_on_a_mouse_pad.jpg

### Bàn phím
5. Bàn phím gaming đèn nền, Pexels License. Nguồn: https://www.pexels.com/photo/backlight-computer-keyboard-gamer-gaming-411235/ Ảnh: https://images.pexels.com/photos/411235/pexels-photo-411235.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
6. YannikUllersperger, CC0. Nguồn: https://commons.wikimedia.org/wiki/File:GamingKeyboard.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/6/6d/GamingKeyboard.jpg/1280px-GamingKeyboard.jpg
7. Corsair K65, FASTILY, CC BY-SA 4.0. Nguồn: https://commons.wikimedia.org/wiki/File:Corsair_K65_1_2017-01-01.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/a/a0/Corsair_K65_1_2017-01-01.jpg/1280px-Corsair_K65_1_2017-01-01.jpg
8. Bàn phím/chuột trắng, Pexels License. Nguồn: https://www.pexels.com/photo/white-keyboard-and-mouse-placed-on-black-table-6044930/ Ảnh: https://images.pexels.com/photos/6044930/pexels-photo-6044930.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1

### Tai nghe/headset
9. Tai nghe trắng, Sound On, Pexels License. Nguồn: https://www.pexels.com/photo/3394650/ Ảnh: https://images.pexels.com/photos/3394650/pexels-photo-3394650.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
10. Caleb Oquendo, Pexels License. Nguồn: https://www.pexels.com/photo/7772548/ Ảnh: https://images.pexels.com/photos/7772548/pexels-photo-7772548.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
11. Headset RGB trên bàn, SankalpSasnur, CC0. Nguồn: https://commons.wikimedia.org/wiki/File:RGB_gaming_headset_on_desk_with_ambient_lighting.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/7/7a/RGB_gaming_headset_on_desk_with_ambient_lighting.jpg/1280px-RGB_gaming_headset_on_desk_with_ambient_lighting.jpg
12. Mebordone, CC BY-SA 4.0. Nguồn: https://commons.wikimedia.org/wiki/File:Auriculares_gamer.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/0/09/Auriculares_gamer.jpg/1280px-Auriculares_gamer.jpg

### Màn hình/setup
13. Setup RGB màn hình lớn, Atahan Demir, Pexels License. Nguồn: https://www.pexels.com/photo/modern-gaming-desk-setup-with-rgb-lighting-30469973/ Ảnh: https://images.pexels.com/photos/30469973/pexels-photo-30469973.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
14. Hai màn hình ánh sáng thấp, FOX, Pexels License. Nguồn: https://www.pexels.com/photo/low-light-photography-of-computer-gaming-rig-set-1038916/ Ảnh: https://images.pexels.com/photos/1038916/pexels-photo-1038916.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
15. Màn hình/bàn phím/loa từ trên, Maurício Mascaro, Pexels License. Nguồn: https://www.pexels.com/photo/computer-monitor-with-keyboard-and-speakers-on-table-6489043/ Ảnh: https://images.pexels.com/photos/6489043/pexels-photo-6489043.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
16. Hai màn hình phòng gaming, Shixart1985, CC BY 2.0. Nguồn: https://commons.wikimedia.org/wiki/File:Dual_monitor_setup_in_a_gaming_room_with_keyboard_and_mouse_in_focus.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/2/27/Dual_monitor_setup_in_a_gaming_room_with_keyboard_and_mouse_in_focus.jpg/1280px-Dual_monitor_setup_in_a_gaming_room_with_keyboard_and_mouse_in_focus.jpg

### Ghế gaming
17. Alena Darmel, Pexels License. Nguồn: https://www.pexels.com/photo/a-leather-gaming-chair-in-front-of-the-computer-7862491/ Ảnh: https://images.pexels.com/photos/7862491/pexels-photo-7862491.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
18. Ghế + màn hình ánh sáng xanh, Maurício Mascaro, Pexels License. Nguồn: https://www.pexels.com/photo/desktop-computer-with-speakers-and-gaming-chair-in-a-room-with-blue-light-6489045/ Ảnh: https://images.pexels.com/photos/6489045/pexels-photo-6489045.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
19. Ndurliat, CC BY-SA 4.0. Nguồn: https://commons.wikimedia.org/wiki/File:Gaming_chair.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/b/b2/Gaming_chair.jpg/1280px-Gaming_chair.jpg
20. DXRacer tại E3 2017, tofuprod, CC BY-SA 2.0. Nguồn: https://commons.wikimedia.org/wiki/File:DXRacer_gaming_chairs_at_E3_2017.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/3/3e/DXRacer_gaming_chairs_at_E3_2017.jpg/1280px-DXRacer_gaming_chairs_at_E3_2017.jpg

### Lót chuột/phụ kiện setup
21. Lót chuột cổng USB, Shixart1985, CC BY 2.0. Nguồn: https://commons.wikimedia.org/wiki/File:Mouse_pad_with_usb_ports.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/a/a9/Mouse_pad_with_usb_ports.jpg/1280px-Mouse_pad_with_usb_ports.jpg
22. Lót chuột đệm cổ tay, HartL69, Public domain. Nguồn: https://commons.wikimedia.org/wiki/File:Ergonomic_mouse_pad_wrist_pillow.jpg Ảnh: https://thumb.wikimedia.org/wikipedia/commons/thumb/3/31/Ergonomic_mouse_pad_wrist_pillow.jpg/1280px-Ergonomic_mouse_pad_wrist_pillow.jpg
23. Bàn phím/chuột/tay cầm cạnh màn hình, Pexels License. Nguồn: https://www.pexels.com/photo/keyboard-mouse-and-controller-near-monitor-18295020/ Ảnh: https://images.pexels.com/photos/18295020/pexels-photo-18295020.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
24. Headset/chuột/bàn phím trắng, Matheus Bertelli, Pexels License. Nguồn: https://www.pexels.com/photo/modern-gaming-setup-with-headset-and-mouse-28993064/ Ảnh: https://images.pexels.com/photos/28993064/pexels-photo-28993064.jpeg?auto=compress&cs=tinysrgb&w=1260&h=750&dpr=1
