package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"kancil/server/core/response"
	"kancil/server/modules/memory/model"
	"kancil/server/modules/memory/service"
)

// Handler serves HTTP endpoints for Hindsight-style memory management.
type Handler struct {
	svc *service.Service
}

// New creates a memory Handler.
func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// ListBanks returns all memory banks.
func (h *Handler) ListBanks(c *fiber.Ctx) error {
	items, err := h.svc.ListBanks(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "memory_banks_failed")
	}
	return response.Success(c, items)
}

// CreateBank creates a memory bank.
func (h *Handler) CreateBank(c *fiber.Ctx) error {
	var req model.CreateBankRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.CreateBank(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "memory_bank_create_failed")
	}
	return response.Created(c, item, "Created")
}

// DeleteBank removes a memory bank and its contents.
func (h *Handler) DeleteBank(c *fiber.Ctx) error {
	id, err := parseUintParam(c, "id")
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid bank id", "invalid_id")
	}
	if err := h.svc.DeleteBank(c.UserContext(), id); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "memory_bank_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// ListMemories returns memories for a bank.
func (h *Handler) ListMemories(c *fiber.Ctx) error {
	bankID := uint(c.QueryInt("bank_id", 0))
	items, err := h.svc.ListMemories(c.UserContext(), bankID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "memories_list_failed")
	}
	return response.Success(c, items)
}

// GetGraph returns filtered memory nodes, computed semantic/temporal/entity/causal links, and bank counts.
func (h *Handler) GetGraph(c *fiber.Ctx) error {
	graph, err := h.svc.GetMemoryGraph(c.UserContext(), model.MemoryGraphQuery{
		BankID: uint(c.QueryInt("bank_id", 0)),
		Kind:   c.Query("kind", ""),
		Query:  c.Query("q", ""),
		Tag:    c.Query("tag", ""),
		Scope:  c.Query("scope", ""),
		Limit:  c.QueryInt("limit", 1000),
	})
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "memory_graph_failed")
	}
	return response.Success(c, graph)
}

// Retain saves a new memory item.
func (h *Handler) Retain(c *fiber.Ctx) error {
	var req model.RetainMemoryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.Retain(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "memory_retain_failed")
	}
	return response.Created(c, item, "Retained")
}

// Recall searches memories semantically or by keyword.
func (h *Handler) Recall(c *fiber.Ctx) error {
	var req model.RecallMemoryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	items, err := h.svc.Recall(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "memory_recall_failed")
	}
	return response.Success(c, items)
}

// DeleteMemory deletes a memory item.
func (h *Handler) DeleteMemory(c *fiber.Ctx) error {
	id, err := parseUintParam(c, "id")
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid memory id", "invalid_id")
	}
	if err := h.svc.DeleteMemory(c.UserContext(), id); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "memory_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// ListMentalModels lists mental models for a bank.
func (h *Handler) ListMentalModels(c *fiber.Ctx) error {
	bankID := uint(c.QueryInt("bank_id", 0))
	items, err := h.svc.ListMentalModels(c.UserContext(), bankID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "mental_models_list_failed")
	}
	return response.Success(c, items)
}

// CreateMentalModel creates a mental model.
func (h *Handler) CreateMentalModel(c *fiber.Ctx) error {
	var req model.CreateMentalModelRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.CreateMentalModel(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "mental_model_create_failed")
	}
	return response.Created(c, item, "Created")
}

// RefreshMentalModel refreshes a mental model from bank memories.
func (h *Handler) RefreshMentalModel(c *fiber.Ctx) error {
	id, err := parseUintParam(c, "id")
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid mental model id", "invalid_id")
	}
	item, err := h.svc.RefreshMentalModel(c.UserContext(), id)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "mental_model_refresh_failed")
	}
	return response.Success(c, item)
}

// DeleteMentalModel deletes a mental model.
func (h *Handler) DeleteMentalModel(c *fiber.Ctx) error {
	id, err := parseUintParam(c, "id")
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid mental model id", "invalid_id")
	}
	if err := h.svc.DeleteMentalModel(c.UserContext(), id); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "mental_model_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// ListDirectives lists directives for a bank.
func (h *Handler) ListDirectives(c *fiber.Ctx) error {
	bankID := uint(c.QueryInt("bank_id", 0))
	items, err := h.svc.ListDirectives(c.UserContext(), bankID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "directives_list_failed")
	}
	return response.Success(c, items)
}

// CreateDirective creates a directive.
func (h *Handler) CreateDirective(c *fiber.Ctx) error {
	var req model.CreateDirectiveRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.CreateDirective(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "directive_create_failed")
	}
	return response.Created(c, item, "Created")
}

// DeleteDirective deletes a directive.
func (h *Handler) DeleteDirective(c *fiber.Ctx) error {
	id, err := parseUintParam(c, "id")
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid directive id", "invalid_id")
	}
	if err := h.svc.DeleteDirective(c.UserContext(), id); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "directive_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

func parseUintParam(c *fiber.Ctx, name string) (uint, error) {
	v, err := strconv.ParseUint(c.Params(name), 10, 64)
	if err != nil || v == 0 {
		return 0, fiber.ErrBadRequest
	}
	return uint(v), nil
}
