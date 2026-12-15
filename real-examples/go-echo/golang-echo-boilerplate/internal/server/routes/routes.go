package routes

import (
	"errors"
	"net/http"

	"github.com/nix-united/golang-echo-boilerplate/internal/server/handlers"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

type Handlers struct {
	PostHandler     *handlers.PostHandlers
	AuthHandler     *handlers.AuthHandler
	OAuthHandler    *handlers.OAuthHandler
	RegisterHandler *handlers.RegisterHandler

	AuthMiddleware            echo.MiddlewareFunc
	RequestLoggerMiddleware   echo.MiddlewareFunc
	RequestDebuggerMiddleware echo.MiddlewareFunc
}

func ConfigureRoutes(h Handlers) *echo.Echo {
	engine := echo.New()

	// The request logger/debugger middlewares wrap handler errors with fmt.Errorf.
	// Echo's DefaultHTTPErrorHandler only type-asserts *echo.HTTPError, so wrapped
	// 401/404/405 errors were reported as 500. Unwrap before delegating.
	engine.HTTPErrorHandler = func(err error, c echo.Context) {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			engine.DefaultHTTPErrorHandler(httpErr, c)
			return
		}

		engine.DefaultHTTPErrorHandler(err, c)
	}

	// Technical API route initialization.
	//
	// These endpoints exist solely to keep the service running and must not include any
	// business or processing logic.
	engine.GET("/swagger/*", echoSwagger.WrapHandler)
	engine.GET("/health", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	// Public mock endpoints registered directly with Echo's engine.GET,
	// outside the authenticated route groups.
	engine.GET("/mock/sync", handlers.MockSync)
	engine.GET("/mock/async", handlers.MockAsync)
	engine.GET("/mock/items/:id", handlers.MockItem)

	api := engine.Group("", h.RequestLoggerMiddleware)

	// Private API routes initialization.
	//
	// These endpoints are used primarily for authentication/authorization and may carry sensitive data.
	// Do NOT log request or response bodies; doing so could expose client information.
	privateAPI := api.Group("")

	privateAPI.POST("/login", h.AuthHandler.Login)
	privateAPI.POST("/register", h.RegisterHandler.Register)
	privateAPI.POST("/google-oauth", h.OAuthHandler.GoogleOAuth)
	privateAPI.POST("/refresh", h.AuthHandler.RefreshToken)

	// Authorized API route initialization.
	//
	// These endpoints implement the core application logic and require authentication
	// before they can be accessed.
	authorizedAPI := api.Group("", h.RequestDebuggerMiddleware, h.AuthMiddleware)

	authorizedAPI.POST("/posts", h.PostHandler.CreatePost)
	authorizedAPI.GET("/posts", h.PostHandler.GetPosts)
	authorizedAPI.PUT("/posts/:id", h.PostHandler.UpdatePost)
	authorizedAPI.DELETE("/posts/:id", h.PostHandler.DeletePost)

	return engine
}
