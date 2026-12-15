package repositories

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/nix-united/golang-echo-boilerplate/internal/models"

	"gorm.io/gorm"
)

// PostRepository is an in-memory implementation of the post repository.
// It never opens a database connection.
type PostRepository struct {
	mu     sync.RWMutex
	posts  map[uint]models.Post
	nextID uint
}

// NewPostRepository creates an in-memory post repository. Any arguments are
// accepted and ignored for compatibility with the previous gorm constructor.
func NewPostRepository(_ ...any) *PostRepository {
	return &PostRepository{
		posts:  make(map[uint]models.Post),
		nextID: 1,
	}
}

func (r *PostRepository) Create(ctx context.Context, post *models.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	if post.ID == 0 {
		post.ID = r.nextID
		r.nextID++
	} else if post.ID >= r.nextID {
		r.nextID = post.ID + 1
	}
	post.CreatedAt = now
	post.UpdatedAt = now
	post.DeletedAt = gorm.DeletedAt{}
	r.posts[post.ID] = *post

	return nil
}

func (r *PostRepository) GetPosts(ctx context.Context) ([]models.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	posts := make([]models.Post, 0, len(r.posts))
	for _, post := range r.posts {
		posts = append(posts, post)
	}
	sort.Slice(posts, func(i, j int) bool { return posts[i].ID < posts[j].ID })
	return posts, nil
}

func (r *PostRepository) GetPost(ctx context.Context, id uint) (models.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	post, ok := r.posts[id]
	if !ok {
		return models.Post{}, fmt.Errorf("post %d not found: %w", id, models.ErrPostNotFound)
	}
	return post, nil
}

func (r *PostRepository) Update(ctx context.Context, post *models.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.posts[post.ID]; !ok {
		return fmt.Errorf("post %d not found: %w", post.ID, models.ErrPostNotFound)
	}
	post.UpdatedAt = time.Now()
	r.posts[post.ID] = *post
	return nil
}

func (r *PostRepository) Delete(ctx context.Context, post *models.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.posts, post.ID)
	return nil
}
