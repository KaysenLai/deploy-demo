package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	demo     = "go-gin"
	greeting = "Hello from the ESA Python/Go MVP (Gin)."
	addr     = "0.0.0.0:3000"
)

func readBuildID() string {
	if exe, err := os.Executable(); err == nil {
		data, readErr := os.ReadFile(filepath.Join(filepath.Dir(exe), "build_id.txt"))
		if readErr == nil {
			if v := strings.TrimSpace(string(data)); v != "" {
				return v
			}
		}
	}
	if v := os.Getenv("BUILD_ID"); v != "" {
		return v
	}
	return "local-dev"
}

func main() {
	buildID := readBuildID()

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"demo":     demo,
			"build_id": buildID,
			"greeting": greeting,
		})
	})

	r.POST("/echo", func(c *gin.Context) {
		var body any
		if err := c.ShouldBindJSON(&body); err != nil {
			body = nil
		}
		c.JSON(http.StatusOK, gin.H{"received": body})
	})

	log.Printf("starting %s listening on %s, build_id=%s", demo, addr, buildID)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
