package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

const (
	demo     = "go-echo"
	greeting = "Hello from the ESA Python/Go MVP (Echo)."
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
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	addr := net.JoinHostPort("0.0.0.0", port)

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set("Cache-Control", "no-store")
			return next(c)
		}
	})

	e.GET("/healthz", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.GET("/hello", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"demo":     demo,
			"build_id": buildID,
			"greeting": greeting,
		})
	})

	e.POST("/echo", func(c echo.Context) error {
		var body any
		if err := c.Bind(&body); err != nil {
			body = nil
		}
		return c.JSON(http.StatusOK, map[string]any{"received": body})
	})

	log.Printf("starting %s listening on %s, build_id=%s", demo, addr, buildID)
	if err := e.Start(addr); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
