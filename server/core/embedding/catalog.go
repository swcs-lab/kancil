package embedding

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"

	"kancil/server/core/agent"
	"kancil/server/core/sysinfo"
)

// CatalogModel represents a curated local embedding model entry from web/public/embedding-models.json.
type CatalogModel struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Params        string   `json:"params"`
	Size          string   `json:"size"`
	SizeMBMin     uint64   `json:"size_mb_min"`
	SizeMBMax     uint64   `json:"size_mb_max"`
	MinCPUCores   int      `json:"min_cpu_cores"`
	MinRAMMB      uint64   `json:"min_ram_mb"`
	RecCPUCores   int      `json:"rec_cpu_cores"`
	RecRAMMB      uint64   `json:"rec_ram_mb"`
	MinSpec       string   `json:"min_spec"`
	RecSpec       string   `json:"rec_spec"`
	VectorDim     int      `json:"vector_dim"`
	IsMultivector bool     `json:"is_multivector"`
	Languages     []string `json:"languages"`
	Pros          string            `json:"pros"`
	Cons          string            `json:"cons"`
	Notes         string            `json:"notes"`
	NotesI18n     map[string]string `json:"notes_i18n,omitempty"`
}

// ResolveNotes returns the localized model notes for langCode, falling back to English Notes.
func (m CatalogModel) ResolveNotes(langCode string) string {
	code := strings.ToLower(strings.TrimSpace(langCode))
	if code != "" && m.NotesI18n != nil {
		if localized, ok := m.NotesI18n[code]; ok && strings.TrimSpace(localized) != "" {
			return localized
		}
	}
	return m.Notes
}

// AIRecommendation holds the LLM-selected (or rule-based fallback) model recommendation.
type AIRecommendation struct {
	RecommendedModelID string `json:"recommended_model_id"`
	AlternativeModelID string `json:"alternative_model_id"`
	Reason             string `json:"reason"`
	GeneratedBy        string `json:"generated_by"` // "ai" | "fallback"
}

// EnrichedModel pairs a catalog model with hardware compatibility and download state for the UI dropdown.
type EnrichedModel struct {
	ID            string       `json:"id"`
	Label         string       `json:"label"`
	Tooltip       string       `json:"tooltip"`
	Status        string       `json:"status"` // recommended | compatible | tight | insufficient
	IsRecommended bool         `json:"is_recommended"`
	IsDownloaded  bool         `json:"is_downloaded"`
	Metadata      CatalogModel `json:"metadata"`
}

// LoadCatalog reads embedding-models.json directly from the embedded webFS (falling back to web/public/ in tests).
func LoadCatalog(webFS fs.FS) ([]CatalogModel, error) {
	var raw []byte
	var err error
	if webFS != nil {
		raw, err = fs.ReadFile(webFS, "embedding-models.json")
	}
	if len(raw) == 0 || err != nil {
		candidates := []string{
			filepath.Join("web", "public", "embedding-models.json"),
			filepath.Join("..", "..", "..", "web", "public", "embedding-models.json"),
		}
		for _, p := range candidates {
			if b, readErr := os.ReadFile(p); readErr == nil {
				raw = b
				err = nil
				break
			}
		}
	}
	if err != nil || len(raw) == 0 {
		return nil, fmt.Errorf("read embedding-models.json: %w", err)
	}

	var catalog []CatalogModel
	if err := json.Unmarshal(raw, &catalog); err != nil {
		return nil, fmt.Errorf("parse embedding-models.json: %w", err)
	}
	return catalog, nil
}

// EvaluateCompatibility computes deterministic hardware compatibility for a model.
func EvaluateCompatibility(m CatalogModel, specs sysinfo.DeviceSpecs) string {
	ramPool := specs.AvailableRAMMB
	if ramPool == 0 {
		ramPool = specs.TotalRAMMB
	}
	// If free disk is known and smaller than max model size, mark insufficient
	if specs.AvailableDiskMB > 0 && specs.AvailableDiskMB < m.SizeMBMax {
		return "insufficient"
	}
	if specs.TotalRAMMB > 0 && specs.TotalRAMMB < m.MinRAMMB {
		return "insufficient"
	}
	if specs.CPUCores < m.MinCPUCores {
		return "tight"
	}
	if specs.CPUCores >= m.RecCPUCores && specs.TotalRAMMB >= m.RecRAMMB && ramPool >= m.MinRAMMB {
		return "recommended"
	}
	if ramPool >= m.MinRAMMB {
		return "compatible"
	}
	return "tight"
}

// RecommendModel asks the configured LLM to recommend the best embedding model for the host specs,
// falling back deterministically if no provider is configured or the LLM call fails.
func RecommendModel(
	ctx context.Context,
	specs sysinfo.DeviceSpecs,
	catalog []CatalogModel,
	providerCfg agent.ProviderConfig,
	useCase string,
	language string,
) AIRecommendation {
	fallback := buildRuleBasedRecommendation(specs, catalog, useCase, language)
	if len(catalog) == 0 {
		return fallback
	}
	if strings.TrimSpace(providerCfg.ProviderType) == "" ||
		(strings.TrimSpace(providerCfg.APIKey) == "" && !strings.EqualFold(providerCfg.ProviderType, string(agent.ProviderOpenAICompatible))) {
		return fallback
	}

	llmCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	llm, err := agent.NewLLM(llmCtx, providerCfg)
	if err != nil {
		return fallback
	}

	prompt := buildRecommendationPrompt(specs, catalog, useCase, language)
	reply, err := llms.GenerateFromSinglePrompt(llmCtx, llm, prompt)
	if err != nil {
		return fallback
	}

	parsed, ok := parseRecommendationJSON(reply, catalog)
	if !ok {
		return fallback
	}
	parsed.GeneratedBy = "ai"
	return parsed
}

func buildRecommendationPrompt(specs sysinfo.DeviceSpecs, catalog []CatalogModel, useCase, language string) string {
	type compactEntry struct {
		ID            string   `json:"id"`
		Size          string   `json:"size"`
		MinSpec       string   `json:"min_spec"`
		RecSpec       string   `json:"rec_spec"`
		IsMultivector bool     `json:"is_multivector"`
		Languages     []string `json:"languages"`
		Notes         string   `json:"notes"`
	}
	compact := make([]compactEntry, 0, len(catalog))
	for _, m := range catalog {
		compact = append(compact, compactEntry{
			ID:            m.ID,
			Size:          m.Size,
			MinSpec:       m.MinSpec,
			RecSpec:       m.RecSpec,
			IsMultivector: m.IsMultivector,
			Languages:     m.Languages,
			Notes:         m.Notes,
		})
	}
	catalogJSON, _ := json.Marshal(compact)
	specsJSON, _ := json.Marshal(specs)

	if strings.TrimSpace(useCase) == "" {
		useCase = "general AI agent & RAG"
	}
	langLabel := resolveLanguageLabel(language)

	return fmt.Sprintf(
		"You are Kancil AI hardware-aware model advisor.\n"+
			"Host device specs: %s\n"+
			"User preference: use_case=%q, preferred_language=%q\n"+
			"Candidate embedding models: %s\n\n"+
			"Pick the single best embedding model ID from the candidate list (preferring single-vector hugot/ONNX-friendly models like intfloat/multilingual-e5-small, sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2, or sentence-transformers/all-MiniLM-L6-v2 when appropriate for CPU/RAM) and one alternative.\n"+
			"Write the \"reason\" field in %s.\n"+
			"Respond ONLY with valid JSON matching:\n"+
			`{"recommended_model_id":"...","alternative_model_id":"...","reason":"1-2 concise sentences explaining why it fits the device specs and use case"}`,
		string(specsJSON), useCase, langLabel, string(catalogJSON), langLabel,
	)
}

func resolveLanguageLabel(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "id":
		return "Indonesian"
	case "zh":
		return "Chinese (Simplified)"
	case "ja":
		return "Japanese"
	case "ar":
		return "Arabic"
	case "ru":
		return "Russian"
	case "en", "":
		return "English"
	default:
		return code
	}
}

func parseRecommendationJSON(raw string, catalog []CatalogModel) (AIRecommendation, bool) {
	cleaned := strings.TrimSpace(raw)
	if idx := strings.Index(cleaned, "{"); idx >= 0 {
		if end := strings.LastIndex(cleaned, "}"); end > idx {
			cleaned = cleaned[idx : end+1]
		}
	}
	var out AIRecommendation
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return AIRecommendation{}, false
	}
	if !catalogContains(catalog, out.RecommendedModelID) {
		return AIRecommendation{}, false
	}
	if !catalogContains(catalog, out.AlternativeModelID) || out.AlternativeModelID == out.RecommendedModelID {
		out.AlternativeModelID = DefaultModelID
	}
	if strings.TrimSpace(out.Reason) == "" {
		out.Reason = "Selected by AI based on your device CPU/RAM specifications."
	}
	return out, true
}

func catalogContains(catalog []CatalogModel, id string) bool {
	for _, m := range catalog {
		if m.ID == id {
			return true
		}
	}
	return false
}

func buildRuleBasedRecommendation(specs sysinfo.DeviceSpecs, catalog []CatalogModel, useCase, language string) AIRecommendation {
	if len(catalog) == 0 {
		return AIRecommendation{
			RecommendedModelID: DefaultModelID,
			Reason:             "Default lightweight 384-dim offline embedding model.",
			GeneratedBy:        "fallback",
		}
	}

	// Score single-vector hugot-compatible models that fit recommended specs
	preferMultilingual := strings.Contains(strings.ToLower(language), "indones") ||
		strings.Contains(strings.ToLower(language), "multi") ||
		language == ""

	bestIdx := 0
	bestScore := -1
	altID := DefaultModelID

	for i, m := range catalog {
		compat := EvaluateCompatibility(m, specs)
		if compat == "insufficient" {
			continue
		}
		score := 0
		switch compat {
		case "recommended":
			score += 50
		case "compatible":
			score += 25
		}
		if !m.IsMultivector {
			score += 30 // hugot FeatureExtractionPipeline works out-of-the-box with single-vector models
		}
		if preferMultilingual {
			for _, l := range m.Languages {
				if strings.EqualFold(l, "Indonesian") || strings.EqualFold(l, "Multilingual") {
					score += 20
					break
				}
			}
		}
		if strings.Contains(strings.ToLower(useCase), "code") && strings.Contains(strings.ToLower(m.ID), "code") {
			score += 25
		}
		// Slight preference for lighter RAM footprint when scores tie
		if m.RecRAMMB <= 2048 {
			score += 10
		}
		if score > bestScore {
			if bestScore >= 0 {
				altID = catalog[bestIdx].ID
			}
			bestScore = score
			bestIdx = i
		}
	}

	chosen := catalog[bestIdx]
	if altID == chosen.ID && len(catalog) > 1 {
		for _, m := range catalog {
			if m.ID != chosen.ID && EvaluateCompatibility(m, specs) != "insufficient" {
				altID = m.ID
				break
			}
		}
	}

	return AIRecommendation{
		RecommendedModelID: chosen.ID,
		AlternativeModelID: altID,
		Reason: fmt.Sprintf(
			"Recommended %s (%s) for your %d-core CPU and %d MB RAM (%s).",
			chosen.ID, chosen.Size, specs.CPUCores, specs.TotalRAMMB, chosen.Pros,
		),
		GeneratedBy: "fallback",
	}
}
