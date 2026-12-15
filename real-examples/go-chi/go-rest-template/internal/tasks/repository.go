package tasks

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/errs"
	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/httpx"
)

// Repository stores tasks in memory. It keeps the same API as the original
// relational repository so the service and HTTP layers stay unchanged.
type Repository struct {
	mu     sync.RWMutex
	nextID int64
	tasks  map[int64]Task
}

// NewRepository creates an in-memory task repository.
func NewRepository() *Repository {
	return &Repository{
		nextID: 1,
		tasks:  make(map[int64]Task),
	}
}

// List returns up to page.Limit+1 tasks after the page cursor, ordered by id.
func (r *Repository) List(_ context.Context, filter Filter, page httpx.PageRequest) ([]Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := make([]int64, 0, len(r.tasks))
	for id := range r.tasks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	list := make([]Task, 0, page.Limit)
	for _, id := range ids {
		task := r.tasks[id]
		if task.ID <= page.After {
			continue
		}
		if filter.UserID != nil && task.UserID != *filter.UserID {
			continue
		}
		if filter.Status != "" && task.Status != filter.Status {
			continue
		}
		list = append(list, task)
		if len(list) == page.Limit+1 {
			break
		}
	}
	return list, nil
}

// GetByID returns a task by identifier.
func (r *Repository) GetByID(_ context.Context, id int64) (Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	task, ok := r.tasks[id]
	if !ok {
		return Task{}, errs.NotFound("task not found")
	}
	return task, nil
}

// Create stores a task and returns it with its generated fields.
func (r *Repository) Create(_ context.Context, task Task) (Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := timestamp()
	task.ID = r.nextID
	r.nextID++
	task.Version = 1
	task.CreatedAt = now
	task.UpdatedAt = now
	r.tasks[task.ID] = task
	return task, nil
}

// Update stores a modified task when its version still matches.
func (r *Repository) Update(_ context.Context, task Task) (Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.tasks[task.ID]
	if !ok || stored.Version != task.Version {
		return Task{}, errs.Wrap(errs.CodeConflict, "task was modified by another request", errs.NotFound("task not found"))
	}
	task.CreatedAt = stored.CreatedAt
	task.UpdatedAt = timestamp()
	task.Version = stored.Version + 1
	r.tasks[task.ID] = task
	return task, nil
}

// Delete removes a task.
func (r *Repository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.tasks[id]; !ok {
		return errs.NotFound("task not found")
	}
	delete(r.tasks, id)
	return nil
}

func timestamp() time.Time {
	return time.Now().UTC().Truncate(time.Microsecond)
}
