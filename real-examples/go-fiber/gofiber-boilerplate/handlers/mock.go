package handlers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
)

// mockItem is the in-memory mock item shape shared by the mock endpoints.
type mockItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var mockItems = []mockItem{
	{ID: 1, Name: "mock-item-1"},
	{ID: 2, Name: "mock-item-2"},
	{ID: 3, Name: "mock-item-3"},
}

// MockSync returns a static in-memory mock payload synchronously.
func MockSync(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"mock":      "ok",
		"mode":      "sync",
		"framework": "fiber",
		"items":     mockItems,
	})
}

type mockTask struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

// MockAsync computes the mock task in a goroutine and sends it back over a channel.
func MockAsync(c fiber.Ctx) error {
	resultCh := make(chan mockTask, 1)

	go func() {
		// Simulate asynchronous work; the result is handed off via channel.
		time.Sleep(10 * time.Millisecond)
		resultCh <- mockTask{ID: 1, Status: "done"}
	}()

	task := <-resultCh

	return c.JSON(fiber.Map{
		"mock":      "ok",
		"mode":      "async",
		"framework": "fiber",
		"task":      task,
	})
}

// MockItem returns one mock item by route param :id.
func MockItem(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"mock":  "ok",
			"error": "mock item not found",
		})
	}
	for _, item := range mockItems {
		if item.ID == id {
			return c.JSON(fiber.Map{
				"mock":      "ok",
				"mode":      "sync",
				"framework": "fiber",
				"item":      item,
			})
		}
	}
	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"mock":  "ok",
		"error": "mock item not found",
	})
}
