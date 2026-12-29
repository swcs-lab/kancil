package router

import (
	"bytes"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"gorm.io/gorm"

	"kancil/server/core/embedding"
	"kancil/server/core/realtime"
	"kancil/server/core/response"
	"kancil/server/core/vector"
	embeddingmod "kancil/server/modules/embedding"
	"kancil/server/modules/chat"
	"kancil/server/modules/mcp"
	"kancil/server/modules/memory"
	"kancil/server/modules/models"
	"kancil/server/modules/setup"
	"kancil/server/modules/workspace"
)

type htmlTemplateData struct {
	Lang         string
	Dir          string
	Title        string
	Description  string
	SiteName     string
	ThemeColor   string
	Robots       string
	CanonicalURL string
	FaviconIco   string
}

type embedRequest struct {
	Texts []string `json:"texts"`
}

// NewApp configures Fiber v2 routes, /ws/hot-reload, /ws/workspace, /api/v1 endpoints, and embedded Vue SPA serving.
func NewApp(db *gorm.DB, embedder embedding.Embedder, vectorStore *vector.SQLiteVectorStore, sessionVectorStore *vector.SQLiteVectorStore, webFS fs.FS, version string, hotReload bool) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "Kancil",
		DisableStartupMessage: true,
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
		Next: func(c *fiber.Ctx) bool {
			return strings.HasPrefix(c.Path(), "/ws")
		},
	}))
	app.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${ip} | ${method} | ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
		Next: func(c *fiber.Ctx) bool {
			p := c.Path()
			return !strings.HasPrefix(p, "/api") && !strings.HasPrefix(p, "/ws")
		},
	}))
	app.Use(cors.New())

	bootID := strconv.FormatInt(time.Now().UnixNano(), 36)
	app.Use("/ws", realtime.WebSocketUpgradeMiddleware())
	app.Get("/ws/hot-reload", func(c *fiber.Ctx) error {
		if !hotReload {
			return c.SendStatus(fiber.StatusForbidden)
		}
		return realtime.HotReloadWebSocketHandler(bootID)(c)
	})
	app.Get("/ws/workspace", realtime.WorkspaceWebSocketHandler(realtime.DefaultWorkspaceHub))

	v1 := app.Group("/api/v1")
	v1.Get("/health", func(c *fiber.Ctx) error {
		sqlDB, err := db.DB()
		dbOK := err == nil && sqlDB.Ping() == nil
		return response.Success(c, fiber.Map{
			"status":          "ok",
			"version":         version,
			"database":        dbOK,
			"embedding_ready": embedder != nil && embedder.IsReady(),
		})
	})

	v1.Post("/embed", func(c *fiber.Ctx) error {
		if embedder == nil {
			return response.Error(c, fiber.StatusServiceUnavailable, "embedding service unavailable", "embedding_unavailable")
		}
		var req embedRequest
		if err := c.BodyParser(&req); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "invalid request body", "invalid_body")
		}
		vectors, err := embedder.Embed(c.UserContext(), req.Texts)
		if err != nil {
			return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "embed_failed")
		}
		return response.Success(c, fiber.Map{
			"embeddings": vectors,
			"dimensions": embedder.Dimensions(),
		})
	})

	setup.Routes(v1, db, embedder, vectorStore)
	embeddingmod.Routes(v1, db, embedder, vectorStore, webFS)
	workspace.Routes(v1, db)
	mcp.Routes(v1, db)
	memory.Routes(v1, db, embedder, vectorStore)
	models.Routes(v1, db)
	chat.Routes(v1, db, embedder, sessionVectorStore)

	// Never fall back to SPA index.html for unknown API routes.
	app.Use("/api/*", func(c *fiber.Ctx) error {
		return response.Error(c, fiber.StatusNotFound, "API endpoint not found", "not_found")
	})

	indexTmpl := loadIndexTemplate(webFS)

	renderSPA := func(c *fiber.Ctx) error {
		data := htmlTemplateData{
			Lang:         "en",
			Dir:          "ltr",
			Title:        "Kancil",
			Description:  "A straightforward AI Agent pairing a pure Go + LangChainGo backend with a clean Vue.js UI.",
			SiteName:     "Kancil",
			ThemeColor:   "#10b981",
			Robots:       "index,follow",
			CanonicalURL: c.BaseURL() + c.OriginalURL(),
			FaviconIco:   "/favicon.ico",
		}
		if indexTmpl == nil {
			return c.Status(fiber.StatusInternalServerError).SendString("index.html template missing")
		}
		var buf bytes.Buffer
		if err := indexTmpl.Execute(&buf, data); err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
		return c.Send(buf.Bytes())
	}

	app.Get("/", renderSPA)

	staticHandler := filesystem.New(filesystem.Config{
		Root:   http.FS(webFS),
		Browse: false,
	})

	app.Use("/", func(c *fiber.Ctx) error {
		reqPath := strings.TrimPrefix(path.Clean(c.Path()), "/")
		if reqPath != "" && reqPath != "." && reqPath != "index.html" {
			if f, err := webFS.Open(reqPath); err == nil {
				_ = f.Close()
				return staticHandler(c)
			}
		}
		return renderSPA(c)
	})

	return app
}

func loadIndexTemplate(webFS fs.FS) *template.Template {
	raw, err := fs.ReadFile(webFS, "index.html")
	if err != nil {
		return nil
	}
	tmpl, err := template.New("index.html").Parse(string(raw))
	if err != nil {
		return nil
	}
	return tmpl
}
