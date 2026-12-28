package embedding

import (
	"io/fs"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	coreembed "kancil/server/core/embedding"
	"kancil/server/core/vector"
	"kancil/server/modules/embedding/handler"
	"kancil/server/modules/embedding/service"
)

// Routes registers embedding catalog, recommendation, and download endpoints under /api/v1/embedding-models.
func Routes(v1 fiber.Router, db *gorm.DB, embedder coreembed.Embedder, vectorStore *vector.SQLiteVectorStore, webFS fs.FS) {
	svc := service.New(db, embedder, vectorStore, webFS)
	h := handler.New(svc)

	grp := v1.Group("/embedding-models")
	grp.Get("/", h.List)
	grp.Post("/recommend", h.Recommend)
	grp.Post("/download", h.Download)
}
