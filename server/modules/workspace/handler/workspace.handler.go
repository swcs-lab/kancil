package handler

import (
	"github.com/gofiber/fiber/v2"

	"kancil/server/core/response"
	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service"
)

// Handler serves HTTP endpoints for workspace Explorer and Source Control.
type Handler struct {
	svc *service.Service
}

// New creates a workspace Handler.
func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// Tree lists directory entries inside the workspace root.
func (h *Handler) Tree(c *fiber.Ctx) error {
	relPath := c.Query("path", "")
	entries, err := h.svc.ListTree(relPath)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), "workspace_tree_failed")
	}
	return response.Success(c, fiber.Map{
		"root":    h.svc.RootName(),
		"path":    relPath,
		"entries": entries,
	})
}

// File reads a workspace text file for preview.
func (h *Handler) File(c *fiber.Ctx) error {
	relPath := c.Query("path", "")
	fileDTO, err := h.svc.ReadFile(relPath)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), "workspace_file_failed")
	}
	return response.Success(c, fileDTO)
}

// GitStatus returns current branch and changed files.
func (h *Handler) GitStatus(c *fiber.Ctx) error {
	st, err := h.svc.GitStatus(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "workspace_git_failed")
	}
	return response.Success(c, st)
}

// GitCommit stages and commits workspace changes.
func (h *Handler) GitCommit(c *fiber.Ctx) error {
	var req model.GitCommitRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	st, err := h.svc.CommitChanges(c.UserContext(), req.Message)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_commit_failed")
	}
	return response.Success(c, st, "Committed")
}

// GitGenerateMessage drafts a commit message from current workspace changes.
func (h *Handler) GitGenerateMessage(c *fiber.Ctx) error {
	msg, err := h.svc.GenerateCommitMessage(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_generate_commit_failed")
	}
	return response.Success(c, model.GitGenerateMessageResponse{Message: msg})
}
