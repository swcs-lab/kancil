package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds runtime configuration for Kancil.
type Config struct {
	Port               string
	DBPath             string
	VectorDBPath       string
	SessionDBPath      string
	JWTSecret          string
	HotReload          bool
	EmbeddingModelPath string
}

// Load reads environment variables (with optional .env) and applies safe defaults.
func Load() Config {
	_ = godotenv.Load()

	hotReload := strings.EqualFold(getEnv("HOT_RELOAD", "true"), "true")
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") && os.Getenv("HOT_RELOAD") == "" {
		hotReload = false
	}

	return Config{
		Port:               getEnv("PORT", "3000"),
		DBPath:             getEnv("KANCIL_DB_PATH", "storage/master.db"),
		VectorDBPath:       getEnv("KANCIL_VECTOR_DB_PATH", "storage/vector.db"),
		SessionDBPath:      getEnv("KANCIL_SESSION_DB_PATH", "storage/session.db"),
		JWTSecret:          getEnv("JWT_SECRET", "kancil-dev-secret-change-me"),
		HotReload:          hotReload,
		EmbeddingModelPath: getEnv("EMBEDDING_MODEL_PATH", "storage/models/all-MiniLM-L6-v2"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
