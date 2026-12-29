package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"kancil/server/modules/setup/model"
)

type skillsShSearchResp struct {
	Skills []struct {
		ID       string `json:"id"`
		Source   string `json:"source"`
		SkillID  string `json:"skillId"`
		Name     string `json:"name"`
		Installs int    `json:"installs"`
	} `json:"skills"`
}

// ExploreSkills searches skills.sh and marks which skills are already installed locally.
func (s *Service) ExploreSkills(ctx context.Context, query string) ([]model.ExploreSkillDTO, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		q = "agent"
	}

	endpoint := fmt.Sprintf("https://skills.sh/api/search?q=%s&limit=30", url.QueryEscape(q))
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("skills.sh search failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("skills.sh returned HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, err
	}

	var parsed skillsShSearchResp
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}

	var installedRows []model.Skill
	_ = s.db.WithContext(ctx).Select("slug").Find(&installedRows).Error
	installedSet := make(map[string]struct{}, len(installedRows))
	for _, r := range installedRows {
		installedSet[r.Slug] = struct{}{}
	}

	out := make([]model.ExploreSkillDTO, 0, len(parsed.Skills))
	for _, item := range parsed.Skills {
		slug := sanitizeSlug(item.SkillID)
		if slug == "" {
			slug = sanitizeSlug(item.Name)
		}
		_, isInstalled := installedSet[slug]
		out = append(out, model.ExploreSkillDTO{
			ID:        item.ID,
			Source:    item.Source,
			SkillID:   item.SkillID,
			Name:      item.Name,
			Installs:  item.Installs,
			Slug:      slug,
			Installed: isInstalled,
		})
	}
	return out, nil
}

// InstallRemoteSkill downloads SKILL.md from a skills.sh GitHub source, saves it to ./storage/skills, and indexes it.
func (s *Service) InstallRemoteSkill(ctx context.Context, req model.InstallRemoteSkillRequest) (model.ImportedItemDTO, error) {
	source := strings.Trim(strings.TrimSpace(req.Source), "/")
	skillID := strings.Trim(strings.TrimSpace(req.SkillID), "/")
	if source == "" || skillID == "" {
		return model.ImportedItemDTO{}, errors.New("source and skill_id are required")
	}

	content, err := fetchSkillMarkdownFromGitHub(ctx, source, skillID)
	if err != nil {
		return model.ImportedItemDTO{}, err
	}

	slug := sanitizeSlug(skillID)
	if slug == "" {
		slug = sanitizeSlug(req.Name)
	}
	pkg := skillPackage{
		kind:         "skill",
		slug:         slug,
		entryRelPath: "SKILL.md",
		entryContent: content,
		files: []rawUploadedFile{
			{
				relPath: "SKILL.md",
				content: []byte(content),
			},
		},
	}

	meta := extractPackageMetadata(pkg)
	if meta.Slug == "" {
		meta.Slug = slug
	}
	if meta.Name == "" {
		if strings.TrimSpace(req.Name) != "" {
			meta.Name = strings.TrimSpace(req.Name)
		} else {
			meta.Name = skillID
		}
	}

	storagePath, entryFile, err := s.savePackageToStorage(pkg, meta)
	if err != nil {
		return model.ImportedItemDTO{}, err
	}

	vectorSynced := s.upsertSkillRecordAndVector(ctx, pkg, meta, storagePath, entryFile)
	return model.ImportedItemDTO{
		Kind:         "skill",
		Slug:         meta.Slug,
		Name:         meta.Name,
		Description:  meta.Description,
		Category:     meta.Category,
		Tags:         meta.Tags,
		Filename:     entryFile,
		StoragePath:  storagePath,
		FileCount:    1,
		VectorSynced: vectorSynced,
		Enabled:      true,
		Content:      content,
	}, nil
}

// ToggleSkill enables or disables an installed skill by slug.
func (s *Service) ToggleSkill(ctx context.Context, slug string, enabled bool) error {
	cleanSlug := sanitizeSlug(slug)
	if cleanSlug == "" {
		return errors.New("slug is required")
	}
	res := s.db.WithContext(ctx).
		Model(&model.Skill{}).
		Where("slug = ?", cleanSlug).
		Update("enabled", enabled)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("skill not found")
	}
	return nil
}

func fetchSkillMarkdownFromGitHub(ctx context.Context, source, skillID string) (string, error) {
	candidates := []string{
		fmt.Sprintf("https://raw.githubusercontent.com/%s/main/skills/%s/SKILL.md", source, skillID),
		fmt.Sprintf("https://raw.githubusercontent.com/%s/main/.agents/skills/%s/SKILL.md", source, skillID),
		fmt.Sprintf("https://raw.githubusercontent.com/%s/main/%s/SKILL.md", source, skillID),
		fmt.Sprintf("https://raw.githubusercontent.com/%s/main/SKILL.md", source),
		fmt.Sprintf("https://raw.githubusercontent.com/%s/master/skills/%s/SKILL.md", source, skillID),
		fmt.Sprintf("https://raw.githubusercontent.com/%s/master/%s/SKILL.md", source, skillID),
	}

	client := &http.Client{Timeout: 8 * time.Second}
	for _, rawURL := range candidates {
		reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
		if err != nil {
			cancel()
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			cancel()
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
		_ = resp.Body.Close()
		cancel()
		if resp.StatusCode == http.StatusOK && readErr == nil && len(strings.TrimSpace(string(body))) > 0 {
			return string(body), nil
		}
	}
	return "", fmt.Errorf("could not fetch SKILL.md for %s/%s from GitHub", source, skillID)
}
