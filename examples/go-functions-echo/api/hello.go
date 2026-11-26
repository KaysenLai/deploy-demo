// api/hello.go → /api/hello
package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

var e = func() *echo.Echo {
	e := echo.New()
	e.GET("/api/hello", func(c echo.Context) error {
		name := c.QueryParam("name")
		if name == "" {
			name = "world"
		}
		return c.JSON(http.StatusOK, map[string]string{"example": "go-functions-echo", "message": "hello, " + name})
	})
	return e
}()

func Handler(w http.ResponseWriter, r *http.Request) {
	e.ServeHTTP(w, r)
}
