package handlers

import (
	"bufio"
	"fmt"
	"strconv"
	"time"

	"boilerplate/database"
	"boilerplate/models"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
)

// UserList returns a list of users
func UserList(c fiber.Ctx) error {
	users := database.Get()

	return c.JSON(fiber.Map{
		"success": true,
		"users":   users,
	})
}

// UserCreate registers a user
func UserCreate(c fiber.Ctx) error {
	user := &models.User{
		// Note: when writing to external database,
		// we can simply use - Name: c.FormValue("user")
		Name: utils.CopyString(c.FormValue("user")),
	}
	database.Insert(user)

	return c.JSON(fiber.Map{
		"success": true,
		"user":    user,
	})
}

// NotFound returns custom 404 page
func NotFound(c fiber.Ctx) error {
	return c.Status(404).SendFile("./static/private/404.html")
}

// Stream writes server-sent events with configurable chunk count and delay
func Stream(c fiber.Ctx) error {
	const (
		defaultChunks  = 5
		minChunks      = 1
		maxChunks      = 20
		defaultDelayMs = 250
		minDelayMs     = 0
		maxDelayMs     = 1000
	)

	chunks := defaultChunks
	if raw := c.Query("chunks"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			chunks = n
		}
	}
	if chunks < minChunks {
		chunks = minChunks
	} else if chunks > maxChunks {
		chunks = maxChunks
	}

	delayMs := defaultDelayMs
	if raw := c.Query("delay_ms"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			delayMs = n
		}
	}
	if delayMs < minDelayMs {
		delayMs = minDelayMs
	} else if delayMs > maxDelayMs {
		delayMs = maxDelayMs
	}

	c.Status(fiber.StatusOK)
	c.Set(fiber.HeaderContentType, "text/event-stream")
	c.Set(fiber.HeaderCacheControl, "no-cache")
	c.Set("X-Accel-Buffering", "no")

	c.RequestCtx().SetBodyStreamWriter(func(w *bufio.Writer) {
		for i := 1; i <= chunks; i++ {
			fmt.Fprintf(w, "data: {\"index\":%d,\"total\":%d}\n\n", i, chunks)
			_ = w.Flush()
			if i < chunks {
				time.Sleep(time.Duration(delayMs) * time.Millisecond)
			}
		}
	})

	return nil
}
