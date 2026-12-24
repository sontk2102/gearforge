package httpapi

import (
	"encoding/json"
	"net/http"

	"gearforge/backend/internal/platform"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeData returns the object fields at top level and under "data",
// so clients can use either convention.
func writeData(w http.ResponseWriter, status int, v any) {
	raw, err := json.Marshal(v)
	if err != nil {
		writeJSON(w, status, map[string]any{"data": v})
		return
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		writeJSON(w, status, map[string]any{"data": v})
		return
	}
	m["data"] = v
	writeJSON(w, status, m)
}

func writeList(w http.ResponseWriter, items any, total, page, size int) {
	writeJSON(w, http.StatusOK, map[string]any{
		"data": items, "items": items, "total": total, "page": page, "page_size": size,
	})
}

func writeError(w http.ResponseWriter, err error) {
	ae := platform.AsAPIError(err)
	writeJSON(w, ae.Status, map[string]any{
		"error": map[string]any{"code": ae.Code, "message": ae.Message},
	})
}

func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err := dec.Decode(v); err != nil {
		return platform.BadRequest("Dữ liệu JSON không hợp lệ")
	}
	return nil
}
