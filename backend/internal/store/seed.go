package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gearforge/backend/internal/auth"
	"gearforge/backend/internal/catalog"
)

// Demo accounts (seed only, clearly demo — change before any real use):
//   admin@gearforge.local / Admin@123456 (super_admin)
//   customer@gearforge.local / Customer@123456 (customer)
//   warehouse@gearforge.local / Warehouse@123456 (warehouse)

type seedVariant struct {
	Suffix string
	Name   string
	Price  int64
	Stock  int
}

type seedProduct struct {
	Slug, Name, Brand, Category, Image string
	Desc, Suitable, NotSuitable        string
	Specs                              map[string]string
	Variants                           []seedVariant
}

var seedCategories = []Category{
	{Slug: "chuot", Name: "Chuột", Description: "Chuột gaming và làm việc", SortOrder: 1},
	{Slug: "ban-phim", Name: "Bàn phím", Description: "Bàn phím cơ và không dây", SortOrder: 2},
	{Slug: "tai-nghe", Name: "Tai nghe", Description: "Tai nghe gaming, mic rõ", SortOrder: 3},
	{Slug: "man-hinh", Name: "Màn hình", Description: "Màn hình tần số quét cao", SortOrder: 4},
	{Slug: "ghe", Name: "Ghế", Description: "Ghế gaming và công thái học", SortOrder: 5},
	{Slug: "lot-chuot", Name: "Lót chuột", Description: "Lót chuột control và speed", SortOrder: 6},
}

var seedSpecDefs = map[string][]Spec{
	"chuot": {
		{Key: "connection", Label: "Kết nối"}, {Key: "sensor_dpi", Label: "Cảm biến", Unit: "DPI"},
		{Key: "weight_g", Label: "Trọng lượng", Unit: "g"}, {Key: "polling_hz", Label: "Polling rate", Unit: "Hz"},
		{Key: "battery_h", Label: "Pin", Unit: "giờ"}, {Key: "shape", Label: "Dáng cầm"},
	},
	"ban-phim": {
		{Key: "layout", Label: "Layout"}, {Key: "switch_type", Label: "Switch"},
		{Key: "connection", Label: "Kết nối"}, {Key: "keycap", Label: "Keycap"},
		{Key: "polling_hz", Label: "Polling rate", Unit: "Hz"}, {Key: "battery_h", Label: "Pin", Unit: "giờ"},
	},
	"tai-nghe": {
		{Key: "connection", Label: "Kết nối"}, {Key: "driver_mm", Label: "Driver", Unit: "mm"},
		{Key: "microphone", Label: "Micro"}, {Key: "battery_h", Label: "Pin", Unit: "giờ"},
		{Key: "weight_g", Label: "Trọng lượng", Unit: "g"}, {Key: "surround", Label: "Âm thanh vòm"},
	},
	"man-hinh": {
		{Key: "size_inch", Label: "Kích thước", Unit: "inch"}, {Key: "resolution", Label: "Độ phân giải"},
		{Key: "refresh_hz", Label: "Tần số quét", Unit: "Hz"}, {Key: "panel", Label: "Tấm nền"},
		{Key: "response_ms", Label: "Thời gian đáp ứng", Unit: "ms"}, {Key: "ports", Label: "Cổng kết nối"},
	},
	"ghe": {
		{Key: "material", Label: "Chất liệu"}, {Key: "armrest", Label: "Tay vịn"},
		{Key: "recline_deg", Label: "Ngả lưng", Unit: "độ"}, {Key: "max_load_kg", Label: "Tải trọng", Unit: "kg"},
		{Key: "lumbar", Label: "Hỗ trợ thắt lưng"}, {Key: "warranty_years", Label: "Bảo hành", Unit: "năm"},
	},
	"lot-chuot": {
		{Key: "size", Label: "Kích thước"}, {Key: "material", Label: "Bề mặt"},
		{Key: "thickness_mm", Label: "Độ dày", Unit: "mm"}, {Key: "base", Label: "Đế"},
		{Key: "rgb", Label: "RGB"}, {Key: "surface_type", Label: "Kiểu bề mặt"},
	},
}

func sp(kv ...string) map[string]string {
	m := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return m
}

var seedProducts = []seedProduct{
	// Chuột
	{Slug: "chuot-forgelab-viper-lite", Name: "ForgeLab Viper Lite", Brand: "ForgeLab", Category: "chuot", Image: "/images/mouse-1.jpg",
		Desc: "Chuột không dây siêu nhẹ cho FPS, cảm biến ổn định, pin dài.", Suitable: "FPS, Valorant, CS2, tay vừa và nhỏ, thích chuột nhẹ", NotSuitable: "Tay rất lớn, thích chuột nặng đầm",
		Specs:    sp("connection", "Không dây 2.4GHz + USB-C", "sensor_dpi", "26000", "weight_g", "49", "polling_hz", "1000", "battery_h", "90", "shape", "Đối xứng"),
		Variants: []seedVariant{{"BLK", "Đen", 890000, 40}, {"WHT", "Trắng", 890000, 25}}},
	{Slug: "chuot-nexagear-pulse-pro", Name: "NexaGear Pulse Pro", Brand: "NexaGear", Category: "chuot", Image: "/images/mouse-2.jpg",
		Desc: "Chuột công thái học cho MOBA và làm việc, nhiều nút phụ.", Suitable: "MOBA, Liên Minh, làm việc + chơi, tay trung bình lớn", NotSuitable: "Người thuận tay trái",
		Specs:    sp("connection", "Không dây 2.4GHz + Bluetooth", "sensor_dpi", "18000", "weight_g", "82", "polling_hz", "1000", "battery_h", "120", "shape", "Công thái học phải"),
		Variants: []seedVariant{{"BLK", "Đen", 649000, 35}, {"GRY", "Xám", 649000, 18}}},
	{Slug: "chuot-pixelforge-dart", Name: "PixelForge Dart", Brand: "PixelForge", Category: "chuot", Image: "/images/mouse-3.jpg",
		Desc: "Chuột có dây giá tốt cho học sinh, sinh viên chơi game.", Suitable: "FPS ngân sách thấp, học tập, bàn nhỏ", NotSuitable: "Cần không dây, pin",
		Specs:    sp("connection", "Có dây USB", "sensor_dpi", "12000", "weight_g", "65", "polling_hz", "1000", "battery_h", "0", "shape", "Đối xứng"),
		Variants: []seedVariant{{"BLK", "Đen", 349000, 60}}},
	{Slug: "chuot-vortexlab-aero-x", Name: "VortexLab Aero X", Brand: "VortexLab", Category: "chuot", Image: "/images/mouse-4.jpg",
		Desc: "Chuột flagship polling 8000Hz, vỏ đục lỗ thoáng tay.", Suitable: "FPS thi đấu, thích polling cao, tay nhỏ", NotSuitable: "Ngân sách thấp, không thích lỗ trên vỏ",
		Specs:    sp("connection", "Không dây 2.4GHz", "sensor_dpi", "32000", "weight_g", "42", "polling_hz", "8000", "battery_h", "60", "shape", "Đối xứng"),
		Variants: []seedVariant{{"BLK", "Đen", 1890000, 15}, {"WHT", "Trắng", 1990000, 8}}},
	// Bàn phím
	{Slug: "phim-forgelab-k87", Name: "ForgeLab K87", Brand: "ForgeLab", Category: "ban-phim", Image: "/images/keyboard-1.jpg",
		Desc: "Phím cơ TKL gõ êm, hot-swap, hợp cả chơi game và code.", Suitable: "FPS, MOBA, lập trình, bàn vừa", NotSuitable: "Cần phím số riêng",
		Specs:    sp("layout", "TKL 87 phím", "switch_type", "Linear", "connection", "Không dây 2.4GHz + Bluetooth + USB-C", "keycap", "PBT double-shot", "polling_hz", "1000", "battery_h", "200"),
		Variants: []seedVariant{{"LIN", "Linear êm", 1290000, 30}, {"TAC", "Tactile nảy", 1290000, 22}}},
	{Slug: "phim-nexagear-k65-rapid", Name: "NexaGear K65 Rapid", Brand: "NexaGear", Category: "ban-phim", Image: "/images/keyboard-2.jpg",
		Desc: "Phím 65% switch từ tính rapid trigger cho FPS.", Suitable: "FPS, Valorant, bàn nhỏ, thích phản hồi nhanh", NotSuitable: "Gõ văn bản dài, cần F-row",
		Specs:    sp("layout", "65%", "switch_type", "Magnetic rapid trigger", "connection", "Có dây USB-C", "keycap", "PBT", "polling_hz", "8000", "battery_h", "0"),
		Variants: []seedVariant{{"BLK", "Đen", 1690000, 20}, {"WHT", "Trắng", 1690000, 12}}},
	{Slug: "phim-aeroform-office-75", Name: "AeroForm Office 75", Brand: "AeroForm", Category: "ban-phim", Image: "/images/keyboard-3.jpg",
		Desc: "Phím 75% yên tĩnh cho văn phòng và chơi nhẹ buổi tối.", Suitable: "Làm việc + chơi, văn phòng, gõ êm", NotSuitable: "Thi đấu FPS cần polling cao",
		Specs:    sp("layout", "75%", "switch_type", "Silent linear", "connection", "Bluetooth + USB-C", "keycap", "ABS", "polling_hz", "125", "battery_h", "300"),
		Variants: []seedVariant{{"GRY", "Xám", 790000, 28}}},
	{Slug: "phim-titanforge-fullsize", Name: "TitanForge Fullsize", Brand: "TitanForge", Category: "ban-phim", Image: "/images/keyboard-4.jpg",
		Desc: "Phím fullsize khung nhôm, đầy đủ phím số cho kế toán và game.", Suitable: "Làm việc số liệu, MOBA, RPG, bàn rộng", NotSuitable: "Bàn nhỏ dưới 100cm",
		Specs:    sp("layout", "Fullsize 104 phím", "switch_type", "Tactile", "connection", "Không dây 2.4GHz + USB-C", "keycap", "PBT double-shot", "polling_hz", "1000", "battery_h", "150"),
		Variants: []seedVariant{{"BLK", "Đen", 1490000, 16}}},
	// Tai nghe
	{Slug: "tai-nghe-forgelab-sonic", Name: "ForgeLab Sonic", Brand: "ForgeLab", Category: "tai-nghe", Image: "/images/headset-1.jpg",
		Desc: "Tai nghe không dây nghe bước chân rõ, mic tháo rời.", Suitable: "FPS, nghe bước chân, stream", NotSuitable: "Thích bass cực mạnh",
		Specs:    sp("connection", "Không dây 2.4GHz + Bluetooth", "driver_mm", "50", "microphone", "Tháo rời, khử ồn", "battery_h", "80", "weight_g", "280", "surround", "7.1 ảo"),
		Variants: []seedVariant{{"BLK", "Đen", 1590000, 26}, {"WHT", "Trắng", 1590000, 14}}},
	{Slug: "tai-nghe-nexagear-echo", Name: "NexaGear Echo", Brand: "NexaGear", Category: "tai-nghe", Image: "/images/headset-2.jpg",
		Desc: "Tai nghe có dây giá tốt, đệm tai êm đeo lâu.", Suitable: "MOBA, học online, ngân sách thấp", NotSuitable: "Cần không dây",
		Specs:    sp("connection", "Có dây 3.5mm", "driver_mm", "40", "microphone", "Cố định", "battery_h", "0", "weight_g", "240", "surround", "Stereo"),
		Variants: []seedVariant{{"BLK", "Đen", 549000, 45}}},
	{Slug: "tai-nghe-vortexlab-bassline", Name: "VortexLab Bassline", Brand: "VortexLab", Category: "tai-nghe", Image: "/images/headset-3.jpg",
		Desc: "Tai nghe bass sâu cho RPG, phim và nhạc.", Suitable: "RPG, nghe nhạc, xem phim, bass mạnh", NotSuitable: "FPS cần nghe chi tiết nhỏ",
		Specs:    sp("connection", "Bluetooth + USB-C", "driver_mm", "53", "microphone", "Ẩn trong thân", "battery_h", "60", "weight_g", "320", "surround", "7.1 ảo"),
		Variants: []seedVariant{{"BLK", "Đen", 1190000, 20}}},
	{Slug: "tai-nghe-pixelforge-air", Name: "PixelForge Air", Brand: "PixelForge", Category: "tai-nghe", Image: "/images/headset-4.jpg",
		Desc: "Tai nghe nhẹ 220g cho đeo cả ngày làm việc và chơi.", Suitable: "Làm việc + chơi, đeo lâu, họp online", NotSuitable: "Đầu rất lớn",
		Specs:    sp("connection", "Bluetooth + 2.4GHz", "driver_mm", "40", "microphone", "Gập lên tắt tiếng", "battery_h", "100", "weight_g", "220", "surround", "Stereo"),
		Variants: []seedVariant{{"GRY", "Xám", 990000, 32}, {"BLK", "Đen", 990000, 20}}},
	// Màn hình
	{Slug: "man-hinh-forgelab-24-180", Name: "ForgeLab 24F 180Hz", Brand: "ForgeLab", Category: "man-hinh", Image: "/images/monitor-1.jpg",
		Desc: "Màn 24 inch Full HD 180Hz cho FPS mượt mà.", Suitable: "FPS, Valorant, CS2, bàn nhỏ", NotSuitable: "Đồ họa cần màu chuẩn",
		Specs:    sp("size_inch", "24", "resolution", "1920x1080", "refresh_hz", "180", "panel", "Fast IPS", "response_ms", "1", "ports", "HDMI + DisplayPort"),
		Variants: []seedVariant{{"STD", "Bản tiêu chuẩn", 3290000, 18}}},
	{Slug: "man-hinh-nexagear-27-2k", Name: "NexaGear 27Q 2K 165Hz", Brand: "NexaGear", Category: "man-hinh", Image: "/images/monitor-2.jpg",
		Desc: "Màn 27 inch 2K cân bằng chơi game và làm việc.", Suitable: "MOBA, RPG, làm việc + chơi, code", NotSuitable: "GPU yếu kéo 2K FPS",
		Specs:    sp("size_inch", "27", "resolution", "2560x1440", "refresh_hz", "165", "panel", "IPS", "response_ms", "1", "ports", "HDMI + DisplayPort + USB-C"),
		Variants: []seedVariant{{"STD", "Bản tiêu chuẩn", 5490000, 12}, {"ADJ", "Chân nâng hạ", 5890000, 7}}},
	{Slug: "man-hinh-vortexlab-ultrawide", Name: "VortexLab UltraWide 34", Brand: "VortexLab", Category: "man-hinh", Image: "/images/monitor-3.jpg",
		Desc: "Màn ultrawide cong cho đua xe, RPG và đa nhiệm.", Suitable: "RPG, đua xe, đa nhiệm, stream", NotSuitable: "FPS thi đấu, bàn nhỏ",
		Specs:    sp("size_inch", "34", "resolution", "3440x1440", "refresh_hz", "144", "panel", "VA cong", "response_ms", "1", "ports", "HDMI + DisplayPort"),
		Variants: []seedVariant{{"STD", "Bản tiêu chuẩn", 8990000, 6}}},
	{Slug: "man-hinh-aeroform-27-office", Name: "AeroForm 27 Office", Brand: "AeroForm", Category: "man-hinh", Image: "/images/monitor-4.jpg",
		Desc: "Màn văn phòng 27 inch chống mỏi mắt, chân xoay dọc.", Suitable: "Làm việc, học tập, đọc tài liệu", NotSuitable: "Game FPS cần Hz cao",
		Specs:    sp("size_inch", "27", "resolution", "2560x1440", "refresh_hz", "75", "panel", "IPS", "response_ms", "4", "ports", "HDMI + USB-C"),
		Variants: []seedVariant{{"STD", "Bản tiêu chuẩn", 4290000, 15}}},
	// Ghế
	{Slug: "ghe-forgelab-throne", Name: "ForgeLab Throne", Brand: "ForgeLab", Category: "ghe", Image: "/images/chair-1.jpg",
		Desc: "Ghế gaming da PU, tay vịn 4D, ngả sâu nghỉ trưa.", Suitable: "Chơi game lâu, stream, dáng thể thao", NotSuitable: "Thích lưới thoáng mát",
		Specs:    sp("material", "Da PU", "armrest", "4D", "recline_deg", "165", "max_load_kg", "150", "lumbar", "Gối lưng rời", "warranty_years", "2"),
		Variants: []seedVariant{{"BLK", "Đen", 3990000, 10}, {"RED", "Đen đỏ", 4190000, 5}}},
	{Slug: "ghe-aeroform-ergo", Name: "AeroForm Ergo Mesh", Brand: "AeroForm", Category: "ghe", Image: "/images/chair-2.jpg",
		Desc: "Ghế công thái học lưới thoáng, đỡ thắt lưng tự chỉnh.", Suitable: "Làm việc + chơi, ngồi 8 tiếng, lưng nhạy cảm", NotSuitable: "Thích ghế gaming hầm hố",
		Specs:    sp("material", "Lưới mesh", "armrest", "3D", "recline_deg", "135", "max_load_kg", "120", "lumbar", "Tự chỉnh theo lưng", "warranty_years", "3"),
		Variants: []seedVariant{{"GRY", "Xám", 4690000, 9}}},
	{Slug: "ghe-nexagear-compact", Name: "NexaGear Compact", Brand: "NexaGear", Category: "ghe", Image: "/images/chair-3.jpg",
		Desc: "Ghế gọn cho phòng nhỏ, giá dễ tiếp cận.", Suitable: "Phòng nhỏ, sinh viên, ngân sách thấp", NotSuitable: "Người trên 100kg",
		Specs:    sp("material", "Vải lưới", "armrest", "2D", "recline_deg", "120", "max_load_kg", "100", "lumbar", "Đệm cố định", "warranty_years", "1"),
		Variants: []seedVariant{{"BLK", "Đen", 2190000, 14}}},
	{Slug: "ghe-titanforge-xl", Name: "TitanForge XL", Brand: "TitanForge", Category: "ghe", Image: "/images/chair-4.jpg",
		Desc: "Ghế bản rộng cho người to cao, khung thép chắc.", Suitable: "Người to cao, trên 90kg, ngồi lâu", NotSuitable: "Phòng rất nhỏ, người nhỏ",
		Specs:    sp("material", "Da PU cao cấp", "armrest", "4D", "recline_deg", "170", "max_load_kg", "180", "lumbar", "Gối lưng + gối đầu", "warranty_years", "3"),
		Variants: []seedVariant{{"BLK", "Đen", 5990000, 4}}},
	// Lót chuột
	{Slug: "lot-chuot-forgelab-control", Name: "ForgeLab Control XL", Brand: "ForgeLab", Category: "lot-chuot", Image: "/images/mousepad-1.jpg",
		Desc: "Lót vải control dừng chuột chính xác cho FPS.", Suitable: "FPS, sensitivity thấp, bàn rộng", NotSuitable: "Thích lướt siêu nhanh",
		Specs:    sp("size", "900x400mm", "material", "Vải control", "thickness_mm", "4", "base", "Cao su chống trượt", "rgb", "Không", "surface_type", "Control"),
		Variants: []seedVariant{{"XL", "XL 900x400", 390000, 50}, {"L", "L 450x400", 290000, 40}}},
	{Slug: "lot-chuot-vortexlab-speed", Name: "VortexLab Speed Glass", Brand: "VortexLab", Category: "lot-chuot", Image: "/images/mousepad-2.jpg",
		Desc: "Lót kính cường lực lướt nhanh, lau sạch dễ.", Suitable: "FPS sensitivity cao, thích speed", NotSuitable: "Không thích tiếng chuột trên kính",
		Specs:    sp("size", "500x500mm", "material", "Kính cường lực", "thickness_mm", "2", "base", "Silicone", "rgb", "Không", "surface_type", "Speed"),
		Variants: []seedVariant{{"STD", "500x500", 890000, 16}}},
	{Slug: "lot-chuot-pixelforge-deskmat", Name: "PixelForge Deskmat", Brand: "PixelForge", Category: "lot-chuot", Image: "/images/mousepad-3.jpg",
		Desc: "Deskmat phủ bàn, êm tay khi gõ phím cả ngày.", Suitable: "Làm việc + chơi, setup đẹp, bàn rộng", NotSuitable: "Bàn dưới 80cm",
		Specs:    sp("size", "900x400mm", "material", "Vải mịn", "thickness_mm", "3", "base", "Cao su", "rgb", "Không", "surface_type", "Cân bằng"),
		Variants: []seedVariant{{"GRY", "Xám", 349000, 38}, {"BLK", "Đen", 349000, 30}}},
	{Slug: "lot-chuot-nexagear-rgb", Name: "NexaGear RGB Pad", Brand: "NexaGear", Category: "lot-chuot", Image: "/images/mousepad-4.jpg",
		Desc: "Lót cứng viền RGB cho góc máy nổi bật buổi tối.", Suitable: "Setup RGB, stream, MOBA", NotSuitable: "Thích mặt vải mềm",
		Specs:    sp("size", "800x300mm", "material", "Nhựa cứng", "thickness_mm", "3", "base", "Cao su", "rgb", "Có, 14 chế độ", "surface_type", "Speed"),
		Variants: []seedVariant{{"STD", "800x300", 590000, 22}}},
}

// SeedDemo is idempotent: safe to run on every startup.
func (s *Store) SeedDemo(ctx context.Context) error {
	catIDs := map[string]int64{}
	for _, c := range seedCategories {
		var id int64
		err := s.Pool.QueryRow(ctx, `INSERT INTO categories(slug,name,description,sort_order) VALUES($1,$2,$3,$4)
			ON CONFLICT(slug) DO UPDATE SET name=EXCLUDED.name, description=EXCLUDED.description, sort_order=EXCLUDED.sort_order
			RETURNING id`, c.Slug, c.Name, c.Description, c.SortOrder).Scan(&id)
		if err != nil {
			return err
		}
		catIDs[c.Slug] = id
		for i, sd := range seedSpecDefs[c.Slug] {
			_, err := s.Pool.Exec(ctx, `INSERT INTO spec_definitions(category_id,key,label,unit,sort_order) VALUES($1,$2,$3,$4,$5)
				ON CONFLICT(category_id,key) DO UPDATE SET label=EXCLUDED.label, unit=EXCLUDED.unit, sort_order=EXCLUDED.sort_order`,
				id, sd.Key, sd.Label, sd.Unit, i)
			if err != nil {
				return err
			}
		}
	}
	catName := map[string]string{}
	for _, c := range seedCategories {
		catName[c.Slug] = c.Name
	}
	for _, p := range seedProducts {
		specText := []string{}
		for k, v := range p.Specs {
			specText = append(specText, k, v)
		}
		search := catalog.SearchText(p.Name, p.Brand, catName[p.Category], p.Category, p.Desc, p.Suitable, strings.Join(specText, " "))
		var pid int64
		err := s.Pool.QueryRow(ctx, `INSERT INTO products(category_id,slug,name,brand,description,suitable_for,not_suitable_for,warranty,origin_type,in_box,image_url,search_text)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,'chinh_hang',$9,$10,$11)
			ON CONFLICT(slug) DO UPDATE SET name=EXCLUDED.name, brand=EXCLUDED.brand, description=EXCLUDED.description,
			  suitable_for=EXCLUDED.suitable_for, not_suitable_for=EXCLUDED.not_suitable_for, image_url=EXCLUDED.image_url,
			  search_text=EXCLUDED.search_text, category_id=EXCLUDED.category_id
			RETURNING id`, catIDs[p.Category], p.Slug, p.Name, p.Brand, p.Desc, p.Suitable, p.NotSuitable,
			"Bảo hành 24 tháng tại GearForge", "Sản phẩm, cáp kết nối, sách hướng dẫn", p.Image, search).Scan(&pid)
		if err != nil {
			return err
		}
		for key, val := range p.Specs {
			_, err := s.Pool.Exec(ctx, `INSERT INTO product_spec_values(product_id,spec_definition_id,value)
				SELECT $1, id, $3 FROM spec_definitions WHERE category_id=$2 AND key=$4
				ON CONFLICT(product_id,spec_definition_id) DO UPDATE SET value=EXCLUDED.value`,
				pid, catIDs[p.Category], val, key)
			if err != nil {
				return err
			}
		}
		for _, v := range p.Variants {
			sku := strings.ToUpper(strings.ReplaceAll(p.Slug, "-", "")) + "-" + v.Suffix
			if len(sku) > 40 {
				sku = sku[:36] + "-" + v.Suffix
			}
			// DO NOTHING on conflict: never reset live stock/price on restart.
			_, err := s.Pool.Exec(ctx, `INSERT INTO product_variants(product_id,sku,name,price,compare_at_price,stock_on_hand)
				VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(sku) DO NOTHING`,
				pid, sku, v.Name, v.Price, v.Price*115/100, v.Stock)
			if err != nil {
				return err
			}
		}
	}
	// Vouchers (demo)
	vouchers := []Voucher{
		{Code: "GEAR10", Description: "Giảm 10% tối đa 200.000đ cho đơn từ 500.000đ (không áp phần flash sale)", Type: "percent", Value: 10, MaxDiscount: 200000, MinOrder: 500000, UsageLimit: 500},
		{Code: "FREESHIP", Description: "Giảm phí giao tối đa 40.000đ cho đơn từ 300.000đ", Type: "shipping", Value: 40000, MaxDiscount: 40000, MinOrder: 300000, UsageLimit: 1000},
		{Code: "SETUP500", Description: "Giảm 500.000đ cho đơn từ 5.000.000đ (không áp phần flash sale)", Type: "fixed", Value: 500000, MinOrder: 5000000, UsageLimit: 200},
	}
	for _, v := range vouchers {
		_, err := s.Pool.Exec(ctx, `INSERT INTO vouchers(code,description,type,value,max_discount,min_order,usage_limit)
			VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(code) DO NOTHING`,
			v.Code, v.Description, v.Type, v.Value, v.MaxDiscount, v.MinOrder, v.UsageLimit)
		if err != nil {
			return err
		}
	}
	// Flash sale: create one live window if none is currently active.
	var active int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM flash_sales WHERE is_active AND starts_at<=now() AND ends_at>now()`).Scan(&active); err != nil {
		return err
	}
	if active == 0 {
		now := time.Now()
		var fsID int64
		err := s.Pool.QueryRow(ctx, `INSERT INTO flash_sales(name,starts_at,ends_at) VALUES($1,$2,$3) RETURNING id`,
			"Flash Sale GearForge (demo)", now.Add(-time.Hour), now.Add(12*time.Hour)).Scan(&fsID)
		if err != nil {
			return err
		}
		flashSlugs := []struct {
			slug  string
			ratio int64 // sale price = price * ratio / 100
			quota int
		}{
			{"chuot-forgelab-viper-lite", 80, 20},
			{"phim-forgelab-k87", 85, 15},
			{"tai-nghe-nexagear-echo", 75, 30},
			{"lot-chuot-forgelab-control", 70, 40},
		}
		for _, f := range flashSlugs {
			_, err := s.Pool.Exec(ctx, `INSERT INTO flash_sale_items(flash_sale_id,variant_id,sale_price,quota)
				SELECT $1, v.id, v.price*$3/100, $4 FROM product_variants v JOIN products p ON p.id=v.product_id
				WHERE p.slug=$2 ORDER BY v.id LIMIT 1
				ON CONFLICT(flash_sale_id,variant_id) DO NOTHING`, fsID, f.slug, f.ratio, f.quota)
			if err != nil {
				return err
			}
		}
	}
	// Demo users
	demoUsers := []struct {
		email, name, phone, password string
		roles                        []string
	}{
		{"admin@gearforge.local", "Admin GearForge (demo)", "0900000001", "Admin@123456", []string{auth.RoleSuperAdmin}},
		{"customer@gearforge.local", "Khách demo", "0900000002", "Customer@123456", []string{auth.RoleCustomer}},
		{"warehouse@gearforge.local", "Kho demo", "0900000003", "Warehouse@123456", []string{auth.RoleWarehouse}},
	}
	for _, u := range demoUsers {
		hash, err := auth.HashPassword(u.password)
		if err != nil {
			return err
		}
		var uid int64
		err = s.Pool.QueryRow(ctx, `INSERT INTO users(email,password_hash,name,phone) VALUES($1,$2,$3,$4)
			ON CONFLICT(email) DO UPDATE SET name=EXCLUDED.name RETURNING id`,
			u.email, hash, u.name, u.phone).Scan(&uid)
		if err != nil {
			return fmt.Errorf("seed user %s: %w", u.email, err)
		}
		for _, r := range u.roles {
			if _, err := s.Pool.Exec(ctx, `INSERT INTO user_roles(user_id,role) VALUES($1,$2) ON CONFLICT DO NOTHING`, uid, r); err != nil {
				return err
			}
		}
	}
	return nil
}
