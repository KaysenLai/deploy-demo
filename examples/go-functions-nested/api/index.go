// api/index.go → /api
package handler

import (
	"encoding/json"
	"net/http"
)

func Index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"example": "go-functions-nested",
		"routes":  []string{"/api", "/api/users", "/api/users/list", "/api/orders/create"},
	})
}
