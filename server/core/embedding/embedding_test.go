package embedding

import (
	"context"
	"os"
	"testing"
)

func TestEmbedEmptyInput(t *testing.T) {
	svc := &Service{modelPath: t.TempDir()}
	vectors, err := svc.Embed(context.Background(), []string{})
	if err != nil {
		t.Fatalf("expected nil error on empty slice, got %v", err)
	}
	if len(vectors) != 0 {
		t.Fatalf("expected 0 vectors, got %d", len(vectors))
	}
}

func TestEmbedUnreadyReturnsClearError(t *testing.T) {
	svc := &Service{modelPath: t.TempDir()}
	_, err := svc.EmbedSingle(context.Background(), "hello world")
	if err == nil {
		t.Fatalf("expected error when embedding model is not initialized")
	}
}

func TestEmbed384DimensionsIntegration(t *testing.T) {
	modelDir := os.Getenv("EMBEDDING_MODEL_PATH")
	if modelDir == "" {
		modelDir = "../../../models/all-MiniLM-L6-v2"
	}
	if detectONNXLibraryPath() == "" {
		t.Skip("skipping ONNX integration test: libonnxruntime shared library not found")
	}
	svc, err := NewService(modelDir)
	if err != nil || !svc.IsReady() {
		t.Skipf("skipping ONNX integration test: local model not available at %s (%v)", modelDir, err)
	}
	defer func() { _ = svc.Close() }()

	vec, err := svc.EmbedSingle(context.Background(), "Kancil is a local AI agent.")
	if err != nil {
		t.Fatalf("EmbedSingle failed: %v", err)
	}
	if len(vec) != DefaultDim {
		t.Fatalf("expected %d-dimensional vector, got %d", DefaultDim, len(vec))
	}
}
