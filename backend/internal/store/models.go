package store

import "time"

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	Phone        string    `json:"phone"`
	Roles        []string  `json:"roles"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	PasswordHash string    `json:"-"`
}

type Category struct {
	ID           int64  `json:"id"`
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	SortOrder    int    `json:"sort_order"`
	ProductCount int    `json:"product_count,omitempty"`
}

type Variant struct {
	ID             int64  `json:"id"`
	ProductID      int64  `json:"product_id"`
	SKU            string `json:"sku"`
	Name           string `json:"name"`
	Price          int64  `json:"price"`
	CompareAtPrice int64  `json:"compare_at_price,omitempty"`
	StockOnHand    int    `json:"stock_on_hand"`
	StockReserved  int    `json:"stock_reserved"`
	Available      int    `json:"available"`
	InStock        bool   `json:"in_stock"`
	IsActive       bool   `json:"is_active"`
	// Current flash sale, if any
	FlashPrice     *int64     `json:"flash_price,omitempty"`
	FlashQuotaLeft *int       `json:"flash_quota_left,omitempty"`
	FlashEndsAt    *time.Time `json:"flash_ends_at,omitempty"`
}

type Spec struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Unit  string `json:"unit,omitempty"`
	Value string `json:"value"`
}

type Product struct {
	ID             int64     `json:"id"`
	Slug           string    `json:"slug"`
	Name           string    `json:"name"`
	Brand          string    `json:"brand"`
	CategoryID     int64     `json:"category_id"`
	CategorySlug   string    `json:"category_slug"`
	CategoryName   string    `json:"category_name"`
	Description    string    `json:"description"`
	SuitableFor    string    `json:"suitable_for"`
	NotSuitableFor string    `json:"not_suitable_for"`
	Warranty       string    `json:"warranty"`
	OriginType     string    `json:"origin_type"`
	InBox          string    `json:"in_box"`
	ImageURL       string    `json:"image_url"`
	IsActive       bool      `json:"is_active"`
	MinPrice       int64     `json:"min_price"`
	MaxPrice       int64     `json:"max_price"`
	Available      int       `json:"available"`
	InStock        bool      `json:"in_stock"`
	Rating         float64   `json:"rating"`
	ReviewCount    int       `json:"review_count"`
	SoldCount      int       `json:"sold_count"`
	Variants       []Variant `json:"variants,omitempty"`
	Specs          []Spec    `json:"specs,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	SearchText     string    `json:"-"`
}

type CartItem struct {
	VariantID      int64  `json:"variant_id"`
	ProductID      int64  `json:"product_id"`
	ProductSlug    string `json:"product_slug"`
	ProductName    string `json:"product_name"`
	VariantName    string `json:"variant_name"`
	SKU            string `json:"sku"`
	ImageURL       string `json:"image_url"`
	Price          int64  `json:"price"`
	FlashPrice     *int64 `json:"flash_price,omitempty"`
	EffectivePrice int64  `json:"effective_price"`
	Quantity       int    `json:"quantity"`
	Available      int    `json:"available"`
	LineTotal      int64  `json:"line_total"`
}

type Cart struct {
	ID          int64      `json:"id"`
	Token       string     `json:"cart_token,omitempty"`
	Items       []CartItem `json:"items"`
	Subtotal    int64      `json:"subtotal"`
	ShippingFee int64      `json:"shipping_fee"`
	Total       int64      `json:"total"`
	ItemCount   int        `json:"item_count"`
}

type Voucher struct {
	ID          int64      `json:"id"`
	Code        string     `json:"code"`
	Description string     `json:"description"`
	Type        string     `json:"type"`
	Value       int64      `json:"value"`
	MaxDiscount int64      `json:"max_discount"`
	MinOrder    int64      `json:"min_order"`
	StartsAt    *time.Time `json:"starts_at,omitempty"`
	EndsAt      *time.Time `json:"ends_at,omitempty"`
	UsageLimit  int        `json:"usage_limit"`
	UsedCount   int        `json:"used_count"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
}

type FlashSaleItem struct {
	ID          int64  `json:"id"`
	VariantID   int64  `json:"variant_id"`
	ProductID   int64  `json:"product_id"`
	ProductSlug string `json:"product_slug"`
	ProductName string `json:"product_name"`
	VariantName string `json:"variant_name"`
	SKU         string `json:"sku"`
	ImageURL    string `json:"image_url"`
	Price       int64  `json:"price"`
	SalePrice   int64  `json:"sale_price"`
	Quota       int    `json:"quota"`
	SoldCount   int    `json:"sold_count"`
	QuotaLeft   int    `json:"quota_left"`
	Available   int    `json:"available"`
}

type FlashSale struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	StartsAt  time.Time       `json:"starts_at"`
	EndsAt    time.Time       `json:"ends_at"`
	IsActive  bool            `json:"is_active"`
	ServerNow time.Time       `json:"server_now,omitempty"`
	Items     []FlashSaleItem `json:"items,omitempty"`
}

type OrderItem struct {
	ID             int64  `json:"id"`
	VariantID      *int64 `json:"variant_id,omitempty"`
	ProductID      *int64 `json:"product_id,omitempty"`
	ProductName    string `json:"product_name"`
	VariantName    string `json:"variant_name"`
	SKU            string `json:"sku"`
	ImageURL       string `json:"image_url"`
	UnitPrice      int64  `json:"unit_price"`
	EffectivePrice int64  `json:"effective_price"`
	IsFlashSale    bool   `json:"is_flash_sale"`
	Quantity       int    `json:"quantity"`
	LineTotal      int64  `json:"line_total"`
}

type TimelineEntry struct {
	Status     string    `json:"status"`
	Actor      string    `json:"actor"`
	Reason     string    `json:"reason"`
	IsInternal bool      `json:"is_internal,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type Order struct {
	ID               int64           `json:"id"`
	Code             string          `json:"code"`
	UserID           *int64          `json:"user_id,omitempty"`
	CustomerName     string          `json:"customer_name"`
	CustomerPhone    string          `json:"customer_phone"`
	CustomerEmail    string          `json:"customer_email"`
	ShippingAddress  string          `json:"shipping_address"`
	Note             string          `json:"note"`
	Status           string          `json:"status"`
	PaymentMethod    string          `json:"payment_method"`
	PaymentStatus    string          `json:"payment_status"`
	PaymentNote      string          `json:"payment_note"`
	Subtotal         int64           `json:"subtotal"`
	FlashDiscount    int64           `json:"flash_discount"`
	VoucherCode      string          `json:"voucher_code,omitempty"`
	VoucherDiscount  int64           `json:"voucher_discount"`
	ShippingFee      int64           `json:"shipping_fee"`
	ShippingDiscount int64           `json:"shipping_discount"`
	Total            int64           `json:"total"`
	Items            []OrderItem     `json:"items,omitempty"`
	Timeline         []TimelineEntry `json:"timeline,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type Review struct {
	ID               int64     `json:"id"`
	UserID           int64     `json:"user_id"`
	UserName         string    `json:"user_name"`
	ProductID        int64     `json:"product_id"`
	ProductName      string    `json:"product_name,omitempty"`
	OrderID          int64     `json:"order_id"`
	OrderCode        string    `json:"order_code,omitempty"`
	Rating           int       `json:"rating"`
	Title            string    `json:"title"`
	Body             string    `json:"body"`
	Status           string    `json:"status"`
	ModerationReason string    `json:"moderation_reason,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}
