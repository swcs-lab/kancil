// Package main is the entrypoint that embeds the built frontend and starts the Go Fiber server.
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"syscall"

	"kancil/server/config"
	"kancil/server/core/embedding"
	"kancil/server/router"
	"kancil/server/version"
)

//go:embed all:web/dist
var embeddedFrontend embed.FS

// Version defaults to version.AppVersion ("v0" locally, replaced in CI release builds) and can also be overridden via -ldflags.
var Version = version.AppVersion

func main() {
	if len(os.Args) >= 2 && (os.Args[1] == "version" || os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println(Version)
		return
	}

	cfg := config.Load()

	db, err := config.NewDatabase(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	embedder, err := embedding.NewService(cfg.EmbeddingModelPath)
	if err != nil {
		log.Printf("Embedding model not loaded yet (%v); available for download in onboarding.", err)
	} else if embedder.IsReady() {
		log.Printf("Offline Embedding (ONNX): %s ready", embedder.ModelPath())
	}

	webFS, err := fs.Sub(embeddedFrontend, "web/dist")
	if err != nil {
		log.Fatalf("failed to load embedded frontend: %v", err)
	}

	app := router.NewApp(db, embedder, webFS, Version, cfg.HotReload)

	fmt.Printf("Kancil v%s (SWCS Foundation)\n", Version)
	log.Printf("Main SQLite (Pure Go): %s", cfg.DBPath)
	log.Printf("Router: %d endpoints registered", len(app.GetRoutes(true)))
	log.Printf("Listening on http://127.0.0.1:%s", cfg.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		_ = app.Shutdown()
	}()

	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server exited: %v", err)
	}

	if embedder != nil {
		if err := embedder.Close(); err != nil {
			log.Printf("warning: failed to close embedding session: %v", err)
		}
	}

	db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
	if sqlDB, dbErr := db.DB(); dbErr == nil {
		_ = sqlDB.Close()
	}
}
