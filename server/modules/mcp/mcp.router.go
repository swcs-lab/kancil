package mcp

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"kancil/server/modules/mcp/handler"
	"kancil/server/modules/mcp/service"
)

// Routes registers MCP server CRUD and test endpoints under /api/v1/mcp.
func Routes(v1 fiber.Router, db *gorm.DB) {
	svc := service.New(db)
	h := handler.New(svc)

	grp := v1.Group("/mcp")
	grp.Get("/", h.List)
	grp.Post("/", h.Create)
	grp.Put("/:id", h.Update)
	grp.Delete("/:id", h.Delete)
	grp.Post("/test", h.Test)
}
