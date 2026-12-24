// Package checkout holds shipping-fee and total rules. The transactional
// placement itself lives in store (SQL) and is orchestrated by httpapi.
package checkout

// ShippingFee: flat tiers, free from 1,000,000 VND merchandise total.
func ShippingFee(merchandiseTotal int64) int64 {
	switch {
	case merchandiseTotal <= 0:
		return 0
	case merchandiseTotal >= 1_000_000:
		return 0
	case merchandiseTotal >= 500_000:
		return 20_000
	default:
		return 30_000
	}
}

// Total never goes below zero.
func Total(merchandise, voucherDiscount, shippingFee, shippingDiscount int64) int64 {
	t := merchandise - voucherDiscount + shippingFee - shippingDiscount
	if t < 0 {
		return 0
	}
	return t
}
