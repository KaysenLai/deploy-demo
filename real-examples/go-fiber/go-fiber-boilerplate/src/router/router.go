package router

import (
	"app/src/config"
	"app/src/database"
	"app/src/service"
	"app/src/validation"

	"github.com/gofiber/fiber/v2"
)

func Routes(app *fiber.App, store *database.Store) {
	validate := validation.Validator()

	healthCheckService := service.NewHealthCheckService(store)
	emailService := service.NewEmailService()
	userService := service.NewUserService(store, validate)
	tokenService := service.NewTokenService(store, validate, userService)
	authService := service.NewAuthService(store, validate, userService, tokenService)

	// Public mock routes (no auth middleware, in-memory only)
	MockRoutes(app)

	v1 := app.Group("/v1")

	HealthCheckRoutes(v1, healthCheckService)
	AuthRoutes(v1, authService, userService, tokenService, emailService)
	UserRoutes(v1, userService, tokenService)
	// TODO: add another routes here...

	if !config.IsProd {
		DocsRoutes(v1)
	}
}
