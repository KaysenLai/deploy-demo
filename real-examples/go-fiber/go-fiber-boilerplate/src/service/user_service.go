package service

import (
	"app/src/database"
	"app/src/model"
	"app/src/utils"
	"app/src/validation"
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type UserService interface {
	GetUsers(c *fiber.Ctx, params *validation.QueryUser) ([]model.User, int64, error)
	GetUserByID(c *fiber.Ctx, id string) (*model.User, error)
	GetUserByEmail(c *fiber.Ctx, email string) (*model.User, error)
	CreateUser(c *fiber.Ctx, req *validation.CreateUser) (*model.User, error)
	UpdatePassOrVerify(c *fiber.Ctx, req *validation.UpdatePassOrVerify, id string) error
	UpdateUser(c *fiber.Ctx, req *validation.UpdateUser, id string) (*model.User, error)
	DeleteUser(c *fiber.Ctx, id string) error
	CreateGoogleUser(c *fiber.Ctx, req *validation.GoogleLogin) (*model.User, error)
}

type userService struct {
	Log      *logrus.Logger
	Store    *database.Store
	Validate *validator.Validate
}

func NewUserService(store *database.Store, validate *validator.Validate) UserService {
	return &userService{
		Log:      utils.Log,
		Store:    store,
		Validate: validate,
	}
}

func (s *userService) GetUsers(c *fiber.Ctx, params *validation.QueryUser) ([]model.User, int64, error) {
	if err := s.Validate.Struct(params); err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.Limit
	users, total, err := s.Store.GetUsers(params.Search, offset, params.Limit)
	if err != nil {
		s.Log.Errorf("Failed to search users: %+v", err)
		return nil, 0, err
	}

	return users, total, nil
}

func (s *userService) GetUserByID(c *fiber.Ctx, id string) (*model.User, error) {
	userID, err := uuid.Parse(id)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
	}
	user, err := s.Store.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
		}
		s.Log.Errorf("Failed get user by id: %+v", err)
		return nil, err
	}
	return user, nil
}

func (s *userService) GetUserByEmail(c *fiber.Ctx, email string) (*model.User, error) {
	user, err := s.Store.GetUserByEmail(email)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
		}
		s.Log.Errorf("Failed get user by email: %+v", err)
		return nil, err
	}
	return user, nil
}

func (s *userService) CreateUser(c *fiber.Ctx, req *validation.CreateUser) (*model.User, error) {
	if err := s.Validate.Struct(req); err != nil {
		return nil, err
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		s.Log.Errorf("Failed hash password: %+v", err)
		return nil, err
	}

	now := time.Now()
	user := &model.User{
		ID:        uuid.New(),
		Name:      req.Name,
		Email:     req.Email,
		Password:  hashedPassword,
		Role:      req.Role,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.Store.CreateUser(user); err != nil {
		if errors.Is(err, database.ErrDuplicatedKey) {
			return nil, fiber.NewError(fiber.StatusConflict, "Email is already in use")
		}
		s.Log.Errorf("Failed to create user: %+v", err)
		return nil, err
	}

	return user, nil
}

func (s *userService) UpdateUser(c *fiber.Ctx, req *validation.UpdateUser, id string) (*model.User, error) {
	if err := s.Validate.Struct(req); err != nil {
		return nil, err
	}

	if req.Email == "" && req.Name == "" && req.Password == "" {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid Request")
	}

	userID, err := uuid.Parse(id)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
	}
	user, err := s.Store.GetUserByID(userID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Password != "" {
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		user.Password = hashedPassword
	}

	if err := s.Store.SaveUser(user); err != nil {
		if errors.Is(err, database.ErrDuplicatedKey) {
			return nil, fiber.NewError(fiber.StatusConflict, "Email is already in use")
		}
		return nil, err
	}

	return user, nil
}

func (s *userService) UpdatePassOrVerify(c *fiber.Ctx, req *validation.UpdatePassOrVerify, id string) error {
	if err := s.Validate.Struct(req); err != nil {
		return err
	}

	if req.Password == "" && !req.VerifiedEmail {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid Request")
	}

	userID, err := uuid.Parse(id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "User not found")
	}
	user, err := s.Store.GetUserByID(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "User not found")
	}

	if req.Password != "" {
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			return err
		}
		user.Password = hashedPassword
	}
	if req.VerifiedEmail {
		user.VerifiedEmail = true
	}

	return s.Store.SaveUser(user)
}

func (s *userService) DeleteUser(c *fiber.Ctx, id string) error {
	userID, err := uuid.Parse(id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "User not found")
	}
	if err := s.Store.DeleteUser(userID); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "User not found")
		}
		s.Log.Errorf("Failed to delete user: %+v", err)
		return err
	}
	return nil
}

func (s *userService) CreateGoogleUser(c *fiber.Ctx, req *validation.GoogleLogin) (*model.User, error) {
	if err := s.Validate.Struct(req); err != nil {
		return nil, err
	}

	user, err := s.Store.GetUserByEmail(req.Email)
	if err != nil {
		if !errors.Is(err, database.ErrNotFound) {
			return nil, err
		}
		now := time.Now()
		user = &model.User{
			ID:            uuid.New(),
			Name:          req.Name,
			Email:         req.Email,
			VerifiedEmail: req.VerifiedEmail,
			Role:          "user",
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if err := s.Store.CreateUser(user); err != nil {
			s.Log.Errorf("Failed to create user: %+v", err)
			return nil, err
		}
		return user, nil
	}

	user.VerifiedEmail = req.VerifiedEmail
	if err := s.Store.SaveUser(user); err != nil {
		s.Log.Errorf("Failed to update user: %+v", err)
		return nil, err
	}

	return user, nil
}
