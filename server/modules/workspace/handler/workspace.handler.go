package handler

import (
	"github.com/gofiber/fiber/v2"

	"kancil/server/core/response"
	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service"
)

// Handler serves HTTP endpoints for workspace Explorer, Folder Picker, and Source Control.
type Handler struct {
	svc *service.Service
}

// New creates a workspace Handler.
func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// PickFolder triggers the host OS native folder picker dialog.
func (h *Handler) PickFolder(c *fiber.Ctx) error {
	res, err := service.PickNativeFolder(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "workspace_pick_failed")
	}
	return response.Success(c, res)
}

// Browse lists host subdirectories for selecting a project folder.
func (h *Handler) Browse(c *fiber.Ctx) error {
	dirPath := c.Query("path", "")
	dto, err := h.svc.BrowseDirs(dirPath)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), "workspace_browse_failed")
	}
	return response.Success(c, dto)
}

// Tree lists directory entries inside the target workspace root.
func (h *Handler) Tree(c *fiber.Ctx) error {
	root := c.Query("root", "")
	relPath := c.Query("path", "")
	entries, err := h.svc.ListTree(root, relPath)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), "workspace_tree_failed")
	}
	return response.Success(c, fiber.Map{
		"root":    h.svc.RootName(root),
		"path":    relPath,
		"entries": entries,
	})
}

// File reads a workspace text file for preview.
func (h *Handler) File(c *fiber.Ctx) error {
	root := c.Query("root", "")
	relPath := c.Query("path", "")
	fileDTO, err := h.svc.ReadFile(root, relPath)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), "workspace_file_failed")
	}
	return response.Success(c, fileDTO)
}

// FileRaw streams a workspace file (such as images) directly.
func (h *Handler) FileRaw(c *fiber.Ctx) error {
	root := c.Query("root", "")
	relPath := c.Query("path", "")
	absPath, err := h.svc.ResolveFilePath(root, relPath)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), "workspace_file_failed")
	}
	return c.SendFile(absPath, false)
}

// SaveFile writes edited text/code content back to a workspace file.
func (h *Handler) SaveFile(c *fiber.Ctx) error {
	var req model.SaveFileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if req.Path == "" {
		return response.Error(c, fiber.StatusBadRequest, "file path is required", "workspace_file_failed")
	}
	if err := h.svc.SaveFile(req.Root, req.Path, req.Content); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_save_failed")
	}
	return response.Success(c, fiber.Map{"path": req.Path}, "Saved")
}

// CreateEntry creates a new file or folder inside root.
func (h *Handler) CreateEntry(c *fiber.Ctx) error {
	var req model.CreateEntryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if err := h.svc.CreateEntry(req.Root, req.Path, req.IsDir); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_create_failed")
	}
	return response.Created(c, fiber.Map{"path": req.Path}, "Created")
}

// RenameEntry renames or moves a file or folder inside root.
func (h *Handler) RenameEntry(c *fiber.Ctx) error {
	var req model.RenameEntryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if err := h.svc.RenameOrMoveEntry(req.Root, req.Source, req.Destination); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_rename_failed")
	}
	return response.Success(c, fiber.Map{"destination": req.Destination})
}

// DeleteEntry deletes a file or folder inside root.
func (h *Handler) DeleteEntry(c *fiber.Ctx) error {
	root := c.Query("root", "")
	relPath := c.Query("path", "")
	if err := h.svc.DeleteEntry(root, relPath); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// GitStatus returns current branch and changed files for the target root.
func (h *Handler) GitStatus(c *fiber.Ctx) error {
	root := c.Query("root", "")
	st, err := h.svc.GitStatus(c.UserContext(), root)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "workspace_git_failed")
	}
	return response.Success(c, st)
}

// GitGraph returns recent commit history for the Source Control Graph sub-tab.
func (h *Handler) GitGraph(c *fiber.Ctx) error {
	root := c.Query("root", "")
	graph, err := h.svc.GitGraph(c.UserContext(), root)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "workspace_graph_failed")
	}
	return response.Success(c, graph)
}

// GitCommit stages and commits changes under the target root.
func (h *Handler) GitCommit(c *fiber.Ctx) error {
	var req model.GitCommitRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	st, err := h.svc.CommitChanges(c.UserContext(), req.Root, req.Message)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_commit_failed")
	}
	return response.Success(c, st, "Committed")
}

// GitGenerateMessage drafts a commit message from current changes under the target root.
func (h *Handler) GitGenerateMessage(c *fiber.Ctx) error {
	var req model.GitGenerateMessageRequest
	_ = c.BodyParser(&req)
	msg, err := h.svc.GenerateCommitMessage(c.UserContext(), req.Root)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_generate_commit_failed")
	}
	return response.Success(c, model.GitGenerateMessageResponse{Message: msg})
}

// ListTabs returns persisted header tabs for a project_id scope.
func (h *Handler) ListTabs(c *fiber.Ctx) error {
	projectID := c.Query("project_id", "")
	tabs, err := h.svc.ListTabs(c.UserContext(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "workspace_tabs_failed")
	}
	return response.Success(c, tabs)
}

// UpsertTab creates or updates a persisted header tab.
func (h *Handler) UpsertTab(c *fiber.Ctx) error {
	var req model.UpsertTabRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	tab, err := h.svc.UpsertTab(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_tab_save_failed")
	}
	return response.Success(c, tab)
}

// ReorderTabs persists tab sort_order and active tab selection.
func (h *Handler) ReorderTabs(c *fiber.Ctx) error {
	var req model.ReorderTabsRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if err := h.svc.ReorderTabs(c.UserContext(), req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_tab_reorder_failed")
	}
	return response.Success(c, fiber.Map{"reordered": true})
}

// DeleteTab removes a persisted header tab.
func (h *Handler) DeleteTab(c *fiber.Ctx) error {
	if err := h.svc.DeleteTab(c.UserContext(), c.Params("id")); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "workspace_tab_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// ListProjects returns registered projects with UUIDv7 IDs.
func (h *Handler) ListProjects(c *fiber.Ctx) error {
	items, err := h.svc.ListProjects(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "workspace_projects_failed")
	}
	return response.Success(c, items)
}

// GetProject returns a single project by UUIDv7 ID.
func (h *Handler) GetProject(c *fiber.Ctx) error {
	item, err := h.svc.GetProjectByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error(), "workspace_project_not_found")
	}
	return response.Success(c, item)
}

// RegisterProject finds or creates a project record with UUIDv7 ID.
func (h *Handler) RegisterProject(c *fiber.Ctx) error {
	var req model.RegisterProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.RegisterProject(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "workspace_project_register_failed")
	}
	return response.Success(c, item)
}

// DeleteProject removes a registered project record.
func (h *Handler) DeleteProject(c *fiber.Ctx) error {
	if err := h.svc.DeleteProject(c.UserContext(), c.Params("id")); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "workspace_project_delete_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true})
}

// DiagnoseCode returns syntax diagnostics for unsaved code buffer content.
func (h *Handler) DiagnoseCode(c *fiber.Ctx) error {
	var req model.DiagnoseCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	items := h.svc.DiagnoseCode(c.UserContext(), req.Root, req.FilePath, req.Content)
	return response.Success(c, items)
}

// CompleteCode returns language-aware autocomplete suggestions at the cursor position.
func (h *Handler) CompleteCode(c *fiber.Ctx) error {
	var req model.CompleteCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	items := h.svc.CompleteCode(c.UserContext(), req)
	return response.Success(c, items)
}

// HoverCode returns symbol signature and documentation at the hovered cursor position.
func (h *Handler) HoverCode(c *fiber.Ctx) error {
	var req model.HoverCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	info := h.svc.HoverCode(c.UserContext(), req)
	return response.Success(c, info)
}
