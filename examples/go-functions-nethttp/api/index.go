// api/index.go → /api
package handler

import (
	"encoding/json"
	"net/http"
)

// 与 hello.go 同包同名：直接 go build 会报重复定义，平台构建时用 go/ast 改名后合并编译
func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"example": "go-functions-nethttp",
		"route":   "/api",
		"path":    r.URL.Path,
	})
}
