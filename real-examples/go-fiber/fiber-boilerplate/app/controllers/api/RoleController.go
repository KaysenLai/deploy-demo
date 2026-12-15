package api

import (
	"fiber-boilerplate/app/models"
	"fiber-boilerplate/database"

	"github.com/gofiber/fiber/v2"
)

// Return all roles as JSON
func GetAllRoles(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		return ctx.JSON(db.FindRoles())
	}
}

// Return a single role as JSON
func GetRole(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		id := ctx.Params("id")
		role, ok := db.FindRoleByIDString(id)
		if !ok {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"ID": id})
		}
		return ctx.JSON(role)
	}
}

// Add a single role to the in-memory store
func AddRole(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		role := new(models.Role)
		if err := ctx.BodyParser(role); err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		if err := db.CreateRole(role); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		return ctx.JSON(role)
	}
}

// Edit a single role
func EditRole(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		id := ctx.Params("id")
		editRole := new(models.Role)
		if err := ctx.BodyParser(editRole); err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		role, ok := db.FindRoleByIDString(id)
		if !ok {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"ID": id})
		}
		role.Name = editRole.Name
		role.Description = editRole.Description
		_ = db.SaveRole(&role)
		return ctx.JSON(role)
	}
}

// Delete a single role
func DeleteRole(db *database.Database) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		id := ctx.Params("id")
		if role, ok := db.FindRoleByIDString(id); ok {
			db.DeleteRole(role.ID)
		}
		return ctx.JSON(fiber.Map{"ID": id, "Deleted": true})
	}
}
