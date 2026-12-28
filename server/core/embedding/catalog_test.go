package embedding

import (
	"context"
	"testing"

	"kancil/server/core/agent"
	"kancil/server/core/sysinfo"
)

func TestLoadCatalogAndCompatibility(t *testing.T) {
	catalog, err := LoadCatalog(nil)
	if err != nil {
		t.Fatalf("LoadCatalog failed: %v", err)
	}
	if len(catalog) != 21 {
		t.Fatalf("expected 21 models in catalog, got %d", len(catalog))
	}

	specs := sysinfo.DeviceSpecs{
		CPUCores:        4,
		TotalRAMMB:      8192,
		AvailableRAMMB:  4096,
		AvailableDiskMB: 20000,
		OS:              "darwin",
		Arch:            "arm64",
	}
	rec := RecommendModel(context.Background(), specs, catalog, agent.ProviderConfig{}, "general", "Indonesian")
	if rec.RecommendedModelID == "" {
		t.Fatalf("expected non-empty recommended_model_id")
	}
	if !catalogContains(catalog, rec.RecommendedModelID) {
		t.Fatalf("recommended model %q not found in catalog", rec.RecommendedModelID)
	}

	lowSpecs := sysinfo.DeviceSpecs{
		CPUCores:        1,
		TotalRAMMB:      512,
		AvailableRAMMB:  256,
		AvailableDiskMB: 200,
	}
	for _, m := range catalog {
		if m.ID == "BAAI/bge-m3" && EvaluateCompatibility(m, lowSpecs) != "insufficient" {
			t.Fatalf("expected BAAI/bge-m3 to be insufficient on 512MB RAM / 200MB disk")
		}
	}
}
