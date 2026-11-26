package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	// 平台到容器只有一层代理，不信任任意来源的 X-Forwarded-For
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatal(err)
	}

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"example": "go-gin", "mode": "framework"})
	})

	r.GET("/items/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"id": c.Param("id")})
	})

	r.POST("/echo", func(c *gin.Context) {
		var body any
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "request body must be JSON"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
			"query":  c.Request.URL.Query(),
			"body":   body,
		})
	})

	r.GET("/stream", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-store")
		seq := 0
		c.Stream(func(w io.Writer) bool {
			fmt.Fprintf(w, "data: {\"seq\":%d}\n\n", seq)
			seq++
			time.Sleep(200 * time.Millisecond)
			return seq < 3
		})
	})

	// 不传地址时 Gin 读取 PORT 环境变量
	log.Fatal(r.Run())
}
