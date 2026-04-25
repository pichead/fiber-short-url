package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/config"
	"github.com/pichead/short-core-api/internel/usecase"
	jwtutil "github.com/pichead/short-core-api/internel/utils/jwt"
	"github.com/pichead/short-core-api/internel/utils/res"
)

type UserHandler struct {
	userUsecase *usecase.UserUsecase
	jwtUtil     jwtutil.Jwt
	res         res.Res
	cfg         *config.Config
}

func NewUserHandler(userUsecase *usecase.UserUsecase, jwtUtil jwtutil.Jwt, res res.Res, cfg *config.Config) *UserHandler {
	return &UserHandler{userUsecase: userUsecase, jwtUtil: jwtUtil, res: res, cfg: cfg}
}

type registerRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *UserHandler) Register(c fiber.Ctx) error {
	var req registerRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(h.res.Error("invalid request body", fiber.StatusBadRequest))
	}

	user, err := h.userUsecase.Register(req.Email, req.Username, req.Password)
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(h.res.Error(err.Error(), fiber.StatusConflict))
	}

	return c.Status(fiber.StatusCreated).JSON(h.res.Success("registered", fiber.StatusCreated, user))
}

func (h *UserHandler) Login(c fiber.Ctx) error {
	var req loginRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(h.res.Error("invalid request body", fiber.StatusBadRequest))
	}

	user, err := h.userUsecase.Login(req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error(err.Error(), fiber.StatusUnauthorized))
	}

	token, err := h.jwtUtil.GenerateToken(h.cfg.AppName, jwt.MapClaims{
		"id":       user.ID.String(),
		"email":    user.Email,
		"username": user.Username,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(h.res.Error("failed to generate token", fiber.StatusInternalServerError))
	}

	return c.Status(fiber.StatusOK).JSON(h.res.Success("login success", fiber.StatusOK, fiber.Map{"token": token}))
}

func (h *UserHandler) Me(c fiber.Ctx) error {
	idStr, ok := c.Locals("userID").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	user, err := h.userUsecase.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(h.res.Error("user not found", fiber.StatusNotFound))
	}

	return c.Status(fiber.StatusOK).JSON(h.res.Success("ok", fiber.StatusOK, user))
}
