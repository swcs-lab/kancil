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
	// DefaultModelID is the default Hugging Face model used for offline 384-dim embeddings.
	DefaultModelID = "sentence-transformers/all-MiniLM-L6-v2"
	// DefaultDim is the default vector dimension produced by all-MiniLM-L6-v2.
	DefaultDim = 384
)

// Embedder defines the local offline text embedding service contract.
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	EmbedSingle(ctx context.Context, text string) ([]float32, error)
	IsReady() bool
	ModelPath() string
	ModelID() string
	Dimensions() int
	SetDimensions(dim int)
	IsModelDownloaded(modelID string) bool
	DownloadAndInit(ctx context.Context) error
	DownloadAndInitModel(ctx context.Context, modelID string) error
	Close() error
}

// Service wraps a singleton hugot ONNX Runtime session and feature-extraction pipeline.
type Service struct {
	mu        sync.Mutex
	baseDir   string
	modelID   string
	modelPath string
	dim       int
	session   *hugot.Session
	pipeline  *pipelines.FeatureExtractionPipeline
}

// NewService creates an embedding Service and eagerly loads the pipeline if a local model is already present.
func NewService(modelPath string) (*Service, error) {
	return NewServiceWithModel(modelPath, DefaultModelID, DefaultDim)
}

// NewServiceWithModel creates an embedding Service targeting a persisted modelID and vectorDim.
func NewServiceWithModel(modelPath, modelID string, vectorDim int) (*Service, error) {
	if strings.TrimSpace(modelPath) == "" {
		modelPath = filepath.Join("storage", "models", "all-MiniLM-L6-v2")
	}
	baseDir := filepath.Dir(modelPath)
	if baseDir == "" || baseDir == "." {
		baseDir = filepath.Join("storage", "models")
	}
	if strings.TrimSpace(modelID) == "" {
		modelID = DefaultModelID
	}
	if vectorDim <= 0 {
		vectorDim = DefaultDim
	}
	svc := &Service{
		baseDir:   baseDir,
		modelID:   modelID,
		modelPath: modelPath,
		dim:       vectorDim,
	}

	if resolved := svc.findExistingModelDir(modelID); resolved != "" {
		if err := svc.initPipeline(context.Background(), modelID, resolved); err != nil {
			return svc, err
		}
	}
	return svc, nil
}

// ModelID returns the active Hugging Face model identifier.
func (s *Service) ModelID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.modelID
}

// ModelPath returns the configured or active local model directory.
func (s *Service) ModelPath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.modelPath
}

// Dimensions returns the embedding vector dimension of the active model.
func (s *Service) Dimensions() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dim > 0 {
		return s.dim
	}
	return DefaultDim
}

// SetDimensions updates the active model vector dimension.
func (s *Service) SetDimensions(dim int) {
	if dim <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dim = dim
}

// IsReady reports whether the ONNX session and embedding pipeline are initialized.
func (s *Service) IsReady() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.session != nil && s.pipeline != nil
}

// IsModelDownloaded checks if a catalog model ID already exists on disk.
func (s *Service) IsModelDownloaded(modelID string) bool {
	return s.findExistingModelDir(modelID) != ""
}

// DownloadAndInit downloads and initializes the default embedding model.
func (s *Service) DownloadAndInit(ctx context.Context) error {
	return s.DownloadAndInitModel(ctx, DefaultModelID)
}

// DownloadAndInitModel downloads the specified modelID from Hugging Face if missing and initializes the pipeline.
func (s *Service) DownloadAndInitModel(ctx context.Context, modelID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	targetID := strings.TrimSpace(modelID)
	if targetID == "" {
		targetID = DefaultModelID
	}

	if existing := s.findExistingModelDir(targetID); existing != "" {
		return s.initPipeline(ctx, targetID, existing)
	}

	if err := os.MkdirAll(s.baseDir, 0o750); err != nil {
		return fmt.Errorf("create models directory: %w", err)
	}

	dlOpts := hugot.NewDownloadOptions()
	downloadedPath, err := hugot.DownloadModel(ctx, targetID, s.baseDir, dlOpts)
	if err != nil && strings.Contains(err.Error(), "multiple .onnx files") {
		dlOpts.OnnxFilePath = pickPreferredOnnxPath(err.Error())
		downloadedPath, err = hugot.DownloadModel(ctx, targetID, s.baseDir, dlOpts)
	}
	if err != nil {
		return fmt.Errorf("download %s: %w", targetID, err)
	}

	return s.initPipeline(ctx, targetID, downloadedPath)
}

func pickPreferredOnnxPath(errMsg string) string {
	idx := strings.Index(errMsg, "onnxFilePaths:")
	if idx < 0 {
		return "onnx/model.onnx"
	}
	candidates := strings.Fields(errMsg[idx+len("onnxFilePaths:"):])
	preferred := []string{"onnx/model.onnx", "model.onnx", "onnx/model_quantized.onnx", "onnx/model_qint8_avx2.onnx"}
	for _, pref := range preferred {
		for _, c := range candidates {
			if c == pref {
				return c
			}
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return "onnx/model.onnx"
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
	if len(out.Embeddings) > 0 && len(out.Embeddings[0]) > 0 {
		s.dim = len(out.Embeddings[0])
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

func (s *Service) initPipeline(ctx context.Context, modelID, resolvedDir string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.session != nil && s.pipeline != nil && s.modelPath == resolvedDir {
		return nil
	}

	// Close previous session if switching models
	if s.session != nil {
		_ = s.session.Destroy()
		s.session = nil
		s.pipeline = nil
	}

	var ortOpts []options.WithOption
	if libPath := detectONNXLibraryPath(); libPath != "" {
		ortOpts = append(ortOpts, options.WithOnnxLibraryPath(libPath))
	}

	session, err := hugot.NewORTSession(ctx, ortOpts...)
	if err != nil {
		return fmt.Errorf("initialize ONNX Runtime session: %w", err)
	}

	onnxFilename := findOnnxFilename(resolvedDir)
	cfg := hugot.FeatureExtractionConfig{
		ModelPath:    resolvedDir,
		Name:         "kancil-embedding",
		OnnxFilename: onnxFilename,
	}
	pipeline, err := session.NewPipeline(cfg)
	if err != nil {
		_ = session.Destroy()
		return fmt.Errorf("create feature-extraction pipeline from %s: %w", resolvedDir, err)
	}

	s.session = session
	s.pipeline = pipeline
	s.modelID = modelID
	s.modelPath = resolvedDir
	return nil
}

func findOnnxFilename(dir string) string {
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".onnx") {
				return e.Name()
			}
		}
	}
	if entries, err := os.ReadDir(filepath.Join(dir, "onnx")); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".onnx") {
				return filepath.Join("onnx", e.Name())
			}
		}
	}
	return "model.onnx"
}

func (s *Service) findExistingModelDir(modelID string) string {
	sanitized := strings.ReplaceAll(modelID, "/", "_")
	candidates := []string{
		filepath.Join(s.baseDir, sanitized),
	}
	if modelID == DefaultModelID {
		candidates = append(candidates, s.modelPath)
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
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".onnx") {
				return true
			}
		}
	}
	if entries, err := os.ReadDir(filepath.Join(dir, "onnx")); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".onnx") {
				return true
			}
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
