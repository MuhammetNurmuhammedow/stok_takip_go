package handlers

import (
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/services"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Username == "" || req.Password == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Username and password are required")
	}

	resp, err := h.authService.Login(c.Context(), req)
	if err != nil {
		switch err {
		case services.ErrInvalidCredentials:
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Invalid username or password")
		case services.ErrTenantSuspended:
			return utils.ErrorResponse(c, fiber.StatusForbidden, "Account suspended")
		case services.ErrLicenseExpired:
			return utils.ErrorResponse(c, fiber.StatusForbidden, "License expired")
		default:
			return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Login failed")
		}
	}

	return utils.SuccessResponse(c, resp)
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	user, err := h.authService.GetUserByID(c.Context(), userID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "User not found")
	}

	return utils.SuccessResponse(c, user)
}
