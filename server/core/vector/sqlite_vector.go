package vector

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/viant/sqlite-vec/engine"
	"github.com/viant/sqlite-vec/vec"
	vecvector "github.com/viant/sqlite-vec/vector"
)

// VectorDocument represents a stored document and metadata in sqlite-vec.
type VectorDocument struct {
	Namespace    string `json:"namespace"`
	SourceID     string `json:"source_id"`
	Content      string `json:"content"`
	MetadataJSON string `json:"metadata_json"`
	ModelID      string `json:"model_id"`
	VectorDim    int    `json:"vector_dim"`
}

// UpsertInput contains the fields required to insert or update a vector document.
type UpsertInput struct {
	Namespace    string
	SourceID     string
	Content      string
	MetadataJSON string
	Vector       []float32
}

// SearchResult represents a vector similarity match from viant/sqlite-vec.
type SearchResult struct {
	Document VectorDocument `json:"document"`
	Score    float64        `json:"score"`
}

// SQLiteVectorStore manages Pure-Go vector storage and MATCH search via github.com/viant/sqlite-vec.
// Regular relational tables remain on glebarez/sqlite; vector indexes live in a dedicated sqlite-vec database.
type SQLiteVectorStore struct {
	mu        sync.RWMutex
	db        *sql.DB
	dbPath    string
	vectorDim int
	modelID   string
}

// NewSQLiteVectorStore opens a Pure-Go viant/sqlite-vec database and configures defaultDim and modelID.
func NewSQLiteVectorStore(dbPath string, defaultDim int, modelID string) (*SQLiteVectorStore, error) {
	if strings.TrimSpace(dbPath) == "" {
		dbPath = filepath.Join("storage", "vector.db")
	}
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file::memory:") {
		if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				return nil, fmt.Errorf("create sqlite-vec storage dir: %w", err)
			}
		}
	}

	db, err := engine.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite-vec database: %w", err)
	}
	// Keep a single underlying connection so virtual table module registration is always visible.
	db.SetMaxOpenConns(1)

	if err := vec.Register(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("register sqlite-vec module: %w", err)
	}

	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure sqlite-vec pragmas: %w", err)
	}

	vtabDDL := fmt.Sprintf(
		`CREATE VIRTUAL TABLE IF NOT EXISTS vec_docs USING vec(doc_id, dbpath='%s', cover_distance=cosine)`,
		strings.ReplaceAll(dbPath, "'", "''"),
	)
	if _, err := db.Exec(vtabDDL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create vec_docs virtual table: %w", err)
	}

	shadowDDL := `CREATE TABLE IF NOT EXISTS _vec_vec_docs (
		dataset_id      TEXT NOT NULL,
		id              TEXT NOT NULL,
		content         TEXT,
		meta            TEXT,
		embedding       BLOB,
		embedding_model TEXT,
		vector_dim      INTEGER NOT NULL DEFAULT 384,
		scn             INTEGER NOT NULL DEFAULT 1,
		archived        INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY(dataset_id, id)
	)`
	if _, err := db.Exec(shadowDDL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create _vec_vec_docs shadow table: %w", err)
	}

	if defaultDim <= 0 {
		defaultDim = 384
	}
	return &SQLiteVectorStore{
		db:        db,
		dbPath:    dbPath,
		vectorDim: defaultDim,
		modelID:   strings.TrimSpace(modelID),
	}, nil
}

// Close closes the underlying sqlite-vec database connection.
func (s *SQLiteVectorStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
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

// VectorDim returns the currently enforced vector dimension for sqlite-vec storage.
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

// Upsert stores or replaces a vector document in _vec_vec_docs after verifying len(Vector) == store.VectorDim().
func (s *SQLiteVectorStore) Upsert(ctx context.Context, input UpsertInput) (*VectorDocument, error) {
	s.mu.RLock()
	db := s.db
	expectedDim := s.vectorDim
	activeModel := s.modelID
	s.mu.RUnlock()

	if db == nil {
		return nil, errors.New("sqlite-vec store is not initialized")
	}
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

	encoded, err := vecvector.EncodeEmbedding(input.Vector)
	if err != nil {
		return nil, fmt.Errorf("encode embedding: %w", err)
	}

	query := `INSERT INTO _vec_vec_docs (dataset_id, id, content, meta, embedding, embedding_model, vector_dim, scn, archived)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, 0)
		ON CONFLICT(dataset_id, id) DO UPDATE SET
			content = excluded.content,
			meta = excluded.meta,
			embedding = excluded.embedding,
			embedding_model = excluded.embedding_model,
			vector_dim = excluded.vector_dim,
			scn = _vec_vec_docs.scn + 1,
			archived = 0`
	if _, err := db.ExecContext(ctx, query, ns, src, input.Content, input.MetadataJSON, encoded, activeModel, expectedDim); err != nil {
		return nil, fmt.Errorf("upsert sqlite-vec document: %w", err)
	}

	return &VectorDocument{
		Namespace:    ns,
		SourceID:     src,
		Content:      input.Content,
		MetadataJSON: input.MetadataJSON,
		ModelID:      activeModel,
		VectorDim:    expectedDim,
	}, nil
}

// Search performs vector similarity search using sqlite-vec MATCH queries after verifying len(queryVector) == store.VectorDim().
func (s *SQLiteVectorStore) Search(ctx context.Context, namespace string, queryVector []float32, topK int) ([]SearchResult, error) {
	s.mu.RLock()
	db := s.db
	expectedDim := s.vectorDim
	s.mu.RUnlock()

	if db == nil {
		return nil, errors.New("sqlite-vec store is not initialized")
	}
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

	encodedQuery, err := vecvector.EncodeEmbedding(queryVector)
	if err != nil {
		return nil, fmt.Errorf("encode query vector: %w", err)
	}

	rows, err := db.QueryContext(ctx,
		`SELECT doc_id, match_score
		 FROM vec_docs
		 WHERE dataset_id = ? AND doc_id MATCH ?
		 LIMIT ?`,
		ns, encodedQuery, topK,
	)
	if err != nil {
		return nil, fmt.Errorf("sqlite-vec MATCH query: %w", err)
	}

	type rawHit struct {
		id    string
		score float64
	}
	var hits []rawHit
	for rows.Next() {
		var h rawHit
		if err := rows.Scan(&h.id, &h.score); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan sqlite-vec match: %w", err)
		}
		hits = append(hits, h)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	results := make([]SearchResult, 0, len(hits))
	for _, h := range hits {
		var doc VectorDocument
		doc.Namespace = ns
		doc.SourceID = h.id
		err := db.QueryRowContext(ctx,
			`SELECT COALESCE(content, ''), COALESCE(meta, ''), COALESCE(embedding_model, ''), vector_dim
			 FROM _vec_vec_docs
			 WHERE dataset_id = ? AND id = ? AND vector_dim = ?`,
			ns, h.id, expectedDim,
		).Scan(&doc.Content, &doc.MetadataJSON, &doc.ModelID, &doc.VectorDim)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			return nil, fmt.Errorf("fetch sqlite-vec document metadata: %w", err)
		}
		results = append(results, SearchResult{
			Document: doc,
			Score:    h.score,
		})
	}
	return results, nil
}

// Delete removes a vector document from _vec_vec_docs by namespace and sourceID.
func (s *SQLiteVectorStore) Delete(ctx context.Context, namespace, sourceID string) error {
	s.mu.RLock()
	db := s.db
	s.mu.RUnlock()

	if db == nil {
		return errors.New("sqlite-vec store is not initialized")
	}

	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}
	src := strings.TrimSpace(sourceID)
	if src == "" {
		return errors.New("source_id is required")
	}

	if _, err := db.ExecContext(ctx, `DELETE FROM _vec_vec_docs WHERE dataset_id = ? AND id = ?`, ns, src); err != nil {
		return fmt.Errorf("delete sqlite-vec document: %w", err)
	}
	return nil
}
