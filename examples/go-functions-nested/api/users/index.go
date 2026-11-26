// api/users/index.go → /api/users
package handler

import (
	"net/http"

	"github.com/KaysenLai/deploy-demo/examples/go-functions-nested/internal/store"
)

func Index(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]int{"count": len(store.Users())})
}
