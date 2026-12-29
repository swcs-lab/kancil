package chat

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"kancil/server/modules/chat/handler"
	"kancil/server/modules/chat/service"
)

// Routes registers chat session and message endpoints under /api/v1/chats.
func Routes(v1 fiber.Router, db *gorm.DB) {
	svc := service.New(db)
	h := handler.New(svc)

	grp := v1.Group("/chats")
	grp.Get("/", h.ListSessions)
	grp.Post("/", h.CreateSession)
	grp.Get("/:id/messages", h.ListMessages)
	grp.Post("/:id/messages", h.SendMessage)
	grp.Post("/:id/messages/stream", h.SendMessageStream)
	grp.Post("/:id/generate-title", h.GenerateTitle)
	grp.Delete("/:id", h.DeleteSession)
}
