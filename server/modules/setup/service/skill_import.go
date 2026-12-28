package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm/clause"

	"kancil/server/core/agent"
	"kancil/server/core/vector"
	"kancil/server/modules/setup/model"
)

const skillsVectorNamespace = "skills"

type rawUploadedFile struct {
	relPath string
	content []byte
}

type skillPackage struct {
	kind         string
	slug         string
	entryRelPath string
	entryContent string
	files        []rawUploadedFile
}

type organizedSkillMeta struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
}

// ImportFiles parses uploaded .zip/.md files, organizes skills with AI, saves them under
// ./storage/skills/<slug>/, records them in the skills table, and upserts them into vector.db.
func (s *Service) ImportFiles(ctx context.Context, files []*multipart.FileHeader) ([]model.ImportedItemDTO, error) {
	if len(files) == 0 {
		return nil, errors.New("no files uploaded")
	}

	rawFiles, err := collectUploadedFiles(files)
	if err != nil {
		return nil, err
	}
	packages := groupUploadedPackages(rawFiles)
	if len(packages) == 0 {
		return nil, errors.New("no valid skill, workflow, or rule markdown files found")
	}

	settingsMap, _ := s.settings.GetAll(ctx)
	langCode := strings.TrimSpace(settingsMap[settingDefaultLanguage])
	if langCode == "" {
		langCode = "en"
	}

	results := make([]model.ImportedItemDTO, 0, len(packages))
	for _, pkg := range packages {
		meta := s.organizePackageWithAI(ctx, pkg, langCode)
		storagePath, entryFile, saveErr := s.savePackageToStorage(pkg, meta)
		if saveErr != nil {
			return nil, fmt.Errorf("save %s to storage: %w", meta.Slug, saveErr)
		}

		dto := model.ImportedItemDTO{
			Kind:        pkg.kind,
			Slug:        meta.Slug,
			Name:        meta.Name,
			Description: meta.Description,
			Category:    meta.Category,
			Tags:        meta.Tags,
			Filename:    entryFile,
			StoragePath: storagePath,
			FileCount:   len(pkg.files),
			Content:     pkg.entryContent,
		}

		if pkg.kind == "skill" {
			vectorSynced := s.upsertSkillRecordAndVector(ctx, pkg, meta, storagePath, entryFile)
			dto.VectorSynced = vectorSynced
		}

		if custErr := s.upsertCustomizationRecord(ctx, dto); custErr != nil {
			return nil, fmt.Errorf("save customization %s: %w", meta.Slug, custErr)
		}

		results = append(results, dto)
	}

	return results, nil
}

// DeleteImportedItem removes an imported skill/workflow/rule from ./storage, SQLite, and vector.db.
func (s *Service) DeleteImportedItem(ctx context.Context, rawSlug string) error {
	slug := sanitizeSlug(rawSlug)
	if slug == "" {
		return errors.New("slug is required")
	}

	skillDir := filepath.Join(s.storageRoot(), "skills", slug)
	if err := os.RemoveAll(skillDir); err != nil {
		return fmt.Errorf("remove skill directory: %w", err)
	}
	for _, kindDir := range []string{"workflows", "rules"} {
		_ = os.Remove(filepath.Join(s.storageRoot(), kindDir, slug+".md"))
	}

	if err := s.db.WithContext(ctx).Where("slug = ?", slug).Delete(&model.Skill{}).Error; err != nil {
		return fmt.Errorf("delete skill record: %w", err)
	}
	_ = s.db.WithContext(ctx).
		Where("name = ? OR filename LIKE ?", slug, "%/"+slug+"/%").
		Delete(&model.AgentCustomization{}).Error

	if s.vectorStore != nil {
		_ = s.vectorStore.Delete(ctx, skillsVectorNamespace, "skill:"+slug)
	}
	return nil
}

func (s *Service) loadImportedItems(ctx context.Context) ([]model.ImportedItemDTO, error) {
	var skillRows []model.Skill
	if err := s.db.WithContext(ctx).Order("id asc").Find(&skillRows).Error; err != nil {
		return nil, err
	}

	var customRows []model.AgentCustomization
	if err := s.db.WithContext(ctx).Order("id asc").Find(&customRows).Error; err != nil {
		return nil, err
	}

	items := make([]model.ImportedItemDTO, 0, len(skillRows)+len(customRows))
	skillSlugs := make(map[string]struct{}, len(skillRows))

	for _, sk := range skillRows {
		skillSlugs[sk.Slug] = struct{}{}
		var tags []string
		if strings.TrimSpace(sk.Tags) != "" {
			for _, t := range strings.Split(sk.Tags, ",") {
				if trimmed := strings.TrimSpace(t); trimmed != "" {
					tags = append(tags, trimmed)
				}
			}
		}
		var content string
		if sk.EntryFile != "" {
			if raw, readErr := os.ReadFile(sk.EntryFile); readErr == nil {
				content = string(raw)
			}
		}
		items = append(items, model.ImportedItemDTO{
			Kind:         "skill",
			Slug:         sk.Slug,
			Name:         sk.Name,
			Description:  sk.Description,
			Category:     sk.Category,
			Tags:         tags,
			Filename:     sk.EntryFile,
			StoragePath:  sk.StoragePath,
			FileCount:    sk.FileCount,
			VectorSynced: sk.VectorSynced,
			Content:      content,
		})
	}

	for _, r := range customRows {
		if r.Kind == "skill" {
			slug := sanitizeSlug(r.Name)
			if _, exists := skillSlugs[slug]; exists {
				continue
			}
			if strings.Contains(filepath.ToSlash(r.Filename), "storage/skills/") {
				continue
			}
		}
		items = append(items, model.ImportedItemDTO{
			Kind:      r.Kind,
			Slug:      sanitizeSlug(r.Name),
			Name:      r.Name,
			Filename:  r.Filename,
			FileCount: 1,
			Content:   r.Content,
		})
	}

	return items, nil
}

func collectUploadedFiles(files []*multipart.FileHeader) ([]rawUploadedFile, error) {
	var out []rawUploadedFile
	for _, fh := range files {
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		f, err := fh.Open()
		if err != nil {
			return nil, fmt.Errorf("open uploaded file %s: %w", fh.Filename, err)
		}
		raw, readErr := io.ReadAll(io.LimitReader(f, maxImportFileBytes*10))
		_ = f.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read uploaded file %s: %w", fh.Filename, readErr)
		}

		switch ext {
		case ".md", ".markdown":
			out = append(out, rawUploadedFile{
				relPath: filepath.ToSlash(fh.Filename),
				content: raw,
			})
		case ".zip":
			zipFiles, zipErr := extractZipEntries(raw)
			if zipErr != nil {
				return nil, fmt.Errorf("parse zip %s: %w", fh.Filename, zipErr)
			}
			out = append(out, zipFiles...)
		default:
			return nil, fmt.Errorf("unsupported file type %s (allowed: .zip, .md)", fh.Filename)
		}
	}
	return out, nil
}

func extractZipEntries(raw []byte) ([]rawUploadedFile, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}

	out := make([]rawUploadedFile, 0, len(zr.File))
	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		clean := path.Clean(filepath.ToSlash(zf.Name))
		if clean == "." || strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
			continue
		}
		if strings.HasPrefix(clean, "__MACOSX/") || strings.HasPrefix(path.Base(clean), ".") {
			continue
		}
		rc, openErr := zf.Open()
		if openErr != nil {
			return nil, openErr
		}
		content, readErr := io.ReadAll(io.LimitReader(rc, maxImportFileBytes))
		_ = rc.Close()
		if readErr != nil {
			return nil, readErr
		}
		out = append(out, rawUploadedFile{
			relPath: clean,
			content: content,
		})
	}
	return out, nil
}

func groupUploadedPackages(rawFiles []rawUploadedFile) []skillPackage {
	// Identify all skill root directories that contain SKILL.md (case-insensitive).
	skillRoots := make(map[string]rawUploadedFile)
	for _, rf := range rawFiles {
		if strings.EqualFold(path.Base(rf.relPath), "SKILL.md") {
			dir := path.Dir(rf.relPath)
			skillRoots[dir] = rf
		}
	}

	assigned := make([]bool, len(rawFiles))
	var packages []skillPackage

	// Sort skill root directories deterministically (deepest or alphabetical).
	rootKeys := make([]string, 0, len(skillRoots))
	for k := range skillRoots {
		rootKeys = append(rootKeys, k)
	}
	sort.Strings(rootKeys)

	for _, rootDir := range rootKeys {
		entry := skillRoots[rootDir]
		slugSource := rootDir
		if slugSource == "." || slugSource == "" {
			slugSource = "custom-skill"
		} else {
			slugSource = path.Base(rootDir)
		}
		slug := sanitizeSlug(slugSource)
		if slug == "" {
			slug = "custom-skill"
		}

		var pkgFiles []rawUploadedFile
		prefix := ""
		if rootDir != "." {
			prefix = rootDir + "/"
		}
		for i, rf := range rawFiles {
			if assigned[i] {
				continue
			}
			if rootDir == "." || strings.HasPrefix(rf.relPath, prefix) {
				assigned[i] = true
				rel := rf.relPath
				if prefix != "" {
					rel = strings.TrimPrefix(rf.relPath, prefix)
				}
				pkgFiles = append(pkgFiles, rawUploadedFile{
					relPath: rel,
					content: rf.content,
				})
			}
		}

		entryRel := "SKILL.md"
		if prefix != "" {
			entryRel = strings.TrimPrefix(entry.relPath, prefix)
		}
		packages = append(packages, skillPackage{
			kind:         "skill",
			slug:         slug,
			entryRelPath: entryRel,
			entryContent: string(entry.content),
			files:        pkgFiles,
		})
	}

	// Remaining unassigned markdown files become standalone skill/workflow/rule packages.
	for i, rf := range rawFiles {
		if assigned[i] {
			continue
		}
		ext := strings.ToLower(path.Ext(rf.relPath))
		if ext != ".md" && ext != ".markdown" {
			continue
		}
		kind := detectKindFromPath(rf.relPath)
		base := strings.TrimSuffix(path.Base(rf.relPath), ext)
		slug := sanitizeSlug(base)
		if slug == "" {
			slug = "custom-" + kind
		}
		entryRel := path.Base(rf.relPath)
		if kind == "skill" {
			entryRel = "SKILL.md"
		}
		packages = append(packages, skillPackage{
			kind:         kind,
			slug:         slug,
			entryRelPath: entryRel,
			entryContent: string(rf.content),
			files: []rawUploadedFile{{
				relPath: entryRel,
				content: rf.content,
			}},
		})
	}

	return packages
}

func detectKindFromPath(pathStr string) string {
	lower := strings.ToLower(filepath.ToSlash(pathStr))
	switch {
	case strings.Contains(lower, "workflow"):
		return "workflow"
	case strings.Contains(lower, "rule"):
		return "rule"
	default:
		return "skill"
	}
}

func (s *Service) organizePackageWithAI(ctx context.Context, pkg skillPackage, langCode string) organizedSkillMeta {
	fallback := extractFrontmatterAndSummary(pkg)

	var provider model.AIProvider
	if err := s.db.WithContext(ctx).Where("is_active = ?", true).Order("id desc").First(&provider).Error; err != nil {
		return fallback
	}
	if strings.TrimSpace(provider.ModelName) == "" {
		return fallback
	}
	if strings.TrimSpace(provider.APIKey) == "" && strings.ToLower(strings.TrimSpace(provider.ProviderType)) != "openai_compatible" {
		return fallback
	}

	llmCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	llm, err := agent.NewLLM(llmCtx, agent.ProviderConfig{
		ProviderType: provider.ProviderType,
		APIKey:       provider.APIKey,
		BaseURL:      provider.BaseURL,
		ModelName:    provider.ModelName,
	})
	if err != nil {
		return fallback
	}

	fileList := make([]string, 0, len(pkg.files))
	for i, f := range pkg.files {
		if i >= 15 {
			fileList = append(fileList, fmt.Sprintf("... (+%d more files)", len(pkg.files)-15))
			break
		}
		fileList = append(fileList, f.relPath)
	}

	excerpt := pkg.entryContent
	if len(excerpt) > 2200 {
		excerpt = excerpt[:2200]
	}

	langName := resolveSummaryLanguageName(langCode)
	prompt := fmt.Sprintf(
		"Analyze this uploaded agent %s package and return ONLY valid JSON with no markdown fences:\n"+
			`{"slug":"kebab-case-id","name":"Human Readable Title","description":"Concise 1-2 sentence description in %s of what it does and when an agent should use it","category":"planning|agents|security|research|coding|general","tags":["tag1","tag2","tag3"]}`+"\n\n"+
			"Suggested slug: %s\n"+
			"Bundled files: %s\n\n"+
			"Entry markdown:\n%s",
		pkg.kind, langName, pkg.slug, strings.Join(fileList, ", "), excerpt,
	)

	reply, err := generatePromptWithRetry(
		llmCtx,
		llm,
		prompt,
		fastCallOptions(512, llms.WithTemperature(0.2)),
		[]llms.CallOption{llms.WithMaxTokens(1024), llms.WithTemperature(0.2)},
	)
	if err != nil {
		return fallback
	}

	cleaned := stripJSONFences(reply)
	var parsed organizedSkillMeta
	if jsonErr := json.Unmarshal([]byte(cleaned), &parsed); jsonErr != nil {
		return fallback
	}

	if slug := sanitizeSlug(parsed.Slug); slug != "" {
		fallback.Slug = slug
	}
	if name := strings.TrimSpace(parsed.Name); name != "" {
		fallback.Name = name
	}
	if desc := strings.TrimSpace(parsed.Description); desc != "" {
		fallback.Description = desc
	}
	if cat := sanitizeSlug(parsed.Category); cat != "" {
		fallback.Category = cat
	}
	if len(parsed.Tags) > 0 {
		fallback.Tags = parsed.Tags
	}
	return fallback
}

func extractFrontmatterAndSummary(pkg skillPackage) organizedSkillMeta {
	meta := organizedSkillMeta{
		Slug:     pkg.slug,
		Name:     pkg.slug,
		Category: "general",
	}

	lines := strings.Split(strings.ReplaceAll(pkg.entryContent, "\r\n", "\n"), "\n")
	inFrontmatter := false
	bodyStart := 0
	for i, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if i == 0 && line == "---" {
			inFrontmatter = true
			continue
		}
		if inFrontmatter {
			if line == "---" {
				bodyStart = i + 1
				break
			}
			if idx := strings.Index(line, ":"); idx > 0 {
				k := strings.ToLower(strings.TrimSpace(line[:idx]))
				v := strings.Trim(strings.TrimSpace(line[idx+1:]), `"'`)
				switch k {
				case "name":
					if v != "" {
						meta.Name = v
						if s := sanitizeSlug(v); s != "" {
							meta.Slug = s
						}
					}
				case "description":
					if v != "" {
						meta.Description = v
					}
				}
			}
		} else {
			bodyStart = i
			break
		}
	}

	if meta.Description == "" {
		for _, rawLine := range lines[bodyStart:] {
			line := strings.TrimSpace(rawLine)
			if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "```") {
				continue
			}
			meta.Description = line
			break
		}
	}
	if len(meta.Description) > 280 {
		meta.Description = meta.Description[:277] + "..."
	}
	return meta
}

func (s *Service) savePackageToStorage(pkg skillPackage, meta organizedSkillMeta) (storagePath, entryFile string, err error) {
	if pkg.kind == "skill" {
		targetDir := filepath.Join(s.storageRoot(), "skills", meta.Slug)
		if mkErr := os.MkdirAll(targetDir, 0o750); mkErr != nil {
			return "", "", mkErr
		}
		for _, f := range pkg.files {
			cleanRel := filepath.Clean(filepath.FromSlash(f.relPath))
			if cleanRel == "." || strings.HasPrefix(cleanRel, "..") || filepath.IsAbs(cleanRel) {
				continue
			}
			dest := filepath.Join(targetDir, cleanRel)
			if parentErr := os.MkdirAll(filepath.Dir(dest), 0o750); parentErr != nil {
				return "", "", parentErr
			}
			if writeErr := os.WriteFile(dest, f.content, 0o640); writeErr != nil {
				return "", "", writeErr
			}
		}
		return filepath.ToSlash(targetDir), filepath.ToSlash(filepath.Join(targetDir, filepath.FromSlash(pkg.entryRelPath))), nil
	}

	subDir := pkg.kind + "s"
	targetDir := filepath.Join(s.storageRoot(), subDir)
	if mkErr := os.MkdirAll(targetDir, 0o750); mkErr != nil {
		return "", "", mkErr
	}
	dest := filepath.Join(targetDir, meta.Slug+".md")
	if writeErr := os.WriteFile(dest, []byte(pkg.entryContent), 0o640); writeErr != nil {
		return "", "", writeErr
	}
	return filepath.ToSlash(targetDir), filepath.ToSlash(dest), nil
}

func (s *Service) upsertSkillRecordAndVector(
	ctx context.Context,
	pkg skillPackage,
	meta organizedSkillMeta,
	storagePath string,
	entryFile string,
) bool {
	tagsStr := strings.Join(meta.Tags, ", ")
	sourceID := "skill:" + meta.Slug

	vectorSynced := false
	vectorDim := 0
	vectorModelID := ""

	if s.embedder != nil && s.embedder.IsReady() && s.vectorStore != nil {
		excerpt := pkg.entryContent
		if len(excerpt) > 2500 {
			excerpt = excerpt[:2500]
		}
		docText := fmt.Sprintf(
			"Skill: %s\nSlug: %s\nCategory: %s\nTags: %s\nDescription: %s\n\n%s",
			meta.Name, meta.Slug, meta.Category, tagsStr, meta.Description, excerpt,
		)
		if vec, err := s.embedder.EmbedSingle(ctx, docText); err == nil && len(vec) > 0 {
			s.vectorStore.SetVectorConfig(len(vec), s.embedder.ModelID())
			metaBytes, _ := json.Marshal(map[string]any{
				"slug":         meta.Slug,
				"name":         meta.Name,
				"description":  meta.Description,
				"category":     meta.Category,
				"tags":         meta.Tags,
				"storage_path": storagePath,
				"entry_file":   entryFile,
				"file_count":   len(pkg.files),
			})
			if _, upErr := s.vectorStore.Upsert(ctx, vector.UpsertInput{
				Namespace:    skillsVectorNamespace,
				SourceID:     sourceID,
				Content:      docText,
				MetadataJSON: string(metaBytes),
				Vector:       vec,
			}); upErr == nil {
				vectorSynced = true
				vectorDim = len(vec)
				vectorModelID = s.embedder.ModelID()
			}
		}
	}

	rec := model.Skill{
		Slug:            meta.Slug,
		Name:            meta.Name,
		Description:     meta.Description,
		Category:        meta.Category,
		Tags:            tagsStr,
		StoragePath:     storagePath,
		EntryFile:       entryFile,
		FileCount:       len(pkg.files),
		VectorNamespace: skillsVectorNamespace,
		VectorSourceID:  sourceID,
		VectorDim:       vectorDim,
		VectorModelID:   vectorModelID,
		VectorSynced:    vectorSynced,
	}

	_ = s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "slug"}},
		UpdateAll: true,
	}).Create(&rec).Error

	return vectorSynced
}

func (s *Service) upsertCustomizationRecord(ctx context.Context, dto model.ImportedItemDTO) error {
	_ = s.db.WithContext(ctx).
		Where("kind = ? AND (name = ? OR filename = ?)", dto.Kind, dto.Name, dto.Filename).
		Delete(&model.AgentCustomization{}).Error

	return s.db.WithContext(ctx).Create(&model.AgentCustomization{
		Kind:     normalizeKind(dto.Kind),
		Name:     dto.Name,
		Filename: dto.Filename,
		Content:  dto.Content,
	}).Error
}

func sanitizeSlug(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	prevDash := false
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && (r == '-' || r == '_' || r == ' ' || unicode.IsPunct(r)) {
			if b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func stripJSONFences(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx != -1 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end != -1 {
			s = s[:end]
		}
	}
	return strings.TrimSpace(s)
}
