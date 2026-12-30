package handlers

import (
	"context"
	"finalProject/internal/responses"
	"finalProject/internal/services"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authSvc services.AuthService
}

func NewAuthHandler(authSvc services.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "invalid json")
	}

	result, err := h.authSvc.Register(context.Background(), req.Name, req.Email, req.Password)
	if err != nil {
		return responses.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return responses.SuccessStatus(c, fiber.StatusCreated, result)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "invalid json")
	}

	result, err := h.authSvc.Login(context.Background(), req.Email, req.Password)
	if err != nil {
		return responses.Error(c, fiber.StatusUnauthorized, err.Error())
	}
	return responses.Success(c, result)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "invalid json")
	}

	tokens, err := h.authSvc.Refresh(context.Background(), req.RefreshToken)
	if err != nil {
		return responses.Error(c, fiber.StatusUnauthorized, err.Error())
	}
	return responses.Success(c, tokens)
}
