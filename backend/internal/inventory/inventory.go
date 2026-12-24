// Package inventory: three-layer stock (on_hand / reserved / available).
package inventory

func Available(onHand, reserved int) int {
	a := onHand - reserved
	if a < 0 {
		return 0
	}
	return a
}

func IsLowStock(onHand, reserved int) bool {
	return Available(onHand, reserved) <= 5
}
