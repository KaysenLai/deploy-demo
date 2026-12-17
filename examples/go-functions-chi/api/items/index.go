// api/items/index.go → /api/items
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

var indexRouter = func() chi.Router {
	r := chi.NewRouter()
	r.Get("/api/items", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]string{"1", "2", "3"})
	})
	return r
}()

func Index(w http.ResponseWriter, r *http.Request) {
	indexRouter.ServeHTTP(w, r)
}
