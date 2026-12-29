package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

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
	now := time.Now()
	mentionedAt := now
	if req.MentionedAt != nil && !req.MentionedAt.IsZero() {
		mentionedAt = *req.MentionedAt
	}
	occurredAt := mentionedAt
	if req.OccurredAt != nil && !req.OccurredAt.IsZero() {
		occurredAt = *req.OccurredAt
	}
	entities := strings.TrimSpace(req.Entities)
	if entities == "" {
		entities = strings.Join(extractEntitiesFromText(content, req.Tags), ",")
	}

	item := model.MemoryItem{
		BankID:        bid,
		Content:       content,
		Kind:          kind,
		Tags:          strings.TrimSpace(req.Tags),
		Context:       strings.TrimSpace(req.Context),
		Scope:         strings.TrimSpace(req.Scope),
		Entities:      entities,
		SourceFactIDs: strings.TrimSpace(req.SourceFactIDs),
		MentionedAt:   &mentionedAt,
		OccurredAt:    &occurredAt,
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

// GetMemoryGraph computes Hindsight-style nodes, typed edges (semantic/temporal/entity/causal),
// distinct scopes, date range, and bank section counts.
func (s *Service) GetMemoryGraph(ctx context.Context, q model.MemoryGraphQuery) (model.MemoryGraphResponse, error) {
	bid, err := s.resolveBankID(ctx, q.BankID)
	if err != nil {
		return model.MemoryGraphResponse{}, err
	}

	kindFilter := strings.ToLower(strings.TrimSpace(q.Kind))
	if kindFilter != "" {
		kindFilter = normalizeMemoryKind(kindFilter)
	}
	limit := q.Limit
	if limit <= 0 || limit > 1000 {
		limit = 1000
	}

	counts, err := s.countBankSections(ctx, bid)
	if err != nil {
		return model.MemoryGraphResponse{}, err
	}

	// Collect distinct scopes within this bank/kind view
	scopes := s.collectScopes(ctx, bid, kindFilter)

	query := s.db.WithContext(ctx).Where("bank_id = ?", bid)
	if kindFilter != "" {
		query = query.Where("kind = ?", kindFilter)
	}
	if scope := strings.TrimSpace(q.Scope); scope != "" {
		query = query.Where("scope = ?", scope)
	}
	if tag := strings.TrimSpace(q.Tag); tag != "" {
		likeTag := "%" + strings.ToLower(tag) + "%"
		query = query.Where("(LOWER(tags) LIKE ? OR LOWER(entities) LIKE ?)", likeTag, likeTag)
	}
	if textQuery := strings.TrimSpace(q.Query); textQuery != "" {
		if matchedIDs := s.vectorRecallIDs(ctx, textQuery, limit); len(matchedIDs) > 0 {
			likeText := "%" + strings.ToLower(textQuery) + "%"
			query = query.Where("(id IN ? OR LOWER(content) LIKE ? OR LOWER(context) LIKE ?)", matchedIDs, likeText, likeText)
		} else {
			likeText := "%" + strings.ToLower(textQuery) + "%"
			query = query.Where("(LOWER(content) LIKE ? OR LOWER(context) LIKE ? OR LOWER(tags) LIKE ? OR LOWER(entities) LIKE ?)", likeText, likeText, likeText, likeText)
		}
	}

	var totalFiltered int64
	_ = query.Model(&model.MemoryItem{}).Count(&totalFiltered).Error

	var rows []model.MemoryItem
	if err := query.Order("id desc").Limit(limit).Find(&rows).Error; err != nil {
		return model.MemoryGraphResponse{}, err
	}

	nodes := make([]model.MemoryGraphNode, 0, len(rows))
	var minTime, maxTime time.Time
	for _, r := range rows {
		node := toMemoryGraphNode(r)
		nodes = append(nodes, node)
		if minTime.IsZero() || node.MentionedAt.Before(minTime) {
			minTime = node.MentionedAt
		}
		if maxTime.IsZero() || node.MentionedAt.After(maxTime) {
			maxTime = node.MentionedAt
		}
	}

	links := buildMemoryGraphLinks(nodes)
	dateRange := model.MemoryDateRange{}
	if !minTime.IsZero() {
		dateRange.Min = minTime.Format("2006-01-02")
		dateRange.Max = maxTime.Format("2006-01-02")
	}

	return model.MemoryGraphResponse{
		BankID:     bid,
		Kind:       kindFilter,
		TotalCount: totalFiltered,
		Counts:     counts,
		Scopes:     scopes,
		DateRange:  dateRange,
		Nodes:      nodes,
		Links:      links,
	}, nil
}

func (s *Service) countBankSections(ctx context.Context, bankID uint) (model.MemoryKindCounts, error) {
	var counts model.MemoryKindCounts
	type kindRow struct {
		Kind  string
		Total int64
	}
	var grouped []kindRow
	if err := s.db.WithContext(ctx).
		Model(&model.MemoryItem{}).
		Select("kind, COUNT(*) as total").
		Where("bank_id = ?", bankID).
		Group("kind").
		Find(&grouped).Error; err != nil {
		return counts, err
	}
	for _, g := range grouped {
		switch g.Kind {
		case "world":
			counts.World = g.Total
		case "experience":
			counts.Experience = g.Total
		case "observation":
			counts.Observation = g.Total
		}
	}
	_ = s.db.WithContext(ctx).Model(&model.MemoryMentalModel{}).Where("bank_id = ?", bankID).Count(&counts.MentalModels).Error
	return counts, nil
}

func (s *Service) collectScopes(ctx context.Context, bankID uint, kind string) []string {
	q := s.db.WithContext(ctx).Model(&model.MemoryItem{}).
		Distinct("scope").
		Where("bank_id = ? AND scope <> ''", bankID)
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	var scopes []string
	_ = q.Order("scope asc").Pluck("scope", &scopes).Error
	if scopes == nil {
		return []string{}
	}
	return scopes
}

func (s *Service) vectorRecallIDs(ctx context.Context, query string, limit int) []uint {
	if s.embedder == nil || !s.embedder.IsReady() || s.vectorStore == nil {
		return nil
	}
	vec, err := s.embedder.EmbedSingle(ctx, query)
	if err != nil || len(vec) != s.vectorStore.VectorDim() {
		return nil
	}
	hits, err := s.vectorStore.Search(ctx, "memories", vec, limit)
	if err != nil || len(hits) == 0 {
		return nil
	}
	var ids []uint
	for _, h := range hits {
		if strings.HasPrefix(h.Document.SourceID, "mem-") {
			if parsed, pErr := strconv.ParseUint(strings.TrimPrefix(h.Document.SourceID, "mem-"), 10, 64); pErr == nil {
				ids = append(ids, uint(parsed))
			}
		}
	}
	return ids
}

func toMemoryGraphNode(r model.MemoryItem) model.MemoryGraphNode {
	mentioned := r.CreatedAt
	if r.MentionedAt != nil && !r.MentionedAt.IsZero() {
		mentioned = *r.MentionedAt
	}
	occurred := mentioned
	if r.OccurredAt != nil && !r.OccurredAt.IsZero() {
		occurred = *r.OccurredAt
	}
	tags := splitCSV(r.Tags)
	entities := splitCSV(r.Entities)
	if len(entities) == 0 {
		entities = extractEntitiesFromText(r.Content, r.Tags)
	}
	srcIDs := parseUintCSV(r.SourceFactIDs)
	return model.MemoryGraphNode{
		ID:              r.ID,
		BankID:          r.BankID,
		Content:         r.Content,
		Kind:            r.Kind,
		Tags:            tags,
		Context:         r.Context,
		Scope:           r.Scope,
		Entities:        entities,
		SourceFactIDs:   srcIDs,
		SourceFactCount: len(srcIDs),
		VectorSynced:    r.VectorSynced,
		MentionedAt:     mentioned,
		OccurredAt:      occurred,
		CreatedAt:       r.CreatedAt,
	}
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	seen := make(map[string]struct{})
	out := []string{}
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		key := strings.ToLower(p)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, p)
	}
	return out
}

func parseUintCSV(raw string) []uint {
	if strings.TrimSpace(raw) == "" {
		return []uint{}
	}
	seen := make(map[uint]struct{})
	out := []uint{}
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if id, err := strconv.ParseUint(p, 10, 64); err == nil && id > 0 {
			u := uint(id)
			if _, ok := seen[u]; !ok {
				seen[u] = struct{}{}
				out = append(out, u)
			}
		}
	}
	return out
}

func extractEntitiesFromText(content, tags string) []string {
	seen := make(map[string]struct{})
	out := []string{}
	add := func(tok string) {
		tok = strings.TrimSpace(tok)
		if len(tok) < 2 {
			return
		}
		key := strings.ToLower(tok)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, tok)
	}
	for _, t := range splitCSV(tags) {
		add(t)
	}
	words := strings.Fields(content)
	for i, raw := range words {
		clean := strings.Trim(raw, ".,!?;:\"'()[]{}<>`")
		if len(clean) < 2 || len(clean) > 40 {
			continue
		}
		runes := []rune(clean)
		// Capitalized terms after sentence start or CamelCase/snake/path tokens act as entity hints
		hasUpper := unicode.IsUpper(runes[0]) && (i > 0 || unicode.IsUpper(runes[len(runes)-1]) || strings.ContainsAny(clean[1:], "ABCDEFGHIJKLMNOPQRSTUVWXYZ_-/."))
		hasCodeToken := strings.ContainsAny(clean, "_/.:")
		if hasUpper || hasCodeToken {
			add(clean)
			if len(out) >= 8 {
				break
			}
		}
	}
	return out
}

func tokenizeContent(s string) map[string]struct{} {
	stop := map[string]struct{}{
		"the": {}, "and": {}, "for": {}, "with": {}, "that": {}, "this": {}, "from": {}, "into": {},
		"are": {}, "was": {}, "were": {}, "have": {}, "has": {}, "had": {}, "not": {}, "but": {},
		"dan": {}, "yang": {}, "untuk": {}, "dari": {}, "dengan": {}, "atau": {}, "pada": {}, "ini": {}, "itu": {},
	}
	tokens := make(map[string]struct{})
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, s)
	for _, w := range strings.Fields(cleaned) {
		if len(w) < 3 {
			continue
		}
		if _, isStop := stop[w]; isStop {
			continue
		}
		tokens[w] = struct{}{}
	}
	return tokens
}

func buildMemoryGraphLinks(nodes []model.MemoryGraphNode) []model.MemoryGraphLink {
	links := []model.MemoryGraphLink{}
	if len(nodes) < 2 {
		return links
	}

	const maxLinks = 2500
	added := make(map[string]struct{})
	addLink := func(a, b uint, kind string, weight float64, label string) {
		if len(links) >= maxLinks || a == b {
			return
		}
		lo, hi := a, b
		if lo > hi {
			lo, hi = hi, lo
		}
		k := fmt.Sprintf("%d:%d:%s", lo, hi, kind)
		if _, ok := added[k]; ok {
			return
		}
		added[k] = struct{}{}
		links = append(links, model.MemoryGraphLink{
			Source: a,
			Target: b,
			Type:   kind,
			Weight: weight,
			Label:  label,
		})
	}

	// Precompute normalized sets
	entitySets := make([]map[string]struct{}, len(nodes))
	srcSets := make([]map[uint]struct{}, len(nodes))
	wordSets := make([]map[string]struct{}, len(nodes))
	for i, n := range nodes {
		es := make(map[string]struct{})
		for _, e := range n.Entities {
			es[strings.ToLower(e)] = struct{}{}
		}
		for _, t := range n.Tags {
			es[strings.ToLower(t)] = struct{}{}
		}
		entitySets[i] = es

		ss := make(map[uint]struct{})
		for _, sid := range n.SourceFactIDs {
			ss[sid] = struct{}{}
		}
		srcSets[i] = ss
		wordSets[i] = tokenizeContent(n.Content + " " + n.Context)
	}

	// 1. Temporal links between chronologically adjacent nodes within 48 hours
	order := make([]int, len(nodes))
	for i := range nodes {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool {
		return nodes[order[a]].OccurredAt.Before(nodes[order[b]].OccurredAt)
	})
	for k := 0; k < len(order)-1; k++ {
		i, j := order[k], order[k+1]
		diff := nodes[j].OccurredAt.Sub(nodes[i].OccurredAt)
		if diff <= 48*time.Hour {
			weight := 1.0 - (diff.Hours() / 72.0)
			if weight < 0.25 {
				weight = 0.25
			}
			addLink(nodes[i].ID, nodes[j].ID, "temporal", weight, "")
		}
	}

	// 2. Semantic, Entity, and Causal links
	for i := 0; i < len(nodes); i++ {
		for j := i + 1; j < len(nodes); j++ {
			// Causal: shared source fact IDs or matching non-empty context in consecutive sequence
			sharedSrc := 0
			for sid := range srcSets[i] {
				if _, ok := srcSets[j][sid]; ok {
					sharedSrc++
				}
			}
			if sharedSrc > 0 {
				addLink(nodes[i].ID, nodes[j].ID, "causal", 0.85, "shared-evidence")
			} else if nodes[i].Context != "" && strings.EqualFold(nodes[i].Context, nodes[j].Context) {
				addLink(nodes[i].ID, nodes[j].ID, "causal", 0.65, nodes[i].Context)
			}

			// Entity: shared entity or tag
			sharedEntity := ""
			entityCount := 0
			for e := range entitySets[i] {
				if _, ok := entitySets[j][e]; ok {
					entityCount++
					if sharedEntity == "" {
						sharedEntity = e
					}
				}
			}
			if entityCount > 0 {
				weight := 0.4 + 0.15*float64(entityCount)
				if weight > 1.0 {
					weight = 1.0
				}
				addLink(nodes[i].ID, nodes[j].ID, "entity", weight, sharedEntity)
			}

			// Semantic: lexical Jaccard similarity >= 0.16
			inter := 0
			for w := range wordSets[i] {
				if _, ok := wordSets[j][w]; ok {
					inter++
				}
			}
			if inter > 0 {
				union := len(wordSets[i]) + len(wordSets[j]) - inter
				if union > 0 {
					sim := float64(inter) / float64(union)
					if sim >= 0.16 {
						addLink(nodes[i].ID, nodes[j].ID, "semantic", sim, "")
					}
				}
			}
		}
	}

	return links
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
