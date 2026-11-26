package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// 不要开启 Prefork：会 fork 多个进程，违反“一个容器一个进程”
	app := fiber.New(fiber.Config{ProxyHeader: fiber.HeaderXForwardedFor})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"example": "go-fiber", "mode": "framework"})
	})

	app.Get("/items/:id", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"id": c.Params("id")})
	})

	app.Post("/echo", func(c *fiber.Ctx) error {
		var body any
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "request body must be JSON"})
		}
		return c.JSON(fiber.Map{
			"method": c.Method(),
			"path":   c.Path(),
			"query":  c.Queries(),
			"body":   body,
		})
	})

	// Fiber 基于 fasthttp，流式响应用 SetBodyStreamWriter，而不是 http.Flusher
	app.Get("/stream", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "text/event-stream")
		c.Set(fiber.HeaderCacheControl, "no-store")
		c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
			for seq := 0; seq < 3; seq++ {
				fmt.Fprintf(w, "data: {\"seq\":%d}\n\n", seq)
				w.Flush()
				time.Sleep(200 * time.Millisecond)
			}
		})
		return nil
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Fatal(app.Listen(":" + port))
}
