package setup

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"kancil/server/core/embedding"
	"kancil/server/modules/setup/handler"
	"kancil/server/modules/setup/service"
)

// Routes registers onboarding and setup endpoints under /api/v1/setup.
func Routes(v1 fiber.Router, db *gorm.DB, embedder embedding.Embedder) {
	svc := service.New(db, embedder)
	h := handler.New(svc)

	grp := v1.Group("/setup")
	grp.Get("/status", h.Status)
	grp.Post("/models", h.Models)
	grp.Post("/test-connection", h.TestConnection)
	grp.Get("/embedding/status", h.EmbeddingStatus)
	grp.Post("/embedding/download", h.DownloadEmbedding)
	grp.Post("/import", h.Import)
	grp.Post("/progress", h.SaveProgress)
	grp.Post("/persona/generate-name", h.GeneratePersonaName)
	grp.Post("/persona/improve-prompt", h.ImprovePersonaPrompt)
	grp.Post("/generate-summary", h.GenerateSummary)
	grp.Post("/complete", h.Complete)
	grp.Post("/unlock", h.Unlock)
}
