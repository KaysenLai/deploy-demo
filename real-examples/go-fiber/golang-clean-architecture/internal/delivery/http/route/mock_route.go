package route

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

// setupMockRoute registers public in-memory mock endpoints using native Fiber routing.
func (c *RouteConfig) setupMockRoute() {
	c.App.Get("/mock/sync", mockSync)
	c.App.Get("/mock/async", mockAsync)
	c.App.Get("/mock/items/:id", mockItemByID)
}

func mockSync(ctx *fiber.Ctx) error {
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"mock":      "ok",
		"mode":      "sync",
		"framework": "fiber",
		"items":     mockItems,
	})
}

func mockAsync(ctx *fiber.Ctx) error {
	resultCh := make(chan mockTask, 1)
	go func() {
		time.Sleep(10 * time.Millisecond)
		resultCh <- mockTask{ID: 1, Status: "done"}
	}()

	task := <-resultCh
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"mock":      "ok",
		"mode":      "async",
		"framework": "fiber",
		"task":      task,
	})
}

func mockItemByID(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err == nil {
		for _, item := range mockItems {
			if item.ID == id {
				return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
					"mock":      "ok",
					"mode":      "sync",
					"framework": "fiber",
					"item":      item,
				})
			}
		}
	}
	return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"mock":      "ok",
		"mode":      "sync",
		"framework": "fiber",
		"error":     "item not found",
	})
}
