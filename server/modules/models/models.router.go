package models

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"kancil/server/modules/models/handler"
	"kancil/server/modules/models/service"
)

// Routes registers /api/v1/models endpoints for multi-provider setup, custom routers, and orchestrator config.
func Routes(v1 fiber.Router, db *gorm.DB) {
	svc := service.New(db)
	h := handler.New(svc)

	grp := v1.Group("/models")
	grp.Get("/providers", h.ListProviders)
	grp.Put("/providers", h.SaveProvider)
	grp.Post("/providers/test", h.TestDraftProvider)
	grp.Post("/providers/:id/test", h.TestProvider)
	grp.Delete("/providers/:id", h.DeleteProvider)
	grp.Get("/routers", h.ListRouters)
	grp.Post("/routers", h.CreateRouter)
	grp.Post("/routers/generate-name", h.GenerateRouterName)
	grp.Post("/routers/improve-prompt", h.ImproveRouterPrompt)
	grp.Put("/routers/:id", h.UpdateRouter)
	grp.Delete("/routers/:id", h.DeleteRouter)
	grp.Post("/routers/:id/entries", h.AddRouterEntry)
	grp.Delete("/routers/:id/entries/:entryId", h.DeleteRouterEntry)
	grp.Put("/routers/:id/entries/reorder", h.ReorderRouterEntries)
	grp.Get("/orchestrator", h.GetOrchestrator)
	grp.Put("/orchestrator", h.SaveOrchestrator)
}
