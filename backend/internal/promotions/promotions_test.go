package promotions

import (
	"testing"
	"time"
)

func TestVoucherDoesNotStackOnFlashSale(t *testing.T) {
	now := time.Now()
	gear10 := Voucher{Code: "GEAR10", Type: "percent", Value: 10, MaxDiscount: 200000, MinOrder: 500000, IsActive: true}
	// Cart: 800k flash + 400k regular. Discount = 10% of 400k = 40k only.
	res := Evaluate(gear10, CartTotals{FlashTotal: 800000, NonFlashTotal: 400000, ShippingFee: 20000}, now)
	if !res.Valid || res.Discount != 40000 {
		t.Fatalf("expected discount 40000 on non-flash only, got %+v", res)
	}
	// All-flash cart: percent voucher must be rejected.
	res = Evaluate(gear10, CartTotals{FlashTotal: 900000, NonFlashTotal: 0}, now)
	if res.Valid {
		t.Fatalf("voucher must not apply to all-flash cart, got %+v", res)
	}
	// Cap applies.
	res = Evaluate(gear10, CartTotals{NonFlashTotal: 5000000}, now)
	if res.Discount != 200000 {
		t.Fatalf("expected cap 200000, got %d", res.Discount)
	}
	// Below min order.
	res = Evaluate(gear10, CartTotals{NonFlashTotal: 400000}, now)
	if res.Valid {
		t.Fatalf("below min order must be invalid")
	}
}

func TestShippingAndFixedVouchers(t *testing.T) {
	now := time.Now()
	freeship := Voucher{Code: "FREESHIP", Type: "shipping", Value: 40000, MaxDiscount: 40000, MinOrder: 300000, IsActive: true}
	res := Evaluate(freeship, CartTotals{FlashTotal: 500000, ShippingFee: 30000}, now)
	if !res.Valid || res.ShippingDiscount != 30000 || res.Discount != 0 {
		t.Fatalf("freeship: %+v", res)
	}
	setup := Voucher{Code: "SETUP500", Type: "fixed", Value: 500000, MinOrder: 5000000, IsActive: true}
	res = Evaluate(setup, CartTotals{FlashTotal: 4000000, NonFlashTotal: 2000000}, now)
	if !res.Valid || res.Discount != 500000 {
		t.Fatalf("setup500: %+v", res)
	}
	// Fixed voucher cannot exceed non-flash portion.
	res = Evaluate(setup, CartTotals{FlashTotal: 4900000, NonFlashTotal: 200000}, now)
	if res.Discount != 200000 {
		t.Fatalf("fixed capped by non-flash, got %d", res.Discount)
	}
}

func TestVoucherWindowAndUsage(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Hour)
	v := Voucher{Code: "X", Type: "percent", Value: 10, IsActive: true, EndsAt: &past}
	if Evaluate(v, CartTotals{NonFlashTotal: 1000000}, now).Valid {
		t.Fatal("expired voucher must be invalid")
	}
	v = Voucher{Code: "X", Type: "percent", Value: 10, IsActive: true, UsageLimit: 5, UsedCount: 5}
	if Evaluate(v, CartTotals{NonFlashTotal: 1000000}, now).Valid {
		t.Fatal("exhausted voucher must be invalid")
	}
}

func TestBestVoucherAndFlashQty(t *testing.T) {
	now := time.Now()
	vouchers := []Voucher{
		{Code: "GEAR10", Type: "percent", Value: 10, MaxDiscount: 200000, MinOrder: 500000, IsActive: true},
		{Code: "FREESHIP", Type: "shipping", Value: 40000, MaxDiscount: 40000, MinOrder: 300000, IsActive: true},
	}
	best, res, ok := BestVoucher(vouchers, CartTotals{NonFlashTotal: 1000000, ShippingFee: 0}, now)
	if !ok || best.Code != "GEAR10" || res.Discount != 100000 {
		t.Fatalf("best=%s res=%+v", best.Code, res)
	}
	if FlashQty(5, 3) != 3 || FlashQty(2, 3) != 2 || FlashQty(2, 0) != 0 {
		t.Fatal("FlashQty wrong")
	}
	if !FlashActive(now.Add(-time.Hour), now.Add(time.Hour), true, now) {
		t.Fatal("flash should be active")
	}
	if FlashActive(now.Add(time.Hour), now.Add(2*time.Hour), true, now) {
		t.Fatal("future flash must not be active")
	}
}
