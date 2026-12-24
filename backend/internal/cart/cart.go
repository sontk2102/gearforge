// Package cart holds guest/member cart merge rules.
package cart

// MergeQuantities combines guest quantities into member quantities,
// capped per variant by available stock (cap <=0 means unavailable).
func MergeQuantities(member, guest, caps map[int64]int) map[int64]int {
	out := map[int64]int{}
	for id, q := range member {
		out[id] = q
	}
	for id, q := range guest {
		out[id] += q
	}
	for id, q := range out {
		if cap, ok := caps[id]; ok {
			if cap <= 0 {
				delete(out, id)
			} else if q > cap {
				out[id] = cap
			}
		}
		if q <= 0 {
			delete(out, id)
		}
	}
	return out
}
