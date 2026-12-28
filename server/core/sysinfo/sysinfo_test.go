package sysinfo

import "testing"

func TestGetDeviceSpecs(t *testing.T) {
	specs := GetDeviceSpecs(".")
	if specs.CPUCores <= 0 {
		t.Fatalf("expected positive cpu_cores, got %d", specs.CPUCores)
	}
	if specs.TotalRAMMB == 0 {
		t.Fatalf("expected non-zero total_ram_mb")
	}
	if specs.OS == "" || specs.Arch == "" {
		t.Fatalf("expected OS and Arch to be populated, got %+v", specs)
	}
}
