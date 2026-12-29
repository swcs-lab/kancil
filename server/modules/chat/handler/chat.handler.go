package handler

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"strings"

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

// ListMessages returns messages for a chat session (with optional ?limit=30&before_id= cursor pagination).
func (h *Handler) ListMessages(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 0)
	beforeID := c.QueryInt("before_id", 0)
	if limit > 0 {
		items, hasMore, err := h.svc.ListMessagesPaginated(c.UserContext(), c.Params("id"), limit, beforeID)
		if err != nil {
			return response.Error(c, fiber.StatusInternalServerError, err.Error(), "chat_messages_failed")
		}
		return response.Success(c, fiber.Map{
			"items":    items,
			"has_more": hasMore,
		})
	}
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

// SendMessageStream streams live thinking, reasoning, and text deltas via SSE.
func (h *Handler) SendMessageStream(c *fiber.Ctx) error {
	sessionID := strings.TrimSpace(c.Params("id"))
	var req model.SendMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if strings.TrimSpace(req.Content) == "" {
		return response.Error(c, fiber.StatusBadRequest, "content is required", "invalid_body")
	}

	c.Set(fiber.HeaderContentType, "text/event-stream")
	c.Set(fiber.HeaderCacheControl, "no-cache")
	c.Set(fiber.HeaderConnection, "keep-alive")

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		res, err := h.svc.SendMessageStream(context.Background(), sessionID, req, func(kind, title, content string) {
			switch kind {
			case "thinking_delta", "reasoning_delta", "text_delta":
				writeSSE(w, "delta", map[string]string{
					"item_type": kind,
					"title":     title,
					"content":   content,
				})
			default:
				writeSSE(w, "trace", map[string]string{
					"item_type": kind,
					"title":     title,
					"content":   content,
				})
			}
		})
		if err != nil {
			writeSSE(w, "error", map[string]string{"error": err.Error()})
			return
		}
		writeSSE(w, "done", res)
	})
	return nil
}

func writeSSE(w *bufio.Writer, event string, data any) {
	raw, err := json.Marshal(data)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(raw))
	_ = w.Flush()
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

// ResolveToolApproval unblocks a waiting tool call in Review/Auto execution mode.
func (h *Handler) ResolveToolApproval(c *fiber.Ctx) error {
	var req model.ToolApprovalRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if strings.TrimSpace(req.ApprovalID) == "" {
		return response.Error(c, fiber.StatusBadRequest, "approval_id is required", "invalid_body")
	}
	resolved := h.svc.ResolveToolApproval(req.ApprovalID, req.Approved)
	return response.Success(c, fiber.Map{"resolved": resolved})
}

// ListArtifacts returns persisted Plan and Review artifacts for a project_path and optional kind.
func (h *Handler) ListArtifacts(c *fiber.Ctx) error {
	projectPath := c.Query("project_path", "")
	kind := c.Query("kind", "")
	items, err := h.svc.ListArtifacts(c.UserContext(), projectPath, kind)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "chat_artifacts_failed")
	}
	return response.Success(c, items)
}

// ProceedArtifact marks a Plan artifact as approved/executed.
func (h *Handler) ProceedArtifact(c *fiber.Ctx) error {
	item, err := h.svc.MarkArtifactStatus(c.UserContext(), c.Params("artifactId"), "approved")
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "chat_artifact_proceed_failed")
	}
	return response.Success(c, item)
}

// DeleteArtifact deletes a persisted Plan or Review artifact.
func (h *Handler) DeleteArtifact(c *fiber.Ctx) error {
	if err := h.svc.DeleteArtifact(c.UserContext(), c.Params("artifactId")); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "chat_artifact_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}
