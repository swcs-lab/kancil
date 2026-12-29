package memory

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"kancil/server/core/embedding"
	"kancil/server/core/vector"
	"kancil/server/modules/memory/handler"
	"kancil/server/modules/memory/service"
)

// Routes registers Hindsight-style memory endpoints under /api/v1/memories.
func Routes(v1 fiber.Router, db *gorm.DB, embedder embedding.Embedder, vectorStore *vector.SQLiteVectorStore) {
	svc := service.New(db, embedder, vectorStore)
	h := handler.New(svc)

	grp := v1.Group("/memories")
	grp.Get("/banks", h.ListBanks)
	grp.Post("/banks", h.CreateBank)
	grp.Delete("/banks/:id", h.DeleteBank)

	grp.Get("/", h.ListMemories)
	grp.Get("/graph", h.GetGraph)
	grp.Post("/retain", h.Retain)
	grp.Post("/recall", h.Recall)
	grp.Delete("/:id", h.DeleteMemory)

	grp.Get("/mental-models", h.ListMentalModels)
	grp.Post("/mental-models", h.CreateMentalModel)
	grp.Post("/mental-models/:id/refresh", h.RefreshMentalModel)
	grp.Delete("/mental-models/:id", h.DeleteMentalModel)

	grp.Get("/directives", h.ListDirectives)
	grp.Post("/directives", h.CreateDirective)
	grp.Delete("/directives/:id", h.DeleteDirective)
}
