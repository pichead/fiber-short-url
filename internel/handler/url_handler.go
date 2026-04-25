package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/usecase"
	"github.com/pichead/short-core-api/internel/utils/res"
)

type URLHandler struct {
	urlUsecase *usecase.URLUsecase
	res        res.Res
}

func NewURLHandler(urlUsecase *usecase.URLUsecase, res res.Res) *URLHandler {
	return &URLHandler{urlUsecase: urlUsecase, res: res}
}

type shortenRequest struct {
	URL string `json:"url"`
}

func (h *URLHandler) Shorten(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	var req shortenRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(h.res.Error("invalid request body", fiber.StatusBadRequest))
	}

	url, err := h.urlUsecase.Shorten(uid, req.URL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(h.res.Error(err.Error(), fiber.StatusInternalServerError))
	}

	return c.Status(fiber.StatusCreated).JSON(h.res.Success("created", fiber.StatusCreated, url))
}

func (h *URLHandler) Redirect(c fiber.Ctx) error {
	key := c.Params("key")

	url, err := h.urlUsecase.Resolve(key)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(h.res.Error("url not found", fiber.StatusNotFound))
	}

	return c.Redirect().To(url.Original)
}

func (h *URLHandler) GetMyURLs(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	urls, err := h.urlUsecase.GetByUserID(uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(h.res.Error(err.Error(), fiber.StatusInternalServerError))
	}

	return c.Status(fiber.StatusOK).JSON(h.res.Success("ok", fiber.StatusOK, urls))
}

func (h *URLHandler) Delete(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(h.res.Error("unauthorized", fiber.StatusUnauthorized))
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(h.res.Error("invalid id", fiber.StatusBadRequest))
	}

	if err := h.urlUsecase.Delete(id, uid); err != nil {
		if err.Error() == "forbidden" {
			return c.Status(fiber.StatusForbidden).JSON(h.res.Error("forbidden", fiber.StatusForbidden))
		}
		return c.Status(fiber.StatusNotFound).JSON(h.res.Error(err.Error(), fiber.StatusNotFound))
	}

	return c.Status(fiber.StatusOK).JSON(h.res.Success("deleted", fiber.StatusOK, nil))
}
