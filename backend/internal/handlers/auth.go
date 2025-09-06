package handlers

import (
	"time"

	"my-app-backend/internal/config"
	"my-app-backend/internal/models"
	"my-app-backend/internal/services"
	"my-app-backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	userService *services.UserService
	config      *config.Config
	validator   *validator.Validate
}

func NewAuthHandler(userService *services.UserService, config *config.Config) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		config:      config,
		validator:   validator.New(),
	}
}

func (ah *AuthHandler) Register(c *fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	if err := ah.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_failed",
			Message: "Validation failed",
			Details: map[string]interface{}{
				"errors": err.Error(),
			},
		})
	}

	user, err := ah.userService.CreateUser(&req)
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(models.ErrorResponse{
			Error:   "registration_failed",
			Message: err.Error(),
		})
	}

	// Parse JWT expiration
	expiresIn, err := time.ParseDuration(ah.config.JWT.ExpiresIn)
	if err != nil {
		expiresIn = 24 * time.Hour // Default to 24 hours
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(user.ID, user.Email, user.Username, ah.config.JWT.Secret, expiresIn)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "token_generation_failed",
			Message: "Failed to generate authentication token",
		})
	}

	userResponse := ah.userService.ToUserResponse(user)

	return c.Status(fiber.StatusCreated).JSON(models.AuthResponse{
		User:  userResponse,
		Token: token,
	})
}

func (ah *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	if err := ah.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_failed",
			Message: "Validation failed",
			Details: map[string]interface{}{
				"errors": err.Error(),
			},
		})
	}

	user, err := ah.userService.AuthenticateUser(&req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "authentication_failed",
			Message: err.Error(),
		})
	}

	// Parse JWT expiration
	expiresIn, err := time.ParseDuration(ah.config.JWT.ExpiresIn)
	if err != nil {
		expiresIn = 24 * time.Hour // Default to 24 hours
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(user.ID, user.Email, user.Username, ah.config.JWT.Secret, expiresIn)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "token_generation_failed",
			Message: "Failed to generate authentication token",
		})
	}

	userResponse := ah.userService.ToUserResponse(user)

	return c.JSON(models.AuthResponse{
		User:  userResponse,
		Token: token,
	})
}

func (ah *AuthHandler) Me(c *fiber.Ctx) error {
	userID := c.Locals("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not found in context",
		})
	}

	user, err := ah.userService.GetUserByID(userID.(string))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
			Error:   "user_not_found",
			Message: "User not found",
		})
	}

	userResponse := ah.userService.ToUserResponse(user)
	return c.JSON(userResponse)
}

func (ah *AuthHandler) Logout(c *fiber.Ctx) error {
	// In a stateless JWT implementation, logout is typically handled client-side
	// by removing the token. However, we can add token blacklisting if needed.
	return c.JSON(fiber.Map{
		"message": "Successfully logged out",
	})
}
