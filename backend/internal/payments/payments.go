// Package payments simulates payment. No real money is ever charged.
package payments

import "strings"

const SimulatedNote = "Thanh toán giả lập, không thu tiền thật"

func NormalizeMethod(m string) string {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case "cod", "cash", "":
		return "cod"
	case "vietqr", "qr", "bank", "bank_transfer":
		return "vietqr"
	case "ewallet", "e-wallet", "wallet", "momo", "zalopay":
		return "ewallet"
	default:
		return strings.ToLower(strings.TrimSpace(m))
	}
}

func ValidMethod(m string) bool {
	switch NormalizeMethod(m) {
	case "cod", "vietqr", "ewallet":
		return true
	}
	return false
}

// Simulate returns (paymentStatus, orderStatus) for a fresh order.
// COD stays unpaid until delivery; prepaid methods succeed unless the
// caller explicitly simulates a failure (demo/testing hook).
func Simulate(method string, simulateFailure bool) (string, string) {
	if NormalizeMethod(method) == "cod" {
		return "unpaid", "pending"
	}
	if simulateFailure {
		return "failed", "pending"
	}
	return "paid", "paid"
}
