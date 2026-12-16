// api/users/list.go → /api/users/list
package handler

import (
	"net/http"

	"github.com/KaysenLai/deploy-demo/examples/go-functions-nested/internal/httpx"
	"github.com/KaysenLai/deploy-demo/examples/go-functions-nested/internal/store"
)

func List(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, store.Users())
}
