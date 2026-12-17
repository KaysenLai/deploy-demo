// api/items/[id].go → /api/items/:id
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

var itemRouter = func() chi.Router {
	r := chi.NewRouter()
	// 路径原样透传，Chi 路由写完整路径并自行解析 {id}；平台同时把 id 注入了 query
	r.Get("/api/items/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"id": chi.URLParam(r, "id"), "query_id": r.URL.Query().Get("id")})
	})
	return r
}()

func Handler(w http.ResponseWriter, r *http.Request) {
	itemRouter.ServeHTTP(w, r)
}
