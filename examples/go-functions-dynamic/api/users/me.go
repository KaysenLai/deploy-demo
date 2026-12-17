// api/users/me.go → /api/users/me（静态段优先于 [id]）
package handler

import (
	"encoding/json"
	"net/http"
)

func Me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"route": "/api/users/me", "user": "me"})
}
