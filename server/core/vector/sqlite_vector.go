package vector

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

// VectorDocument stores a text chunk and its fixed-dimension embedding vector in Pure-Go SQLite.
type VectorDocument struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Namespace    string    `gorm:"size:128;not null;index:idx_vector_ns_dim" json:"namespace"`
	SourceID     string    `gorm:"size:255;not null;index" json:"source_id"`
	Content      string    `gorm:"type:text;not null" json:"content"`
	MetadataJSON string    `gorm:"type:text" json:"metadata_json"`
	ModelID      string    `gorm:"size:255;not null" json:"model_id"`
	VectorDim    int       `gorm:"not null;index:idx_vector_ns_dim" json:"vector_dim"`
	Embedding    []byte    `gorm:"type:blob;not null" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (VectorDocument) TableName() string {
	return "vector_documents"
}

// UpsertInput contains the fields required to insert or update a vector document.
type UpsertInput struct {
	Namespace    string
	SourceID     string
	Content      string
	MetadataJSON string
	Vector       []float32
}

// SearchResult represents a vector similarity match from Pure-Go SQLite.
type SearchResult struct {
	Document VectorDocument `json:"document"`
	Score    float64        `json:"score"`
}

// Migrate creates or updates the vector_documents table in SQLite.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&VectorDocument{})
}

// SQLiteVectorStore manages Pure-Go vector storage and cosine similarity search with strict dimension enforcement.
type SQLiteVectorStore struct {
	mu        sync.RWMutex
	db        *gorm.DB
	vectorDim int
	modelID   string
}

// NewSQLiteVectorStore initializes a Pure-Go SQLite vector store configured to defaultDim and modelID.
func NewSQLiteVectorStore(db *gorm.DB, defaultDim int, modelID string) *SQLiteVectorStore {
	if defaultDim <= 0 {
		defaultDim = 384
	}
	return &SQLiteVectorStore{
		db:        db,
		vectorDim: defaultDim,
		modelID:   strings.TrimSpace(modelID),
	}
}

// SetVectorConfig updates the active vector dimension and model ID to match the selected embedding model.
func (s *SQLiteVectorStore) SetVectorConfig(vectorDim int, modelID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if vectorDim > 0 {
		s.vectorDim = vectorDim
	}
	if strings.TrimSpace(modelID) != "" {
		s.modelID = strings.TrimSpace(modelID)
	}
}

// VectorDim returns the currently enforced vector dimension for SQLite vector storage.
func (s *SQLiteVectorStore) VectorDim() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.vectorDim
}

// ModelID returns the currently associated embedding model ID.
func (s *SQLiteVectorStore) ModelID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.modelID
}

// Upsert stores or updates a vector document after verifying len(Vector) == store.VectorDim().
func (s *SQLiteVectorStore) Upsert(ctx context.Context, input UpsertInput) (*VectorDocument, error) {
	if s.db == nil {
		return nil, errors.New("vector store database is not initialized")
	}

	s.mu.RLock()
	expectedDim := s.vectorDim
	activeModel := s.modelID
	s.mu.RUnlock()

	if len(input.Vector) != expectedDim {
		return nil, fmt.Errorf("vector dimension mismatch: got %d, expected %d for model %q", len(input.Vector), expectedDim, activeModel)
	}

	ns := strings.TrimSpace(input.Namespace)
	if ns == "" {
		ns = "default"
	}
	src := strings.TrimSpace(input.SourceID)
	if src == "" {
		return nil, errors.New("source_id is required")
	}

	blob := encodeFloat32s(input.Vector)

	var existing VectorDocument
	err := s.db.WithContext(ctx).
		Where("namespace = ? AND source_id = ?", ns, src).
		First(&existing).Error
	if err == nil {
		existing.Content = input.Content
		existing.MetadataJSON = input.MetadataJSON
		existing.ModelID = activeModel
		existing.VectorDim = expectedDim
		existing.Embedding = blob
		if saveErr := s.db.WithContext(ctx).Save(&existing).Error; saveErr != nil {
			return nil, saveErr
		}
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	doc := VectorDocument{
		Namespace:    ns,
		SourceID:     src,
		Content:      input.Content,
		MetadataJSON: input.MetadataJSON,
		ModelID:      activeModel,
		VectorDim:    expectedDim,
		Embedding:    blob,
	}
	if createErr := s.db.WithContext(ctx).Create(&doc).Error; createErr != nil {
		return nil, createErr
	}
	return &doc, nil
}

// Search performs cosine similarity search across documents in namespace matching store.VectorDim().
func (s *SQLiteVectorStore) Search(ctx context.Context, namespace string, queryVector []float32, topK int) ([]SearchResult, error) {
	if s.db == nil {
		return nil, errors.New("vector store database is not initialized")
	}

	s.mu.RLock()
	expectedDim := s.vectorDim
	s.mu.RUnlock()

	if len(queryVector) != expectedDim {
		return nil, fmt.Errorf("query vector dimension mismatch: got %d, expected %d", len(queryVector), expectedDim)
	}
	if topK <= 0 {
		topK = 5
	}

	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}

	var docs []VectorDocument
	if err := s.db.WithContext(ctx).
		Where("namespace = ? AND vector_dim = ?", ns, expectedDim).
		Find(&docs).Error; err != nil {
		return nil, err
	}

	results := make([]SearchResult, 0, len(docs))
	for _, d := range docs {
		vec := decodeFloat32s(d.Embedding)
		if len(vec) != expectedDim {
			continue
		}
		results = append(results, SearchResult{
			Document: d,
			Score:    cosineSimilarity(queryVector, vec),
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
	if len(results) > topK {
		results = results[:topK]
	}
	return results, nil
}

func encodeFloat32s(vec []float32) []byte {
	buf := make([]byte, len(vec)*4)
	for i, v := range vec {
		binary.LittleEndian.PutUint32(buf[i*4:(i+1)*4], math.Float32bits(v))
	}
	return buf
}

func decodeFloat32s(blob []byte) []float32 {
	if len(blob)%4 != 0 {
		return nil
	}
	out := make([]float32, len(blob)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(blob[i*4 : (i+1)*4]))
	}
	return out
}

func cosineSimilarity(a, b []float32) float64 {
	var dot, normA, normB float64
	for i := range a {
		fa := float64(a[i])
		fb := float64(b[i])
		dot += fa * fb
		normA += fa * fa
		normB += fb * fb
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
