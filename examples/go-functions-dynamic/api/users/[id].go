// api/users/[id].go → /api/users/:id
package handler

import (
	"encoding/json"
	"net/http"
)

// 路由参数注入 query。Go 只支持方括号文件名，不支持 [id]/ 这样的方括号目录
func ByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"route": "/api/users/[id]",
		"path":  r.URL.Path,
		"id":    r.URL.Query().Get("id"),
	})
}
