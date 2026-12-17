package web

import (
	"errors"
	"fiber-boilerplate/app/models"
	"fiber-boilerplate/database"
)

func withRole(db *database.Database, user models.User) *models.User {
	if user.RoleID != 0 {
		if role, ok := db.FindRoleByID(user.RoleID); ok {
			user.Role = role
		}
	}
	return &user
}

// Return a single user as JSON
func FindUserByUsername(db *database.Database, username string) (*models.User, error) {
	user, ok := db.FindUserByName(username)
	if !ok {
		return nil, errors.New("user not found")
	}
	return withRole(db, user), nil
}

// Return a single user as JSON
func FindUserByID(db *database.Database, id int64) (*models.User, error) {
	if id <= 0 {
		return nil, errors.New("user not found")
	}
	user, ok := db.FindUserByID(uint(id))
	if !ok {
		return nil, errors.New("user not found")
	}
	return withRole(db, user), nil
}
