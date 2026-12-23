package platform

import (
	"os/exec"
	"runtime"
)

// InstallCommand returns the one command that installs tool on this OS, e.g.
// "brew install ffmpeg". tool is a binary name: yt-dlp, ffmpeg, deno.
// It returns "" for a tool or OS it has no single answer for.
func InstallCommand(tool string) string {
	switch runtime.GOOS {
	case "darwin":
		return "brew install " + tool
	case "windows":
		if id := wingetIDs[tool]; id != "" {
			return "winget install " + id
		}
	case "linux":
		switch tool {
		case "yt-dlp":
			return "pipx install yt-dlp   (or: sudo apt install yt-dlp)"
		case "deno":
			return "curl -fsSL https://deno.land/install.sh | sh"
		default:
			return "sudo apt install " + tool
		}
	}
	return ""
}

// UpdateCommand returns the command that upgrades yt-dlp, or "" when unknown.
func UpdateCommand() string {
	switch runtime.GOOS {
	case "darwin":
		return "brew upgrade yt-dlp"
	case "windows":
		return "winget upgrade yt-dlp.yt-dlp"
	default:
		return "yt-dlp -U   (or: pipx upgrade yt-dlp)"
	}
}

// NeedsPackageManager returns a hint when the OS's usual package manager is
// missing (Homebrew on a fresh Mac), "" otherwise.
func NeedsPackageManager() string {
	if runtime.GOOS == "darwin" {
		if _, err := exec.LookPath("brew"); err != nil {
			return "Homebrew is not installed — get it first from https://brew.sh"
		}
	}
	return ""
}

var wingetIDs = map[string]string{
	"yt-dlp": "yt-dlp.yt-dlp",
	"ffmpeg": "Gyan.FFmpeg",
	"deno":   "DenoLand.Deno",
}
