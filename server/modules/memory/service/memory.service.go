package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"kancil/server/core/embedding"
	"kancil/server/core/vector"
	"kancil/server/modules/memory/model"
)

// Service manages Hindsight-style memory banks, memories (Retain/Recall), mental models, and directives.
type Service struct {
	db          *gorm.DB
	embedder    embedding.Embedder
	vectorStore *vector.SQLiteVectorStore
}

// New creates a memory Service.
func New(db *gorm.DB, embedder embedding.Embedder, vectorStore *vector.SQLiteVectorStore) *Service {
	return &Service{
		db:          db,
		embedder:    embedder,
		vectorStore: vectorStore,
	}
}

// EnsureDefaultBank guarantees at least one default memory bank exists.
func (s *Service) EnsureDefaultBank(ctx context.Context) (model.MemoryBank, error) {
	var first model.MemoryBank
	err := s.db.WithContext(ctx).Order("id asc").First(&first).Error
	if err == nil {
		return first, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.MemoryBank{}, err
	}
	def := model.MemoryBank{
		Name:        "default",
		Description: "Default workspace memory bank",
		Mission:     "Retain project context, decisions, and user preferences.",
	}
	if cErr := s.db.WithContext(ctx).Create(&def).Error; cErr != nil {
		return model.MemoryBank{}, cErr
	}
	return def, nil
}

// ListBanks returns all memory banks.
func (s *Service) ListBanks(ctx context.Context) ([]model.MemoryBank, error) {
	if _, err := s.EnsureDefaultBank(ctx); err != nil {
		return nil, err
	}
	var banks []model.MemoryBank
	if err := s.db.WithContext(ctx).Order("id asc").Find(&banks).Error; err != nil {
		return nil, err
	}
	return banks, nil
}

// CreateBank creates a new memory bank.
func (s *Service) CreateBank(ctx context.Context, req model.CreateBankRequest) (model.MemoryBank, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return model.MemoryBank{}, errors.New("bank name is required")
	}
	bank := model.MemoryBank{
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		Mission:     strings.TrimSpace(req.Mission),
	}
	if err := s.db.WithContext(ctx).Create(&bank).Error; err != nil {
		return model.MemoryBank{}, err
	}
	return bank, nil
}

// DeleteBank removes a bank and its associated memories, mental models, and directives.
func (s *Service) DeleteBank(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("bank_id = ?", id).Delete(&model.MemoryItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("bank_id = ?", id).Delete(&model.MemoryMentalModel{}).Error; err != nil {
			return err
		}
		if err := tx.Where("bank_id = ?", id).Delete(&model.MemoryDirective{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.MemoryBank{}, id).Error
	})
}

// ListMemories lists memories for a bank.
func (s *Service) ListMemories(ctx context.Context, bankID uint) ([]model.MemoryItem, error) {
	bid, err := s.resolveBankID(ctx, bankID)
	if err != nil {
		return nil, err
	}
	var items []model.MemoryItem
	if err := s.db.WithContext(ctx).Where("bank_id = ?", bid).Order("id desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// Retain stores a new memory in master.db and indexes its embedding in vector.db when available.
func (s *Service) Retain(ctx context.Context, req model.RetainMemoryRequest) (model.MemoryItem, error) {
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return model.MemoryItem{}, errors.New("memory content is required")
	}
	bid, err := s.resolveBankID(ctx, req.BankID)
	if err != nil {
		return model.MemoryItem{}, err
	}
	kind := normalizeMemoryKind(req.Kind)

	item := model.MemoryItem{
		BankID:  bid,
		Content: content,
		Kind:    kind,
		Tags:    strings.TrimSpace(req.Tags),
		Context: strings.TrimSpace(req.Context),
	}
	if err := s.db.WithContext(ctx).Create(&item).Error; err != nil {
		return model.MemoryItem{}, err
	}

	if s.embedder != nil && s.embedder.IsReady() && s.vectorStore != nil {
		if vec, eErr := s.embedder.EmbedSingle(ctx, content); eErr == nil && len(vec) == s.vectorStore.VectorDim() {
			sourceID := fmt.Sprintf("mem-%d", item.ID)
			if _, uErr := s.vectorStore.Upsert(ctx, vector.UpsertInput{
				Namespace:    "memories",
				SourceID:     sourceID,
				Content:      content,
				MetadataJSON: fmt.Sprintf(`{"bank_id":%d,"kind":%q,"tags":%q}`, bid, kind, item.Tags),
				Vector:       vec,
			}); uErr == nil {
				item.VectorSynced = true
				_ = s.db.WithContext(ctx).Model(&item).Update("vector_synced", true).Error
			}
		}
	}

	return item, nil
}

// Recall searches memories using vector similarity when ready, falling back to SQLite LIKE search.
func (s *Service) Recall(ctx context.Context, req model.RecallMemoryRequest) ([]model.MemoryItem, error) {
	query := strings.TrimSpace(req.Query)
	if query == "" {
		return s.ListMemories(ctx, req.BankID)
	}
	bid, err := s.resolveBankID(ctx, req.BankID)
	if err != nil {
		return nil, err
	}
	limit := req.Limit
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	if s.embedder != nil && s.embedder.IsReady() && s.vectorStore != nil {
		if vec, eErr := s.embedder.EmbedSingle(ctx, query); eErr == nil && len(vec) == s.vectorStore.VectorDim() {
			hits, sErr := s.vectorStore.Search(ctx, "memories", vec, limit)
			if sErr == nil && len(hits) > 0 {
				var ids []uint
				for _, h := range hits {
					if strings.HasPrefix(h.Document.SourceID, "mem-") {
						if parsed, pErr := strconv.ParseUint(strings.TrimPrefix(h.Document.SourceID, "mem-"), 10, 64); pErr == nil {
							ids = append(ids, uint(parsed))
						}
					}
				}
				if len(ids) > 0 {
					var matched []model.MemoryItem
					if qErr := s.db.WithContext(ctx).Where("bank_id = ? AND id IN ?", bid, ids).Find(&matched).Error; qErr == nil && len(matched) > 0 {
						return matched, nil
					}
				}
			}
		}
	}

	like := "%" + strings.ToLower(query) + "%"
	var rows []model.MemoryItem
	if err := s.db.WithContext(ctx).
		Where("bank_id = ? AND (LOWER(content) LIKE ? OR LOWER(tags) LIKE ? OR LOWER(context) LIKE ?)", bid, like, like, like).
		Order("id desc").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// DeleteMemory deletes a single memory item.
func (s *Service) DeleteMemory(ctx context.Context, id uint) error {
	if s.vectorStore != nil {
		_ = s.vectorStore.Delete(ctx, "memories", fmt.Sprintf("mem-%d", id))
	}
	return s.db.WithContext(ctx).Delete(&model.MemoryItem{}, id).Error
}

// ListMentalModels lists mental models in a bank.
func (s *Service) ListMentalModels(ctx context.Context, bankID uint) ([]model.MemoryMentalModel, error) {
	bid, err := s.resolveBankID(ctx, bankID)
	if err != nil {
		return nil, err
	}
	var models []model.MemoryMentalModel
	if err := s.db.WithContext(ctx).Where("bank_id = ?", bid).Order("id desc").Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// CreateMentalModel creates a mental model in a bank.
func (s *Service) CreateMentalModel(ctx context.Context, req model.CreateMentalModelRequest) (model.MemoryMentalModel, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return model.MemoryMentalModel{}, errors.New("mental model name is required")
	}
	bid, err := s.resolveBankID(ctx, req.BankID)
	if err != nil {
		return model.MemoryMentalModel{}, err
	}
	now := time.Now()
	mm := model.MemoryMentalModel{
		BankID:          bid,
		Name:            name,
		SourceQuery:     strings.TrimSpace(req.SourceQuery),
		Content:         strings.TrimSpace(req.Content),
		LastRefreshedAt: &now,
	}
	if err := s.db.WithContext(ctx).Create(&mm).Error; err != nil {
		return model.MemoryMentalModel{}, err
	}
	return mm, nil
}

// RefreshMentalModel synthesizes mental model content from matching memories in the bank.
func (s *Service) RefreshMentalModel(ctx context.Context, id uint) (model.MemoryMentalModel, error) {
	var mm model.MemoryMentalModel
	if err := s.db.WithContext(ctx).First(&mm, id).Error; err != nil {
		return model.MemoryMentalModel{}, err
	}
	recalled, err := s.Recall(ctx, model.RecallMemoryRequest{
		BankID: mm.BankID,
		Query:  mm.SourceQuery,
		Limit:  15,
	})
	if err != nil {
		return model.MemoryMentalModel{}, err
	}
	var lines []string
	for _, item := range recalled {
		lines = append(lines, fmt.Sprintf("- [%s] %s", item.Kind, item.Content))
	}
	if len(lines) > 0 {
		mm.Content = strings.Join(lines, "\n")
	}
	now := time.Now()
	mm.LastRefreshedAt = &now
	if err := s.db.WithContext(ctx).Save(&mm).Error; err != nil {
		return model.MemoryMentalModel{}, err
	}
	return mm, nil
}

// DeleteMentalModel deletes a mental model.
func (s *Service) DeleteMentalModel(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).Delete(&model.MemoryMentalModel{}, id).Error
}

// ListDirectives lists directives in a bank.
func (s *Service) ListDirectives(ctx context.Context, bankID uint) ([]model.MemoryDirective, error) {
	bid, err := s.resolveBankID(ctx, bankID)
	if err != nil {
		return nil, err
	}
	var directives []model.MemoryDirective
	if err := s.db.WithContext(ctx).Where("bank_id = ?", bid).Order("priority desc, id desc").Find(&directives).Error; err != nil {
		return nil, err
	}
	return directives, nil
}

// CreateDirective creates a directive in a bank.
func (s *Service) CreateDirective(ctx context.Context, req model.CreateDirectiveRequest) (model.MemoryDirective, error) {
	name := strings.TrimSpace(req.Name)
	content := strings.TrimSpace(req.Content)
	if name == "" || content == "" {
		return model.MemoryDirective{}, errors.New("directive name and content are required")
	}
	bid, err := s.resolveBankID(ctx, req.BankID)
	if err != nil {
		return model.MemoryDirective{}, err
	}
	d := model.MemoryDirective{
		BankID:   bid,
		Name:     name,
		Content:  content,
		Priority: req.Priority,
	}
	if err := s.db.WithContext(ctx).Create(&d).Error; err != nil {
		return model.MemoryDirective{}, err
	}
	return d, nil
}

// DeleteDirective deletes a directive.
func (s *Service) DeleteDirective(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).Delete(&model.MemoryDirective{}, id).Error
}

func (s *Service) resolveBankID(ctx context.Context, bankID uint) (uint, error) {
	if bankID > 0 {
		return bankID, nil
	}
	def, err := s.EnsureDefaultBank(ctx)
	if err != nil {
		return 0, err
	}
	return def.ID, nil
}

func normalizeMemoryKind(k string) string {
	switch strings.ToLower(strings.TrimSpace(k)) {
	case "experience", "opinion", "observation":
		return strings.ToLower(strings.TrimSpace(k))
	default:
		return "world"
	}
}
