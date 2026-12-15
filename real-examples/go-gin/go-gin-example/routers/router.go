package routers

import (
	"github.com/gin-gonic/gin"
)

// InitRouter initialize routing information (mock in-memory APIs, no database)
func InitRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.GET("/health", Health)

	mock := r.Group("/api/v1/mock")
	{
		mock.GET("/articles", GetMockArticles)
		mock.GET("/articles/:id", GetMockArticle)
		mock.POST("/articles", CreateMockArticle)
		mock.PUT("/articles/:id", UpdateMockArticle)
		mock.DELETE("/articles/:id", DeleteMockArticle)
		mock.GET("/tags", GetMockTags)
		mock.POST("/tags", CreateMockTag)
		mock.POST("/login", MockLogin)
	}

	return r
}
