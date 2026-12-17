package test

import (
	"app/src/database"
	"app/src/router"
	"app/src/utils"

	"github.com/gofiber/fiber/v2"
)

var App = fiber.New(fiber.Config{
	CaseSensitive: true,
	ErrorHandler:  utils.ErrorHandler,
})
var DB *database.Store
var Log = utils.Log

func init() {
	DB = database.Connect("in-memory", "in-memory")
	router.Routes(App, DB)
	App.Use(utils.NotFoundHandler)
}
