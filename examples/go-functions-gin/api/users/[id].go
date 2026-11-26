// api/users/[id].go → /api/users/:id
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var engine = func() *gin.Engine {
	r := gin.New()
	// 路径原样透传，Gin 路由写成完整路径并自行解析 :id；平台同时把 id 注入了 query
	r.GET("/api/users/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "query_id": c.Query("id")})
	})
	return r
}()

func Handler(w http.ResponseWriter, r *http.Request) {
	engine.ServeHTTP(w, r)
}
