package binmgr

import "os/exec"

// jsRuntimes are the runtimes yt-dlp can use to run YouTube's challenge solver,
// in the order yt-dlp prefers them. exec.LookPath handles ".exe" on Windows.
var jsRuntimes = []string{"deno", "node", "bun", "qjs"}

// JSRuntimeHints lists install paths for the recommended runtime.
var JSRuntimeHints = []string{
	"brew install deno",
	"winget install DenoLand.Deno",
	"sudo apt install nodejs   (or: curl -fsSL https://deno.land/install.sh | sh)",
}

// FindJSRuntime reports the first JavaScript runtime on PATH, or "" if none.
func FindJSRuntime() (name, path string) {
	for _, candidate := range jsRuntimes {
		if p, err := exec.LookPath(candidate); err == nil {
			return candidate, p
		}
	}
	return "", ""
}
