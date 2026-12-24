package orders

import "testing"

func TestStateMachine(t *testing.T) {
	valid := [][2]string{
		{StatusPending, StatusPaid}, {StatusPending, StatusPacking}, {StatusPending, StatusCancelled},
		{StatusPaid, StatusPacking}, {StatusPaid, StatusCancelled},
		{StatusPacking, StatusShipping}, {StatusPacking, StatusCancelled},
		{StatusShipping, StatusDelivered}, {StatusDelivered, StatusReturned},
	}
	for _, tr := range valid {
		if !CanTransition(tr[0], tr[1]) {
			t.Errorf("expected %s -> %s valid", tr[0], tr[1])
		}
	}
	invalid := [][2]string{
		{StatusPending, StatusDelivered}, {StatusPending, StatusShipping},
		{StatusShipping, StatusCancelled}, {StatusDelivered, StatusCancelled},
		{StatusCancelled, StatusPending}, {StatusReturned, StatusDelivered},
		{StatusPaid, StatusDelivered}, {StatusPacking, StatusDelivered},
	}
	for _, tr := range invalid {
		if CanTransition(tr[0], tr[1]) {
			t.Errorf("expected %s -> %s invalid", tr[0], tr[1])
		}
	}
	if !CanCancel(StatusPacking) || CanCancel(StatusShipping) || CanCancel(StatusCancelled) {
		t.Error("CanCancel wrong")
	}
}
