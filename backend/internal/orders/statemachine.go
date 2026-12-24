// Package orders holds the order state machine (SPEC 4.8).
package orders

const (
	StatusPending   = "pending"
	StatusPaid      = "paid"
	StatusPacking   = "packing"
	StatusShipping  = "shipping"
	StatusDelivered = "delivered"
	StatusCancelled = "cancelled"
	StatusReturned  = "returned"
)

var transitions = map[string][]string{
	StatusPending:   {StatusPaid, StatusPacking, StatusCancelled},
	StatusPaid:      {StatusPacking, StatusCancelled},
	StatusPacking:   {StatusShipping, StatusCancelled},
	StatusShipping:  {StatusDelivered},
	StatusDelivered: {StatusReturned},
	StatusCancelled: {},
	StatusReturned:  {},
}

func ValidStatus(s string) bool {
	_, ok := transitions[s]
	return ok
}

func CanTransition(from, to string) bool {
	for _, t := range transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

func CanCancel(status string) bool {
	return CanTransition(status, StatusCancelled)
}

func NextStatuses(from string) []string {
	out := make([]string, len(transitions[from]))
	copy(out, transitions[from])
	return out
}
