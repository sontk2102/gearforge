// Package promotions holds voucher and flash-sale pricing rules.
//
// Core rule (SPEC 4.3): a voucher never stacks on flash-sale items.
// The voucher discount base is only the non-flash portion of the cart.
// Minimum-order eligibility is checked against the merchandise total
// after flash discounts; shipping vouchers discount the shipping fee.
package promotions

import "time"

type Voucher struct {
	ID          int64
	Code        string
	Type        string // percent | fixed | shipping
	Value       int64  // percent (0-100) or fixed VND amount
	MaxDiscount int64  // cap, 0 = no cap
	MinOrder    int64
	StartsAt    *time.Time
	EndsAt      *time.Time
	UsageLimit  int // 0 = unlimited
	UsedCount   int
	IsActive    bool
}

type CartTotals struct {
	NonFlashTotal int64 // voucher discount base
	FlashTotal    int64 // already at sale price
	ShippingFee   int64
}

func (c CartTotals) MerchandiseTotal() int64 { return c.NonFlashTotal + c.FlashTotal }

type Result struct {
	Valid            bool
	Reason           string
	Discount         int64 // discount on merchandise
	ShippingDiscount int64
}

func (r Result) TotalDiscount() int64 { return r.Discount + r.ShippingDiscount }

// Evaluate checks a voucher against cart totals at time now.
func Evaluate(v Voucher, c CartTotals, now time.Time) Result {
	if !v.IsActive {
		return Result{Reason: "Mã giảm giá đã bị tắt"}
	}
	if v.StartsAt != nil && now.Before(*v.StartsAt) {
		return Result{Reason: "Mã giảm giá chưa bắt đầu"}
	}
	if v.EndsAt != nil && now.After(*v.EndsAt) {
		return Result{Reason: "Mã giảm giá đã hết hạn"}
	}
	if v.UsageLimit > 0 && v.UsedCount >= v.UsageLimit {
		return Result{Reason: "Mã giảm giá đã hết lượt sử dụng"}
	}
	if c.MerchandiseTotal() < v.MinOrder {
		return Result{Reason: "Đơn hàng chưa đạt giá trị tối thiểu của mã"}
	}
	switch v.Type {
	case "percent":
		if c.NonFlashTotal <= 0 {
			return Result{Reason: "Mã không áp dụng cho sản phẩm đang flash sale"}
		}
		d := c.NonFlashTotal * v.Value / 100
		if v.MaxDiscount > 0 && d > v.MaxDiscount {
			d = v.MaxDiscount
		}
		if d > c.NonFlashTotal {
			d = c.NonFlashTotal
		}
		return Result{Valid: true, Discount: d}
	case "fixed":
		if c.NonFlashTotal <= 0 {
			return Result{Reason: "Mã không áp dụng cho sản phẩm đang flash sale"}
		}
		d := v.Value
		if v.MaxDiscount > 0 && d > v.MaxDiscount {
			d = v.MaxDiscount
		}
		if d > c.NonFlashTotal {
			d = c.NonFlashTotal
		}
		return Result{Valid: true, Discount: d}
	case "shipping":
		d := c.ShippingFee
		if v.Value > 0 && d > v.Value {
			d = v.Value
		}
		if v.MaxDiscount > 0 && d > v.MaxDiscount {
			d = v.MaxDiscount
		}
		if d <= 0 {
			return Result{Reason: "Đơn hàng đã được miễn phí giao hàng"}
		}
		return Result{Valid: true, ShippingDiscount: d}
	default:
		return Result{Reason: "Loại mã giảm giá không hợp lệ"}
	}
}

// BestVoucher picks the valid voucher with the largest total discount.
func BestVoucher(vouchers []Voucher, c CartTotals, now time.Time) (Voucher, Result, bool) {
	var bestV Voucher
	var bestR Result
	found := false
	for _, v := range vouchers {
		r := Evaluate(v, c, now)
		if !r.Valid {
			continue
		}
		if !found || r.TotalDiscount() > bestR.TotalDiscount() {
			bestV, bestR, found = v, r, true
		}
	}
	return bestV, bestR, found
}

// FlashActive reports whether a flash sale window is live at server time now.
func FlashActive(startsAt, endsAt time.Time, isActive bool, now time.Time) bool {
	return isActive && !now.Before(startsAt) && now.Before(endsAt)
}

// FlashQty is how many units of a line may take the sale price.
func FlashQty(requested, quotaRemaining int) int {
	if requested <= 0 || quotaRemaining <= 0 {
		return 0
	}
	if requested < quotaRemaining {
		return requested
	}
	return quotaRemaining
}
