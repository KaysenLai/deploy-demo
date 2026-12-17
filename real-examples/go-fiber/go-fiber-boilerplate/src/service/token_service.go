package service

import (
	"app/src/config"
	"app/src/database"
	"app/src/model"
	res "app/src/response"
	"app/src/utils"
	"app/src/validation"
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type TokenService interface {
	GenerateToken(userID string, expires time.Time, tokenType string) (string, error)
	SaveToken(c *fiber.Ctx, token, userID, tokenType string, expires time.Time) error
	DeleteToken(c *fiber.Ctx, tokenType string, userID string) error
	DeleteAllToken(c *fiber.Ctx, userID string) error
	GetTokenByUserID(c *fiber.Ctx, tokenStr string) (*model.Token, error)
	GenerateAuthTokens(c *fiber.Ctx, user *model.User) (*res.Tokens, error)
	GenerateResetPasswordToken(c *fiber.Ctx, req *validation.ForgotPassword) (string, error)
	GenerateVerifyEmailToken(c *fiber.Ctx, user *model.User) (*string, error)
}

type tokenService struct {
	Log         *logrus.Logger
	Store       *database.Store
	Validate    *validator.Validate
	UserService UserService
}

func NewTokenService(store *database.Store, validate *validator.Validate, userService UserService) TokenService {
	return &tokenService{
		Log:         utils.Log,
		Store:       store,
		Validate:    validate,
		UserService: userService,
	}
}

func (s *tokenService) GenerateToken(userID string, expires time.Time, tokenType string) (string, error) {
	claims := jwt.MapClaims{
		"sub":  userID,
		"iat":  time.Now().Unix(),
		"exp":  expires.Unix(),
		"type": tokenType,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(config.JWTSecret))
}

func (s *tokenService) SaveToken(c *fiber.Ctx, token, userID, tokenType string, expires time.Time) error {
	if err := s.DeleteToken(c, tokenType, userID); err != nil {
		return err
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	tokenDoc := &model.Token{
		ID:      uuid.New(),
		Token:   token,
		UserID:  userUUID,
		Type:    tokenType,
		Expires: expires,
	}

	if err := s.Store.CreateToken(tokenDoc); err != nil {
		s.Log.Errorf("Failed save token: %+v", err)
		return err
	}
	return nil
}

func (s *tokenService) DeleteToken(c *fiber.Ctx, tokenType string, userID string) error {
	if err := s.Store.DeleteTokensByTypeAndUser(tokenType, userID); err != nil {
		s.Log.Errorf("Failed to delete token: %+v", err)
		return err
	}
	return nil
}

func (s *tokenService) DeleteAllToken(c *fiber.Ctx, userID string) error {
	if err := s.Store.DeleteTokensByUser(userID); err != nil {
		s.Log.Errorf("Failed to delete all token: %+v", err)
		return err
	}
	return nil
}

func (s *tokenService) GetTokenByUserID(c *fiber.Ctx, tokenStr string) (*model.Token, error) {
	userID, err := utils.VerifyToken(tokenStr, config.JWTSecret, config.TokenTypeRefresh)
	if err != nil {
		return nil, err
	}

	tokenDoc, err := s.Store.GetTokenByToken(tokenStr)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, errors.New("token not found")
		}
		return nil, err
	}
	if tokenDoc.UserID.String() != userID {
		return nil, errors.New("token not found")
	}

	return tokenDoc, nil
}

func (s *tokenService) GenerateAuthTokens(c *fiber.Ctx, user *model.User) (*res.Tokens, error) {
	accessTokenExpires := time.Now().UTC().Add(time.Minute * time.Duration(config.JWTAccessExp))
	accessToken, err := s.GenerateToken(user.ID.String(), accessTokenExpires, config.TokenTypeAccess)
	if err != nil {
		s.Log.Errorf("Failed generate token: %+v", err)
		return nil, err
	}

	refreshTokenExpires := time.Now().UTC().Add(time.Hour * 24 * time.Duration(config.JWTRefreshExp))
	refreshToken, err := s.GenerateToken(user.ID.String(), refreshTokenExpires, config.TokenTypeRefresh)
	if err != nil {
		s.Log.Errorf("Failed generate token: %+v", err)
		return nil, err
	}

	if err = s.SaveToken(c, refreshToken, user.ID.String(), config.TokenTypeRefresh, refreshTokenExpires); err != nil {
		return nil, err
	}

	return &res.Tokens{
		Access: res.TokenExpires{
			Token:   accessToken,
			Expires: accessTokenExpires,
		},
		Refresh: res.TokenExpires{
			Token:   refreshToken,
			Expires: refreshTokenExpires,
		},
	}, nil
}

func (s *tokenService) GenerateResetPasswordToken(c *fiber.Ctx, req *validation.ForgotPassword) (string, error) {
	if err := s.Validate.Struct(req); err != nil {
		return "", err
	}

	user, err := s.UserService.GetUserByEmail(c, req.Email)
	if err != nil {
		return "", err
	}

	expires := time.Now().UTC().Add(time.Minute * time.Duration(config.JWTResetPasswordExp))
	resetPasswordToken, err := s.GenerateToken(user.ID.String(), expires, config.TokenTypeResetPassword)
	if err != nil {
		s.Log.Errorf("Failed generate token: %+v", err)
		return "", err
	}

	if err = s.SaveToken(c, resetPasswordToken, user.ID.String(), config.TokenTypeResetPassword, expires); err != nil {
		return "", err
	}

	return resetPasswordToken, nil
}

func (s *tokenService) GenerateVerifyEmailToken(c *fiber.Ctx, user *model.User) (*string, error) {
	expires := time.Now().UTC().Add(time.Minute * time.Duration(config.JWTVerifyEmailExp))
	verifyEmailToken, err := s.GenerateToken(user.ID.String(), expires, config.TokenTypeVerifyEmail)
	if err != nil {
		s.Log.Errorf("Failed generate token: %+v", err)
		return nil, err
	}

	if err = s.SaveToken(c, verifyEmailToken, user.ID.String(), config.TokenTypeVerifyEmail, expires); err != nil {
		return nil, err
	}

	return &verifyEmailToken, nil
}
