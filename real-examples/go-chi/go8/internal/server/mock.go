package server

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"codeberg.org/gmhafiz/go8/internal/utility/respond"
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

type mockItemResponse struct {
	Mock      string   `json:"mock"`
	Mode      string   `json:"mode"`
	Framework string   `json:"framework"`
	Item      mockItem `json:"item"`
}

type mockAsyncResponse struct {
	Mock      string   `json:"mock"`
	Mode      string   `json:"mode"`
	Framework string   `json:"framework"`
	Task      mockTask `json:"task"`
}

func (s *Server) initMock() {
	s.router.Get("/mock/sync", mockSyncHandler)
	s.router.Get("/mock/async", mockAsyncHandler)
	s.router.Get("/mock/items/{id}", mockItemHandler)
}

func mockSyncHandler(w http.ResponseWriter, _ *http.Request) {
	items := []mockItem{
		{ID: 1, Name: "mock-item-1"},
		{ID: 2, Name: "mock-item-2"},
		{ID: 3, Name: "mock-item-3"},
	}
	respond.JSON(w, http.StatusOK, mockSyncResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "chi",
		Items:     items,
	})
}

func mockAsyncHandler(w http.ResponseWriter, _ *http.Request) {
	// goroutine + buffered channel: the task is computed asynchronously and
	// the channel is request-local, so concurrent requests never share state.
	done := make(chan mockTask, 1)
	go func() {
		done <- mockTask{ID: 1, Status: "done"}
	}()
	task := <-done
	respond.JSON(w, http.StatusOK, mockAsyncResponse{
		Mock:      "ok",
		Mode:      "async",
		Framework: "chi",
		Task:      task,
	})
}

func mockItemHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id != 1 {
		respond.JSON(w, http.StatusNotFound, map[string]string{"error": "mock item not found"})
		return
	}
	respond.JSON(w, http.StatusOK, mockItemResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "chi",
		Item:      mockItem{ID: 1, Name: "mock-item-1"},
	})
}
