package handler

import (
	"github.com/gofiber/fiber/v2"

	"kancil/server/core/response"
	"kancil/server/modules/setup/model"
	"kancil/server/modules/setup/service"
)

// Handler handles HTTP requests for onboarding and setup.
type Handler struct {
	svc *service.Service
}

// New creates a new setup Handler.
func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// Status returns the current onboarding and password lock status.
func (h *Handler) Status(c *fiber.Ctx) error {
	status, err := h.svc.GetStatus(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "setup_status_failed")
	}
	return response.Success(c, status)
}

// TestConnection validates provider credentials/endpoint with a short prompt.
func (h *Handler) TestConnection(c *fiber.Ctx) error {
	var req model.TestConnectionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if req.ProviderType == "" {
		return response.Error(c, fiber.StatusUnprocessableEntity, "provider_type is required", "validation_error")
	}

	res := h.svc.TestConnection(c.UserContext(), req)
	return response.Success(c, res)
}

// Models returns live available models for the selected provider.
func (h *Handler) Models(c *fiber.Ctx) error {
	var req model.TestConnectionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if req.ProviderType == "" {
		return response.Error(c, fiber.StatusUnprocessableEntity, "provider_type is required", "validation_error")
	}

	models, errMsg := h.svc.ListModels(c.UserContext(), req)
	return response.Success(c, fiber.Map{
		"models": models,
		"error":  errMsg,
	})
}

// EmbeddingStatus reports whether the local offline ONNX embedding model is ready.
func (h *Handler) EmbeddingStatus(c *fiber.Ctx) error {
	return response.Success(c, h.svc.GetEmbeddingStatus())
}

// DownloadEmbedding downloads and initializes the offline ONNX embedding model.
func (h *Handler) DownloadEmbedding(c *fiber.Ctx) error {
	st, err := h.svc.DownloadEmbeddingModel(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "embedding_download_failed")
	}
	return response.Success(c, st, "Embedding model ready")
}

// Import parses uploaded .zip or .md files into skills, workflows, and rules.
func (h *Handler) Import(c *fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid multipart form", "invalid_form")
	}
	files := form.File["files"]
	if len(files) == 0 {
		files = form.File["file"]
	}

	items, err := h.svc.ImportFiles(c.UserContext(), files)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), "import_failed")
	}
	return response.Success(c, fiber.Map{
		"items": items,
	})
}

// DeleteImport removes an imported skill/workflow/rule from storage, SQLite, and vector.db.
func (h *Handler) DeleteImport(c *fiber.Ctx) error {
	slug := c.Params("slug")
	if err := h.svc.DeleteImportedItem(c.UserContext(), slug); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "delete_import_failed")
	}
	return response.Success(c, fiber.Map{"deleted": true, "slug": slug})
}

// ExploreSkills searches skills.sh for discoverable agent skills.
func (h *Handler) ExploreSkills(c *fiber.Ctx) error {
	q := c.Query("q", "")
	items, err := h.svc.ExploreSkills(c.UserContext(), q)
	if err != nil {
		return response.Error(c, fiber.StatusBadGateway, err.Error(), "skills_explore_failed")
	}
	return response.Success(c, items)
}

// InstallSkill installs a remote skill from skills.sh into ./storage/skills and vector.db.
func (h *Handler) InstallSkill(c *fiber.Ctx) error {
	var req model.InstallRemoteSkillRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	item, err := h.svc.InstallRemoteSkill(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "skills_install_failed")
	}
	return response.Created(c, item, "Installed")
}

// ToggleSkill enables or disables an installed skill.
func (h *Handler) ToggleSkill(c *fiber.Ctx) error {
	slug := c.Params("slug")
	var req model.ToggleSkillRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if err := h.svc.ToggleSkill(c.UserContext(), slug, req.Enabled); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "skills_toggle_failed")
	}
	return response.Success(c, fiber.Map{"slug": slug, "enabled": req.Enabled})
}

// GenerateSummary produces an AI-generated summary of the onboarding choices.
func (h *Handler) GenerateSummary(c *fiber.Ctx) error {
	var req model.GenerateSummaryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if req.ProviderType == "" {
		return response.Error(c, fiber.StatusUnprocessableEntity, "provider_type is required", "validation_error")
	}

	res := h.svc.GenerateSummary(c.UserContext(), req)
	return response.Success(c, res)
}

// Complete persists onboarding settings and marks Kancil as initialized.
func (h *Handler) Complete(c *fiber.Ctx) error {
	var req model.CompleteSetupRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}

	status, err := h.svc.CompleteSetup(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "setup_complete_failed")
	}
	return response.Created(c, status, "Setup completed")
}

// SaveProgress persists partial onboarding step and field values into SQLite settings.
func (h *Handler) SaveProgress(c *fiber.Ctx) error {
	var req model.SaveProgressRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}

	status, err := h.svc.SaveProgress(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "setup_progress_failed")
	}
	return response.Success(c, status)
}

// GeneratePersonaName generates a persona name using the configured AI provider and optional system prompt context.
func (h *Handler) GeneratePersonaName(c *fiber.Ctx) error {
	var req model.PersonaAIRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	res, err := h.svc.GeneratePersonaName(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "persona_name_failed")
	}
	return response.Success(c, res)
}

// ImprovePersonaPrompt refines a draft system prompt (>= 50 non-space characters) using the configured AI provider.
func (h *Handler) ImprovePersonaPrompt(c *fiber.Ctx) error {
	var req model.PersonaAIRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	res, err := h.svc.ImprovePersonaPrompt(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "persona_improve_failed")
	}
	return response.Success(c, res)
}

// UpdateLanguage persists the user's preferred interface language into SQLite settings.
func (h *Handler) UpdateLanguage(c *fiber.Ctx) error {
	var req struct {
		Language string `json:"language"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	if err := h.svc.UpdateLanguage(c.UserContext(), req.Language); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "update_language_failed")
	}
	return response.Success(c, fiber.Map{"language": req.Language})
}

// Unlock verifies the access password for a password-protected instance.
func (h *Handler) Unlock(c *fiber.Ctx) error {
	var req model.UnlockRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
	}
	ok, err := h.svc.VerifyPassword(c.UserContext(), req.Password)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "unlock_failed")
	}
	if !ok {
		return response.Error(c, fiber.StatusUnauthorized, "Invalid password", "invalid_password")
	}
	return response.Success(c, fiber.Map{"unlocked": true})
}

// ListInstalledSkills returns all installed skill items from master.db.
func (h *Handler) ListInstalledSkills(c *fiber.Ctx) error {
	items, err := h.svc.ListInstalledSkills(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "skills_list_failed")
	}
	return response.Success(c, items)
}
