// Package mockapp exposes public mock endpoints implemented with the native
// net/http ServeMux routing support.
package mockapp

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/ardanlabs/service/foundation/web"
)

type mockItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type mockTask struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

type syncResponse struct {
	Mock      string     `json:"mock"`
	Mode      string     `json:"mode"`
	Framework string     `json:"framework"`
	Items     []mockItem `json:"items"`
}

type asyncResponse struct {
	Mock      string   `json:"mock"`
	Mode      string   `json:"mode"`
	Framework string   `json:"framework"`
	Task      mockTask `json:"task"`
}

type itemResponse struct {
	Mock      string   `json:"mock"`
	Mode      string   `json:"mode"`
	Framework string   `json:"framework"`
	Item      mockItem `json:"item"`
}

var (
	itemsMu  sync.RWMutex
	mockData = []mockItem{
		{ID: 1, Name: "mock-item-1"},
		{ID: 2, Name: "mock-item-2"},
		{ID: 3, Name: "mock-item-3"},
	}
)

// Routes registers the public mock endpoints directly on the underlying
// http.ServeMux using Go 1.22 method patterns. These routes are public and do
// not go through the application auth middleware.
func Routes(app *web.App) {
	app.ServeMuxHandleFunc("GET /mock/sync", syncHandler)
	app.ServeMuxHandleFunc("GET /mock/async", asyncHandler)
	app.ServeMuxHandleFunc("GET /mock/items/{id}", itemHandler)
}

func syncHandler(w http.ResponseWriter, r *http.Request) {
	itemsMu.RLock()
	data := append([]mockItem(nil), mockData...)
	itemsMu.RUnlock()

	writeJSON(w, http.StatusOK, syncResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "nethttp",
		Items:     data,
	})
}

func asyncHandler(w http.ResponseWriter, r *http.Request) {
	resultCh := make(chan mockTask, 1)

	go func() {
		// Compute the mock task asynchronously and send it back through the channel.
		task := mockTask{ID: 1, Status: "done"}
		resultCh <- task
	}()

	task := <-resultCh

	writeJSON(w, http.StatusOK, asyncResponse{
		Mock:      "ok",
		Mode:      "async",
		Framework: "nethttp",
		Task:      task,
	})
}

func itemHandler(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")
	id, err := strconv.Atoi(rawID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	itemsMu.RLock()
	var found *mockItem
	for i := range mockData {
		if mockData[i].ID == id {
			item := mockData[i]
			found = &item
			break
		}
	}
	itemsMu.RUnlock()

	if found == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	writeJSON(w, http.StatusOK, itemResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "nethttp",
		Item:      *found,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}
