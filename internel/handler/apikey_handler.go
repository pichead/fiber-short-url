package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/usecase"
	"github.com/pichead/short-core-api/internel/utils/res"
)

type APIKeyHandler struct {
	apiKeyUsecase *usecase.APIKeyUsecase
	res           res.Res
}

func NewAPIKeyHandler(apiKeyUsecase *usecase.APIKeyUsecase, res res.Res) *APIKeyHandler {
	return &APIKeyHandler{apiKeyUsecase: apiKeyUsecase, res: res}
}

func (h *APIKeyHandler) Generate(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	apiKey, err := h.apiKeyUsecase.Generate(uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(h.res.Error(err.Error(), fiber.StatusInternalServerError))
	}

	return c.Status(fiber.StatusCreated).JSON(h.res.Success("api key generated", fiber.StatusCreated, apiKey))
}

func (h *APIKeyHandler) GetMyKeys(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	keys, err := h.apiKeyUsecase.GetByUserID(uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(h.res.Error(err.Error(), fiber.StatusInternalServerError))
	}

	return c.Status(fiber.StatusOK).JSON(h.res.Success("ok", fiber.StatusOK, keys))
}

func (h *APIKeyHandler) Revoke(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(h.res.Error("invalid id", fiber.StatusBadRequest))
	}

	if err := h.apiKeyUsecase.Revoke(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(h.res.Error(err.Error(), fiber.StatusInternalServerError))
	}

	return c.Status(fiber.StatusOK).JSON(h.res.Success("revoked", fiber.StatusOK, nil))
}
