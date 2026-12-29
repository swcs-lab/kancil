package handler

import (
	"github.com/gofiber/fiber/v2"

	"kancil/server/core/response"
	"kancil/server/modules/chat/model"
	"kancil/server/modules/chat/service"
)

// Handler serves HTTP endpoints for chat sessions and messages.
type Handler struct {
	svc *service.Service
}

// New creates a chat Handler.
func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// ListSessions returns registered chat sessions for a project_path ("" for no-project).
func (h *Handler) ListSessions(c *fiber.Ctx) error {
	projectPath := c.Query("project_path", "")
	items, err := h.svc.ListSessions(c.UserContext(), projectPath)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "chat_list_failed")
	}
	return response.Success(c, items)
}

// CreateSession registers a new chat session in master.db.
func (h *Handler) CreateSession(c *fiber.Ctx) error {
	var req model.CreateSessionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	session, err := h.svc.CreateSession(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "chat_create_failed")
	}
	return response.Created(c, session, "Created")
}

// ListMessages returns messages for a chat session.
func (h *Handler) ListMessages(c *fiber.Ctx) error {
	items, err := h.svc.ListMessages(c.UserContext(), c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "chat_messages_failed")
	}
	return response.Success(c, items)
}

// SendMessage persists a user prompt and returns the assistant reply.
func (h *Handler) SendMessage(c *fiber.Ctx) error {
	var req model.SendMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	res, err := h.svc.SendMessage(c.UserContext(), c.Params("id"), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "chat_send_failed")
	}
	return response.Success(c, res)
}

// GenerateTitle generates a concise title from the first prompt and updates the session.
func (h *Handler) GenerateTitle(c *fiber.Ctx) error {
	var req model.GenerateTitleRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	title, err := h.svc.GenerateTitle(c.UserContext(), c.Params("id"), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "chat_title_failed")
	}
	return response.Success(c, fiber.Map{"title": title})
}

// DeleteSession deletes a chat session and its messages.
func (h *Handler) DeleteSession(c *fiber.Ctx) error {
	if err := h.svc.DeleteSession(c.UserContext(), c.Params("id")); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "chat_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}
