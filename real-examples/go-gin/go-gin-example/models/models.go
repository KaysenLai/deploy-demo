package models

import (
	"sync"
	"time"
)

// storeMu guards all in-memory model data (tags, articles, auth).
var storeMu sync.RWMutex

// Model is the common model metadata shared by tags and articles.
type Model struct {
	ID         int `json:"id"`
	CreatedOn  int `json:"created_on"`
	ModifiedOn int `json:"modified_on"`
	DeletedOn  int `json:"deleted_on"`
}

// Setup initializes the in-memory mock data. No database connection is used.
func Setup() {
	storeMu.Lock()
	defer storeMu.Unlock()

	seedTagsLocked()
	seedArticlesLocked()
	seedAuthLocked()
}

// CloseDB is kept for API compatibility; there is no database connection.
func CloseDB() {}

func nowUnix() int {
	return int(time.Now().Unix())
}
