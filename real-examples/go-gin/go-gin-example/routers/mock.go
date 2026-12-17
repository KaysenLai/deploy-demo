package routers

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/EDDYCJY/go-gin-example/pkg/app"
	"github.com/EDDYCJY/go-gin-example/pkg/e"
)

type mockArticle struct {
	ID         int    `json:"id"`
	TagID      int    `json:"tag_id"`
	Title      string `json:"title"`
	Desc       string `json:"desc"`
	Content    string `json:"content"`
	CreatedBy  string `json:"created_by"`
	ModifiedBy string `json:"modified_by"`
	State      int    `json:"state"`
	CreatedOn  int64  `json:"created_on"`
	ModifiedOn int64  `json:"modified_on"`
}

type mockTag struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	CreatedBy  string `json:"created_by"`
	ModifiedBy string `json:"modified_by"`
	State      int    `json:"state"`
}

type articleRequest struct {
	TagID      int    `json:"tag_id"`
	Title      string `json:"title" binding:"required"`
	Desc       string `json:"desc"`
	Content    string `json:"content"`
	CreatedBy  string `json:"created_by"`
	ModifiedBy string `json:"modified_by"`
	State      int    `json:"state"`
}

type tagRequest struct {
	Name      string `json:"name" binding:"required"`
	CreatedBy string `json:"created_by"`
	State     int    `json:"state"`
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

var (
	mockMu       sync.RWMutex
	mockNextID   = 3
	mockTagID    = 4
	mockArticles = []mockArticle{
		{
			ID:         1,
			TagID:      1,
			Title:      "Mock Article One",
			Desc:       "first in-memory mock article",
			Content:    "mock content one",
			CreatedBy:  "test",
			ModifiedBy: "test",
			State:      1,
			CreatedOn:  time.Now().Unix(),
			ModifiedOn: time.Now().Unix(),
		},
		{
			ID:         2,
			TagID:      2,
			Title:      "Mock Article Two",
			Desc:       "second in-memory mock article",
			Content:    "mock content two",
			CreatedBy:  "test",
			ModifiedBy: "test",
			State:      1,
			CreatedOn:  time.Now().Unix(),
			ModifiedOn: time.Now().Unix(),
		},
	}
	mockTags = []mockTag{
		{ID: 1, Name: "Go", CreatedBy: "test", ModifiedBy: "test", State: 1},
		{ID: 2, Name: "Gin", CreatedBy: "test", ModifiedBy: "test", State: 1},
		{ID: 3, Name: "Mock", CreatedBy: "test", ModifiedBy: "test", State: 1},
	}
)

func respond(c *gin.Context, httpCode, errCode int, data interface{}) {
	appG := app.Gin{C: c}
	appG.Response(httpCode, errCode, data)
}

func Health(c *gin.Context) {
	respond(c, http.StatusOK, e.SUCCESS, gin.H{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func GetMockArticles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	keyword := strings.TrimSpace(c.Query("keyword"))

	mockMu.RLock()
	filtered := make([]mockArticle, 0, len(mockArticles))
	for _, article := range mockArticles {
		if keyword != "" && !strings.Contains(strings.ToLower(article.Title), strings.ToLower(keyword)) &&
			!strings.Contains(strings.ToLower(article.Desc), strings.ToLower(keyword)) {
			continue
		}
		filtered = append(filtered, article)
	}
	mockMu.RUnlock()

	total := len(filtered)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}

	respond(c, http.StatusOK, e.SUCCESS, gin.H{
		"list":      filtered[start:end],
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func GetMockArticle(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		respond(c, http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}

	mockMu.RLock()
	defer mockMu.RUnlock()
	for _, article := range mockArticles {
		if article.ID == id {
			respond(c, http.StatusOK, e.SUCCESS, article)
			return
		}
	}
	respond(c, http.StatusNotFound, e.ERROR_NOT_EXIST_ARTICLE, nil)
}

func CreateMockArticle(c *gin.Context) {
	var req articleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}

	now := time.Now().Unix()
	mockMu.Lock()
	article := mockArticle{
		ID:         mockNextID,
		TagID:      req.TagID,
		Title:      req.Title,
		Desc:       req.Desc,
		Content:    req.Content,
		CreatedBy:  req.CreatedBy,
		ModifiedBy: req.ModifiedBy,
		State:      req.State,
		CreatedOn:  now,
		ModifiedOn: now,
	}
	mockNextID++
	mockArticles = append(mockArticles, article)
	mockMu.Unlock()

	respond(c, http.StatusCreated, e.SUCCESS, article)
}

func UpdateMockArticle(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		respond(c, http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}
	var req articleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}

	mockMu.Lock()
	defer mockMu.Unlock()
	for i := range mockArticles {
		if mockArticles[i].ID != id {
			continue
		}
		mockArticles[i].TagID = req.TagID
		mockArticles[i].Title = req.Title
		mockArticles[i].Desc = req.Desc
		mockArticles[i].Content = req.Content
		mockArticles[i].ModifiedBy = req.ModifiedBy
		mockArticles[i].State = req.State
		mockArticles[i].ModifiedOn = time.Now().Unix()
		respond(c, http.StatusOK, e.SUCCESS, mockArticles[i])
		return
	}
	respond(c, http.StatusNotFound, e.ERROR_NOT_EXIST_ARTICLE, nil)
}

func DeleteMockArticle(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		respond(c, http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}

	mockMu.Lock()
	defer mockMu.Unlock()
	for i := range mockArticles {
		if mockArticles[i].ID != id {
			continue
		}
		mockArticles = append(mockArticles[:i], mockArticles[i+1:]...)
		respond(c, http.StatusOK, e.SUCCESS, gin.H{"id": id})
		return
	}
	respond(c, http.StatusNotFound, e.ERROR_NOT_EXIST_ARTICLE, nil)
}

func GetMockTags(c *gin.Context) {
	mockMu.RLock()
	tags := make([]mockTag, len(mockTags))
	copy(tags, mockTags)
	mockMu.RUnlock()
	respond(c, http.StatusOK, e.SUCCESS, gin.H{
		"list":  tags,
		"total": len(tags),
	})
}

func CreateMockTag(c *gin.Context) {
	var req tagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}

	mockMu.Lock()
	tag := mockTag{
		ID:         mockTagID,
		Name:       req.Name,
		CreatedBy:  req.CreatedBy,
		ModifiedBy: req.CreatedBy,
		State:      req.State,
	}
	mockTagID++
	mockTags = append(mockTags, tag)
	mockMu.Unlock()

	respond(c, http.StatusCreated, e.SUCCESS, tag)
}

func MockLogin(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}
	if req.Username != "test" || req.Password != "test123" {
		respond(c, http.StatusUnauthorized, e.ERROR_AUTH, nil)
		return
	}
	respond(c, http.StatusOK, e.SUCCESS, gin.H{
		"token":    "mock-token-" + req.Username,
		"username": req.Username,
	})
}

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

// MockSync is a public GET /mock/sync endpoint.
func MockSync(c *gin.Context) {
	mockMu.RLock()
	items := make([]mockItem, len(mockItems))
	copy(items, mockItems)
	mockMu.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"mock":      "ok",
		"mode":      "sync",
		"framework": "gin",
		"items":     items,
	})
}

// MockAsync is a public GET /mock/async endpoint. It computes the mock task
// in a goroutine and returns the result over a channel.
func MockAsync(c *gin.Context) {
	resultCh := make(chan mockTask, 1)
	go func() {
		resultCh <- mockTask{ID: 1, Status: "done"}
	}()

	task := <-resultCh
	c.JSON(http.StatusOK, gin.H{
		"mock":      "ok",
		"mode":      "async",
		"framework": "gin",
		"task":      task,
	})
}

// MockItem is a public GET /mock/items/:id endpoint.
func MockItem(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	mockMu.RLock()
	var found *mockItem
	for i := range mockItems {
		if mockItems[i].ID == id {
			item := mockItems[i]
			found = &item
			break
		}
	}
	mockMu.RUnlock()

	if found == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"mock":      "ok",
		"mode":      "sync",
		"framework": "gin",
		"item":      *found,
	})
}
