package service

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"kancil/server/modules/workspace/model"
)

// PickNativeFolder opens the host OS native folder selection dialog and returns the chosen absolute path.
// On headless environments without a display/dialog tool, Unsupported is returned as true so the UI can fall back.
func PickNativeFolder(ctx context.Context) (model.PickFolderResultDTO, error) {
	pickCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	switch runtime.GOOS {
	case "darwin":
		return pickDarwinFolder(pickCtx)
	case "windows":
		return pickWindowsFolder(pickCtx)
	case "linux":
		return pickLinuxFolder(pickCtx)
	default:
		return model.PickFolderResultDTO{Unsupported: true}, nil
	}
}

func pickDarwinFolder(ctx context.Context) (model.PickFolderResultDTO, error) {
	if _, err := exec.LookPath("osascript"); err != nil {
		return model.PickFolderResultDTO{Unsupported: true}, nil
	}
	script := `POSIX path of (choose folder with prompt "Select Project Folder")`
	cmd := exec.CommandContext(ctx, "osascript", "-e", script)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		errText := stderr.String()
		if strings.Contains(errText, "-128") || strings.Contains(strings.ToLower(errText), "cancel") {
			return model.PickFolderResultDTO{Cancelled: true}, nil
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return model.PickFolderResultDTO{Cancelled: true}, nil
		}
		return model.PickFolderResultDTO{}, errors.New(strings.TrimSpace(errText))
	}
	selected := strings.TrimSpace(stdout.String())
	if len(selected) > 1 {
		selected = strings.TrimRight(selected, "/")
	}
	if selected == "" {
		return model.PickFolderResultDTO{Cancelled: true}, nil
	}
	return model.PickFolderResultDTO{Path: selected}, nil
}

func pickWindowsFolder(ctx context.Context) (model.PickFolderResultDTO, error) {
	psExe, err := exec.LookPath("powershell")
	if err != nil {
		return model.PickFolderResultDTO{Unsupported: true}, nil
	}
	psScript := `Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description = 'Select Project Folder'; $d.UseDescriptionForTitle = $true; if ($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $d.SelectedPath }`
	cmd := exec.CommandContext(ctx, psExe, "-NoProfile", "-Sta", "-Command", psScript)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return model.PickFolderResultDTO{Cancelled: true}, nil
		}
		return model.PickFolderResultDTO{}, errors.New(strings.TrimSpace(stderr.String()))
	}
	selected := strings.TrimSpace(stdout.String())
	if selected == "" {
		return model.PickFolderResultDTO{Cancelled: true}, nil
	}
	return model.PickFolderResultDTO{Path: selected}, nil
}

func pickLinuxFolder(ctx context.Context) (model.PickFolderResultDTO, error) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return model.PickFolderResultDTO{Unsupported: true}, nil
	}
	if zenity, err := exec.LookPath("zenity"); err == nil {
		cmd := exec.CommandContext(ctx, zenity, "--file-selection", "--directory", "--title=Select Project Folder")
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
				return model.PickFolderResultDTO{Cancelled: true}, nil
			}
			return model.PickFolderResultDTO{}, errors.New(strings.TrimSpace(stderr.String()))
		}
		selected := strings.TrimSpace(stdout.String())
		if selected == "" {
			return model.PickFolderResultDTO{Cancelled: true}, nil
		}
		return model.PickFolderResultDTO{Path: selected}, nil
	}
	if kdialog, err := exec.LookPath("kdialog"); err == nil {
		cmd := exec.CommandContext(ctx, kdialog, "--getexistingdirectory", ".")
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
				return model.PickFolderResultDTO{Cancelled: true}, nil
			}
			return model.PickFolderResultDTO{}, errors.New(strings.TrimSpace(stderr.String()))
		}
		selected := strings.TrimSpace(stdout.String())
		if selected == "" {
			return model.PickFolderResultDTO{Cancelled: true}, nil
		}
		return model.PickFolderResultDTO{Path: selected}, nil
	}
	return model.PickFolderResultDTO{Unsupported: true}, nil
}
