package embedding

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/knights-analytics/hugot"
	"github.com/knights-analytics/hugot/options"
	"github.com/knights-analytics/hugot/pipelines"
)

const (
	// DefaultModelID is the Hugging Face model used for offline 384-dim embeddings.
	DefaultModelID = "sentence-transformers/all-MiniLM-L6-v2"
	// DefaultDim is the vector dimension produced by all-MiniLM-L6-v2.
	DefaultDim = 384
)

// Embedder defines the local offline text embedding service contract.
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	EmbedSingle(ctx context.Context, text string) ([]float32, error)
	IsReady() bool
	ModelPath() string
	ModelID() string
	DownloadAndInit(ctx context.Context) error
	Close() error
}

// Service wraps a singleton hugot ONNX Runtime session and feature-extraction pipeline.
type Service struct {
	mu        sync.Mutex
	modelPath string
	session   *hugot.Session
	pipeline  *pipelines.FeatureExtractionPipeline
}

// NewService creates an embedding Service and eagerly loads the pipeline if the local model is already present.
func NewService(modelPath string) (*Service, error) {
	if strings.TrimSpace(modelPath) == "" {
		modelPath = filepath.Join("models", "all-MiniLM-L6-v2")
	}
	svc := &Service{modelPath: modelPath}

	if resolved := svc.findExistingModelDir(); resolved != "" {
		if err := svc.initPipeline(context.Background(), resolved); err != nil {
			return svc, err
		}
	}
	return svc, nil
}

// ModelID returns the Hugging Face model identifier.
func (s *Service) ModelID() string {
	return DefaultModelID
}

// ModelPath returns the configured local model directory.
func (s *Service) ModelPath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.modelPath
}

// IsReady reports whether the ONNX session and embedding pipeline are initialized.
func (s *Service) IsReady() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.session != nil && s.pipeline != nil
}

// DownloadAndInit downloads sentence-transformers/all-MiniLM-L6-v2 if missing and initializes the pipeline.
func (s *Service) DownloadAndInit(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if existing := s.findExistingModelDir(); existing != "" {
		return s.initPipeline(ctx, existing)
	}

	destParent := filepath.Dir(s.modelPath)
	if destParent == "" || destParent == "." {
		destParent = "models"
	}
	if err := os.MkdirAll(destParent, 0o750); err != nil {
		return fmt.Errorf("create models directory: %w", err)
	}

	dlOpts := hugot.NewDownloadOptions()
	dlOpts.OnnxFilePath = "onnx/model.onnx"
	downloadedPath, err := hugot.DownloadModel(ctx, DefaultModelID, destParent, dlOpts)
	if err != nil {
		return fmt.Errorf("download %s: %w", DefaultModelID, err)
	}

	return s.initPipeline(ctx, downloadedPath)
}

// Embed computes embeddings for a slice of texts in a thread-safe manner.
func (s *Service) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.pipeline == nil {
		return nil, errors.New("embedding model is not initialized; download the model first")
	}

	out, err := s.pipeline.RunPipeline(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("run embedding pipeline: %w", err)
	}
	if out == nil {
		return [][]float32{}, nil
	}
	return out.Embeddings, nil
}

// EmbedSingle computes a single embedding vector for one text string.
func (s *Service) EmbedSingle(ctx context.Context, text string) ([]float32, error) {
	vectors, err := s.Embed(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(vectors) == 0 {
		return nil, errors.New("no embedding vector returned")
	}
	return vectors[0], nil
}

// Close releases the ONNX Runtime session resources cleanly.
func (s *Service) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pipeline = nil
	if s.session != nil {
		err := s.session.Destroy()
		s.session = nil
		return err
	}
	return nil
}

func (s *Service) initPipeline(ctx context.Context, resolvedDir string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.session != nil && s.pipeline != nil {
		return nil
	}

	var ortOpts []options.WithOption
	if libPath := detectONNXLibraryPath(); libPath != "" {
		ortOpts = append(ortOpts, options.WithOnnxLibraryPath(libPath))
	}

	session, err := hugot.NewORTSession(ctx, ortOpts...)
	if err != nil {
		return fmt.Errorf("initialize ONNX Runtime session: %w", err)
	}

	onnxFilename := "model.onnx"
	if _, err := os.Stat(filepath.Join(resolvedDir, "onnx", "model.onnx")); err == nil {
		onnxFilename = filepath.Join("onnx", "model.onnx")
	}

	cfg := hugot.FeatureExtractionConfig{
		ModelPath:    resolvedDir,
		Name:         "kancil-all-MiniLM-L6-v2",
		OnnxFilename: onnxFilename,
	}
	pipeline, err := session.NewPipeline(cfg)
	if err != nil {
		_ = session.Destroy()
		return fmt.Errorf("create feature-extraction pipeline from %s: %w", resolvedDir, err)
	}

	s.session = session
	s.pipeline = pipeline
	s.modelPath = resolvedDir
	return nil
}

func (s *Service) findExistingModelDir() string {
	candidates := []string{
		s.modelPath,
		filepath.Join(filepath.Dir(s.modelPath), "sentence-transformers_all-MiniLM-L6-v2"),
	}
	for _, dir := range candidates {
		if dir == "" {
			continue
		}
		if hasONNXModelFiles(dir) {
			return dir
		}
	}
	return ""
}

func hasONNXModelFiles(dir string) bool {
	tokPath := filepath.Join(dir, "tokenizer.json")
	if _, err := os.Stat(tokPath); err != nil {
		return false
	}
	onnxCandidates := []string{
		filepath.Join(dir, "model.onnx"),
		filepath.Join(dir, "onnx", "model.onnx"),
	}
	for _, p := range onnxCandidates {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

func detectONNXLibraryPath() string {
	if envPath := strings.TrimSpace(os.Getenv("ONNX_RUNTIME_PATH")); envPath != "" {
		if info, err := os.Stat(envPath); err == nil {
			if info.IsDir() {
				return envPath
			}
			return filepath.Dir(envPath)
		}
	}

	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		candidates = []string{
			"/opt/homebrew/lib/libonnxruntime.dylib",
			"/usr/local/lib/libonnxruntime.dylib",
		}
	case "linux":
		candidates = []string{
			"/usr/local/lib/libonnxruntime.so",
			"/usr/lib/libonnxruntime.so",
			"/usr/lib/x86_64-linux-gnu/libonnxruntime.so",
			"/usr/lib/aarch64-linux-gnu/libonnxruntime.so",
		}
	}

	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return filepath.Dir(p)
		}
	}
	return ""
}
