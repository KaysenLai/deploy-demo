package main

import (
	_ "embed"
	"flag"
	"log"
	"os"
	"strings"

	"boilerplate/database"
	"boilerplate/handlers"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/static"
)

//go:embed static/public/esa-static.txt
var staticDemo []byte

func defaultPort() string {
	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		if strings.HasPrefix(p, ":") {
			return p
		}
		return ":" + p
	}
	return ":3000"
}

var (
	port = flag.String("port", defaultPort(), "Port to listen on")
	prod = flag.Bool("prod", false, "Enable prefork in Production")
)

func main() {
	// Parse command-line flags
	flag.Parse()

	// Connected with database
	database.Connect()

	// Create fiber app
	app := fiber.New(fiber.Config{})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())

	// Create a /api/v1 endpoint
	v1 := app.Group("/api/v1")

	// Bind handlers
	v1.Get("/users", handlers.UserList)
	v1.Post("/users", handlers.UserCreate)

	// Mock endpoints (registered before the static wildcard)
	app.Get("/mock/sync", handlers.MockSync)
	app.Get("/mock/async", handlers.MockAsync)
	app.Get("/mock/items/:id", handlers.MockItem)

	// Streaming endpoint (registered before the static wildcard)
	app.Get("/stream", handlers.Stream)
	app.Get("/esa-static.txt", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
		return c.Send(staticDemo)
	})

	// Root route intentionally returns 404 (matches tested behavior)
	app.Get("/", handlers.NotFound)

	// Setup static files
	app.Get("/*", static.New("./static/public"))

	// Handle not founds
	app.Use(handlers.NotFound)

	// Listen on port 3000
	log.Fatal(app.Listen(*port, fiber.ListenConfig{EnablePrefork: *prod})) // go run app.go -port=:3000
}
