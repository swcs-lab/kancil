package vector

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openTestVectorDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate vector_documents: %v", err)
	}
	return db
}

func TestSQLiteVectorStoreEnforcesModelDimension(t *testing.T) {
	db := openTestVectorDB(t)
	store := NewSQLiteVectorStore(db, 768, "intfloat/multilingual-e5-base")

	if store.VectorDim() != 768 {
		t.Fatalf("expected VectorDim 768, got %d", store.VectorDim())
	}

	// Reject mismatched dimension (e.g. 384 when store is configured for 768)
	wrongVec := make([]float32, 384)
	if _, err := store.Upsert(context.Background(), UpsertInput{
		Namespace: "docs",
		SourceID:  "doc-wrong",
		Content:   "mismatch test",
		Vector:    wrongVec,
	}); err == nil {
		t.Fatalf("expected dimension mismatch error, got nil")
	}

	// Accept exact 768-dim vector and return it on Search
	vec1 := make([]float32, 768)
	vec1[0] = 1.0
	vec2 := make([]float32, 768)
	vec2[1] = 1.0

	if _, err := store.Upsert(context.Background(), UpsertInput{
		Namespace: "docs",
		SourceID:  "doc-1",
		Content:   "Kancil Pure-Go SQLite vector",
		Vector:    vec1,
	}); err != nil {
		t.Fatalf("upsert doc-1 failed: %v", err)
	}
	if _, err := store.Upsert(context.Background(), UpsertInput{
		Namespace: "docs",
		SourceID:  "doc-2",
		Content:   "Other topic",
		Vector:    vec2,
	}); err != nil {
		t.Fatalf("upsert doc-2 failed: %v", err)
	}

	results, err := store.Search(context.Background(), "docs", vec1, 2)
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Document.SourceID != "doc-1" || results[0].Document.VectorDim != 768 {
		t.Fatalf("unexpected top match: %+v", results[0])
	}
}
