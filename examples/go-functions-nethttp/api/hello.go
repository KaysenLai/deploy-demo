// api/hello.go → /api/hello
package handler

import (
	"encoding/json"
	"net/http"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "world"
		}
		json.NewEncoder(w).Encode(map[string]string{"message": "hello, " + name})
	case http.MethodPost:
		w.Header().Set("Content-Type", "application/json")
		var body any
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "request body must be JSON"})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"method": r.Method, "body": body})
	default:
		w.Header().Set("Allow", "GET, POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
