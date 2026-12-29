package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"kancil/server/core/response"
	"kancil/server/modules/mcp/model"
	"kancil/server/modules/mcp/service"
)

// Handler serves HTTP endpoints for MCP server management and testing.
type Handler struct {
	svc *service.Service
}

// New creates an MCP Handler.
func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// List returns all configured MCP servers from master.db.
func (h *Handler) List(c *fiber.Ctx) error {
	items, err := h.svc.List()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "mcp_list_failed")
	}
	return response.Success(c, items)
}

// Create stores a new MCP server in master.db.
func (h *Handler) Create(c *fiber.Ctx) error {
	var req model.SaveMCPServerRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.Create(req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "mcp_create_failed")
	}
	return response.Created(c, item, "Created")
}

// Update modifies an existing MCP server in master.db.
func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "invalid server id", "invalid_id")
	}
	var req model.SaveMCPServerRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.Update(uint(id), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "mcp_update_failed")
	}
	return response.Success(c, item, "Updated")
}

// Delete removes an MCP server from master.db.
func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "invalid server id", "invalid_id")
	}
	if err := h.svc.Delete(uint(id)); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "mcp_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// Test verifies MCP server connectivity and discovers available tools.
func (h *Handler) Test(c *fiber.Ctx) error {
	var req model.TestMCPRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	res, err := h.svc.Test(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "mcp_test_failed")
	}
	return response.Success(c, res)
}
