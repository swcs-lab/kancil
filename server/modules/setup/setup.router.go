package setup

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"kancil/server/modules/setup/handler"
	"kancil/server/modules/setup/service"
)

// Routes registers onboarding and setup endpoints under /api/v1/setup.
func Routes(v1 fiber.Router, db *gorm.DB) {
	svc := service.New(db)
	h := handler.New(svc)

	grp := v1.Group("/setup")
	grp.Get("/status", h.Status)
	grp.Post("/models", h.Models)
	grp.Post("/test-connection", h.TestConnection)
	grp.Post("/import", h.Import)
	grp.Post("/generate-summary", h.GenerateSummary)
	grp.Post("/complete", h.Complete)
	grp.Post("/unlock", h.Unlock)
}
