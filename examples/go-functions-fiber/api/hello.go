// api/hello.go → /api/hello
package handler

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

var app = func() *fiber.App {
	app := fiber.New()
	app.Get("/api/hello", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"example": "go-functions-fiber", "message": "hello, " + c.Query("name", "world")})
	})
	return app
}()

// Fiber 基于 fasthttp 而非 net/http，需要经 adaptor 转换
var handler = adaptor.FiberApp(app)

func Handler(w http.ResponseWriter, r *http.Request) {
	handler(w, r)
}
