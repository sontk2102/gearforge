// Package reviews holds review validation rules.
package reviews

import "strings"

func ValidRating(r int) bool { return r >= 1 && r <= 5 }

func ValidBody(body string) bool {
	return len(strings.TrimSpace(body)) >= 3
}

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusHidden   = "hidden"
)
