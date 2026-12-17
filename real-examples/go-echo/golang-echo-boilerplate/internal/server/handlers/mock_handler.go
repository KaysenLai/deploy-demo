package handlers

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/labstack/echo/v4"
)

type mockItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type mockTask struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

type mockSyncResponse struct {
	Mock      string     `json:"mock"`
	Mode      string     `json:"mode"`
	Framework string     `json:"framework"`
	Items     []mockItem `json:"items"`
}

type mockAsyncResponse struct {
	Mock      string   `json:"mock"`
	Mode      string   `json:"mode"`
	Framework string   `json:"framework"`
	Task      mockTask `json:"task"`
}

type mockItemResponse struct {
	Mock      string   `json:"mock"`
	Mode      string   `json:"mode"`
	Framework string   `json:"framework"`
	Item      mockItem `json:"item"`
}

var (
	mockItemsMu sync.RWMutex
	mockItems   = []mockItem{
		{ID: 1, Name: "mock-item-1"},
		{ID: 2, Name: "mock-item-2"},
		{ID: 3, Name: "mock-item-3"},
	}
)

// MockSync handles GET /mock/sync.
func MockSync(c echo.Context) error {
	mockItemsMu.RLock()
	items := make([]mockItem, len(mockItems))
	copy(items, mockItems)
	mockItemsMu.RUnlock()

	return c.JSON(http.StatusOK, mockSyncResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "echo",
		Items:     items,
	})
}

// MockAsync handles GET /mock/async. It computes the mock task in a Go
// goroutine and returns the result through a channel.
func MockAsync(c echo.Context) error {
	resultCh := make(chan mockTask, 1)
	go func() {
		resultCh <- mockTask{ID: 1, Status: "done"}
	}()

	task := <-resultCh
	return c.JSON(http.StatusOK, mockAsyncResponse{
		Mock:      "ok",
		Mode:      "async",
		Framework: "echo",
		Task:      task,
	})
}

// MockItem handles GET /mock/items/:id.
func MockItem(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	mockItemsMu.RLock()
	var found *mockItem
	for i := range mockItems {
		if mockItems[i].ID == id {
			item := mockItems[i]
			found = &item
			break
		}
	}
	mockItemsMu.RUnlock()

	if found == nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}

	return c.JSON(http.StatusOK, mockItemResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "echo",
		Item:      *found,
	})
}
