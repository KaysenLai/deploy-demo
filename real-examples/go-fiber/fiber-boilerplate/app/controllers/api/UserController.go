package api

import (
	"fiber-boilerplate/app/models"
	"fiber-boilerplate/database"

	"github.com/gofiber/fiber/v2"
)

func attachRole(db *database.Database, user *models.User) {
	if user.RoleID != 0 {
		if role, ok := db.FindRoleByID(user.RoleID); ok {
			user.Role = role
		}
	}
}

// Return all users as JSON
func GetAllUsers(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		users := db.FindUsers()
		for i := range users {
			attachRole(db, &users[i])
		}
		return ctx.JSON(users)
	}
}

// Return a single user as JSON
func GetUser(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		id := ctx.Params("id")
		user, ok := db.FindUserByIDString(id)
		if !ok {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"ID": id})
		}
		attachRole(db, &user)
		return ctx.JSON(user)
	}
}

// Add a single user to the in-memory store
func AddUser(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		user := new(models.User)
		if err := ctx.BodyParser(user); err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		if err := db.CreateUser(user); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		attachRole(db, user)
		return ctx.JSON(user)
	}
}

// Edit a single user
func EditUser(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		id := ctx.Params("id")
		editUser := new(models.User)
		if err := ctx.BodyParser(editUser); err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		user, ok := db.FindUserByIDString(id)
		if !ok {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"ID": id})
		}
		user.Name = editUser.Name
		user.Email = editUser.Email
		user.RoleID = editUser.RoleID
		attachRole(db, &user)
		_ = db.SaveUser(&user)
		return ctx.JSON(user)
	}
}

// Delete a single user
func DeleteUser(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		id := ctx.Params("id")
		if user, ok := db.FindUserByIDString(id); ok {
			db.DeleteUser(user.ID)
		}
		return ctx.JSON(fiber.Map{"ID": id, "Deleted": true})
	}
}
