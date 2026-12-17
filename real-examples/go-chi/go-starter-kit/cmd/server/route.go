package server

import (
	"net/http"
	"strconv"

	"github.com/qreasio/go-starter-kit/pkg/mid"

	"github.com/qreasio/go-starter-kit/internal/user"

	"github.com/go-chi/chi"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
	"github.com/jmoiron/sqlx"
	"github.com/qreasio/go-starter-kit/internal/healthcheck"
	"github.com/qreasio/go-starter-kit/pkg/log"
)

// use a single instance of Validate, it caches struct info
var validate *validator.Validate

// Routing setup api routing
func Routing(db *sqlx.DB, logger log.Logger) chi.Router {
	validate = validator.New()

	// setup server routing
	r := chi.NewRouter()

	// homepage welcome page
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		render.HTML(w, r, "<html><head><title>Go Starter Kit</title></head><body>Welcome to Go Starter Kit</head></body></html>")
	})

	// register public mock routes (no database or authentication required)
	r.Get("/mock/sync", mockSyncHandler)
	r.Get("/mock/async", mockAsyncHandler)
	r.Get("/mock/items/{id}", mockItemHandler)

	// register health check route
	healthcheck.RegisterHandlers(r)

	// register v1 api path group
	r.Route("/v1", func(r chi.Router) {
		r.Use(mid.APIVersionCtx("v1"))
		user.RegisterHandlers(r, db, logger, validate)
	})

	return r
}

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

func mockSyncHandler(w http.ResponseWriter, r *http.Request) {
	items := []mockItem{
		{ID: 1, Name: "mock-item-1"},
		{ID: 2, Name: "mock-item-2"},
		{ID: 3, Name: "mock-item-3"},
	}
	render.JSON(w, r, mockSyncResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "chi",
		Items:     items,
	})
}

func mockAsyncHandler(w http.ResponseWriter, r *http.Request) {
	// goroutine + buffered channel: the task is computed asynchronously and
	// the channel is request-local, so concurrent requests never race.
	done := make(chan mockTask, 1)
	go func() {
		done <- mockTask{ID: 1, Status: "done"}
	}()
	task := <-done

	render.JSON(w, r, mockAsyncResponse{
		Mock:      "ok",
		Mode:      "async",
		Framework: "chi",
		Task:      task,
	})
}

func mockItemHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id != 1 {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, map[string]string{"error": "mock item not found"})
		return
	}
	render.JSON(w, r, mockItemResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "chi",
		Item:      mockItem{ID: 1, Name: "mock-item-1"},
	})
}
