package sysinfo

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

// DeviceSpecs holds host hardware metrics used for embedding model compatibility and AI recommendations.
type DeviceSpecs struct {
	CPUCores        int    `json:"cpu_cores"`
	TotalRAMMB      uint64 `json:"total_ram_mb"`
	AvailableRAMMB  uint64 `json:"available_ram_mb"`
	AvailableDiskMB uint64 `json:"available_disk_mb"`
	OS              string `json:"os"`
	Arch            string `json:"arch"`
}

// GetDeviceSpecs reads host CPU, memory, and available disk space at targetPath.
func GetDeviceSpecs(targetPath string) DeviceSpecs {
	specs := DeviceSpecs{
		CPUCores: runtime.NumCPU(),
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
	}

	if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
		specs.TotalRAMMB = vm.Total / (1024 * 1024)
		avail := vm.Available
		if avail == 0 {
			avail = vm.Free
		}
		specs.AvailableRAMMB = avail / (1024 * 1024)
	}

	diskTarget := resolveExistingDir(targetPath)
	if du, err := disk.Usage(diskTarget); err == nil && du != nil {
		specs.AvailableDiskMB = du.Free / (1024 * 1024)
	}

	return specs
}

func resolveExistingDir(p string) string {
	if p == "" {
		return "."
	}
	cur := p
	for {
		if info, err := os.Stat(cur); err == nil && info.IsDir() {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur || parent == "" {
			return "."
		}
		cur = parent
	}
}
