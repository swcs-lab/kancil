package handler

import (
	"github.com/gofiber/fiber/v2"

	"kancil/server/core/response"
	"kancil/server/modules/embedding/service"
)

// Handler handles HTTP requests for local embedding model catalog, recommendation, and download.
type Handler struct {
	svc *service.Service
}

// New creates a new embedding Handler.
func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// List handles GET /api/v1/embedding-models?use_case=...&language=...
func (h *Handler) List(c *fiber.Ctx) error {
	req := service.RecommendRequest{
		UseCase:  c.Query("use_case"),
		Language: c.Query("language"),
	}
	res, err := h.svc.GetCatalog(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "embedding_catalog_failed")
	}
	return response.Success(c, res)
}

// Recommend handles POST /api/v1/embedding-models/recommend using unsaved onboarding provider settings.
func (h *Handler) Recommend(c *fiber.Ctx) error {
	var req service.RecommendRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	res, err := h.svc.GetCatalog(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "embedding_recommend_failed")
	}
	return response.Success(c, res)
}

// Download handles POST /api/v1/embedding-models/download.
func (h *Handler) Download(c *fiber.Ctx) error {
	var req service.DownloadRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	vectorDim, err := h.svc.DownloadModel(c.UserContext(), req.ModelID)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "embedding_download_failed")
	}
	return response.Success(c, fiber.Map{
		"downloaded": true,
		"model_id":   req.ModelID,
		"vector_dim": vectorDim,
	})
}
