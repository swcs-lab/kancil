package workspace

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"kancil/server/modules/workspace/handler"
	"kancil/server/modules/workspace/service"
)

// Routes registers workspace explorer, folder picker, and source control endpoints under /api/v1/workspace.
func Routes(v1 fiber.Router, db *gorm.DB) {
	svc := service.New(db)
	h := handler.New(svc)

	grp := v1.Group("/workspace")
	grp.Post("/pick-folder", h.PickFolder)
	grp.Get("/browse", h.Browse)
	grp.Get("/tree", h.Tree)
	grp.Get("/file", h.File)
	grp.Get("/file-raw", h.FileRaw)
	grp.Put("/file", h.SaveFile)
	grp.Post("/diagnostics", h.DiagnoseCode)
	grp.Post("/completions", h.CompleteCode)
	grp.Post("/hover", h.HoverCode)
	grp.Post("/create", h.CreateEntry)
	grp.Post("/rename", h.RenameEntry)
	grp.Delete("/entry", h.DeleteEntry)
	grp.Get("/git", h.GitStatus)
	grp.Get("/git/graph", h.GitGraph)
	grp.Post("/git/commit", h.GitCommit)
	grp.Post("/git/generate-message", h.GitGenerateMessage)
	grp.Get("/tabs", h.ListTabs)
	grp.Post("/tabs", h.UpsertTab)
	grp.Put("/tabs/reorder", h.ReorderTabs)
	grp.Delete("/tabs/:id", h.DeleteTab)
	grp.Get("/projects", h.ListProjects)
	grp.Get("/projects/:id", h.GetProject)
	grp.Post("/projects", h.RegisterProject)
	grp.Delete("/projects/:id", h.DeleteProject)
}
