// api/users.go → /api/users
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var users = []gin.H{{"id": "1", "name": "alice"}, {"id": "2", "name": "bob"}}

var engine = func() *gin.Engine {
	r := gin.New()
	// 平台不剥离前缀，Gin 路由要写完整路径
	r.GET("/api/users", func(c *gin.Context) {
		c.JSON(http.StatusOK, users)
	})
	r.POST("/api/users", func(c *gin.Context) {
		var user gin.H
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "request body must be JSON"})
			return
		}
		c.JSON(http.StatusCreated, user)
	})
	return r
}()

func Handler(w http.ResponseWriter, r *http.Request) {
	engine.ServeHTTP(w, r)
}
