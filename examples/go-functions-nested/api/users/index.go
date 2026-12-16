// api/users/index.go → /api/users
package handler

import (
	"net/http"

	"github.com/KaysenLai/deploy-demo/examples/go-functions-nested/internal/httpx"
	"github.com/KaysenLai/deploy-demo/examples/go-functions-nested/internal/store"
)

func Index(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]int{"count": len(store.Users())})
}
