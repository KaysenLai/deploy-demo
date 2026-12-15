package router

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type mockItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type mockTask struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

var mockItems = []mockItem{
	{ID: 1, Name: "mock-item-1"},
	{ID: 2, Name: "mock-item-2"},
	{ID: 3, Name: "mock-item-3"},
}

// MockRoutes registers public in-memory mock endpoints using native Fiber routing.
func MockRoutes(app *fiber.App) {
	app.Get("/mock/sync", mockSync)
	app.Get("/mock/async", mockAsync)
	app.Get("/mock/items/:id", mockItemByID)
}

func mockSync(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"mock":      "ok",
		"mode":      "sync",
		"framework": "fiber",
		"items":     mockItems,
	})
}

func mockAsync(c *fiber.Ctx) error {
	resultCh := make(chan mockTask, 1)
	go func() {
		time.Sleep(10 * time.Millisecond)
		resultCh <- mockTask{ID: 1, Status: "done"}
	}()

	task := <-resultCh
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"mock":      "ok",
		"mode":      "async",
		"framework": "fiber",
		"task":      task,
	})
}

func mockItemByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"mock":      "ok",
			"mode":      "sync",
			"framework": "fiber",
			"error":     "item not found",
		})
	}
	for _, item := range mockItems {
		if item.ID == id {
			return c.Status(fiber.StatusOK).JSON(fiber.Map{
				"mock":      "ok",
				"mode":      "sync",
				"framework": "fiber",
				"item":      item,
			})
		}
	}
	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"mock":      "ok",
		"mode":      "sync",
		"framework": "fiber",
		"error":     "item not found",
	})
}
