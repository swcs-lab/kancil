package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"kancil/server/core/response"
	"kancil/server/modules/models/model"
	"kancil/server/modules/models/service"
)

// Handler serves HTTP endpoints for /api/v1/models/*.
type Handler struct {
	svc *service.Service
}

// New creates a models Handler.
func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// ListProviders returns all configured providers (or filtered by ?provider_type=).
func (h *Handler) ListProviders(c *fiber.Ctx) error {
	items, err := h.svc.ListProviders(c.UserContext(), c.Query("provider_type"))
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "models_providers_failed")
	}
	return response.Success(c, items)
}

// SaveProvider upserts a provider configuration.
func (h *Handler) SaveProvider(c *fiber.Ctx) error {
	var req model.SaveProviderConfigRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.SaveProvider(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "models_provider_save_failed")
	}
	return response.Success(c, item)
}

// DeleteProvider removes a provider account by ID.
func (h *Handler) DeleteProvider(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "invalid provider id", "invalid_id")
	}
	if err := h.svc.DeleteProvider(c.UserContext(), uint(id)); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "models_provider_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// TestProvider tests connectivity for a specific saved provider account ID.
func (h *Handler) TestProvider(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "invalid provider id", "invalid_id")
	}
	res, err := h.svc.TestProvider(c.UserContext(), uint(id))
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error(), "models_provider_not_found")
	}
	return response.Success(c, res)
}

// TestDraftProvider tests unsaved provider credentials inside the Add Account modal.
func (h *Handler) TestDraftProvider(c *fiber.Ctx) error {
	var req model.SaveProviderConfigRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	res := h.svc.TestDraftProvider(c.UserContext(), req)
	return response.Success(c, res)
}

// ListRouters returns all custom routers and their entries.
func (h *Handler) ListRouters(c *fiber.Ctx) error {
	items, err := h.svc.ListRouters(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "models_routers_failed")
	}
	return response.Success(c, items)
}

// CreateRouter creates a new custom router.
func (h *Handler) CreateRouter(c *fiber.Ctx) error {
	var req model.CreateRouterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.CreateRouter(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "models_router_create_failed")
	}
	return response.Created(c, item, "Created")
}

// UpdateRouter updates a router's name and system prompt.
func (h *Handler) UpdateRouter(c *fiber.Ctx) error {
	var req model.UpdateRouterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.UpdateRouter(c.UserContext(), c.Params("id"), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "models_router_update_failed")
	}
	return response.Success(c, item)
}

// GenerateRouterName uses AI to suggest a router name.
func (h *Handler) GenerateRouterName(c *fiber.Ctx) error {
	var req model.RouterAIRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	name, err := h.svc.GenerateRouterName(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "models_router_ai_failed")
	}
	return response.Success(c, model.RouterAIResponse{Name: name})
}

// ImproveRouterPrompt uses AI to refine a router system prompt.
func (h *Handler) ImproveRouterPrompt(c *fiber.Ctx) error {
	var req model.RouterAIRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	prompt, err := h.svc.ImproveRouterPrompt(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "models_router_ai_failed")
	}
	return response.Success(c, model.RouterAIResponse{Prompt: prompt})
}

// DeleteRouter deletes a router.
func (h *Handler) DeleteRouter(c *fiber.Ctx) error {
	if err := h.svc.DeleteRouter(c.UserContext(), c.Params("id")); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "models_router_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// AddRouterEntry adds a model entry to a router.
func (h *Handler) AddRouterEntry(c *fiber.Ctx) error {
	var req model.AddRouterEntryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.AddRouterEntry(c.UserContext(), c.Params("id"), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "models_entry_add_failed")
	}
	return response.Created(c, item, "Created")
}

// DeleteRouterEntry deletes a model entry from a router.
func (h *Handler) DeleteRouterEntry(c *fiber.Ctx) error {
	if err := h.svc.DeleteRouterEntry(c.UserContext(), c.Params("id"), c.Params("entryId")); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "models_entry_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// ReorderRouterEntries updates model priority order inside a router.
func (h *Handler) ReorderRouterEntries(c *fiber.Ctx) error {
	var req model.ReorderRouterEntriesRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if err := h.svc.ReorderRouterEntries(c.UserContext(), c.Params("id"), req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "models_entry_reorder_failed")
	}
	return response.Success(c, fiber.Map{"reordered": true})
}

// GetOrchestrator returns the orchestrator model setting.
func (h *Handler) GetOrchestrator(c *fiber.Ctx) error {
	item, err := h.svc.GetOrchestratorSetting(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "models_orchestrator_failed")
	}
	return response.Success(c, item)
}

// SaveOrchestrator saves the orchestrator model setting.
func (h *Handler) SaveOrchestrator(c *fiber.Ctx) error {
	var req model.OrchestratorSettingDTO
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.SaveOrchestratorSetting(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "models_orchestrator_save_failed")
	}
	return response.Success(c, item)
}
