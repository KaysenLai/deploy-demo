package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	e.HideBanner = true
	// 从 X-Forwarded-For 取客户端 IP
	e.IPExtractor = echo.ExtractIPFromXFFHeader()

	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"example": "go-echo", "mode": "framework"})
	})

	e.GET("/items/:id", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"id": c.Param("id")})
	})

	e.POST("/echo", func(c echo.Context) error {
		var body any
		if err := json.NewDecoder(http.MaxBytesReader(c.Response(), c.Request().Body, 1<<20)).Decode(&body); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "request body must be JSON"})
		}
		return c.JSON(http.StatusOK, map[string]any{
			"method": c.Request().Method,
			"path":   c.Request().URL.Path,
			"query":  c.QueryParams(),
			"body":   body,
		})
	})

	e.GET("/stream", func(c echo.Context) error {
		res := c.Response()
		res.Header().Set(echo.HeaderContentType, "text/event-stream")
		res.Header().Set(echo.HeaderCacheControl, "no-store")
		res.WriteHeader(http.StatusOK)
		for seq := 0; seq < 3; seq++ {
			fmt.Fprintf(res, "data: {\"seq\":%d}\n\n", seq)
			res.Flush()
			time.Sleep(200 * time.Millisecond)
		}
		return nil
	})

	// e.Start 必须显式传入 ":"+PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
