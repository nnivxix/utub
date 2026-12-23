package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// browser is one yt-dlp --cookies-from-browser name and how to tell it is
// installed on each OS.
type browser struct {
	name  string   // yt-dlp's name for it
	apps  []string // macOS app bundle names
	bins  []string // Linux executables
	winOK bool     // Windows: always worth a try, yt-dlp fails fast when absent
}

// browsers is ordered least-intrusive first: Firefox needs no keychain prompt,
// Chromium browsers may ask for the login keychain, Safari needs Full Disk
// Access on macOS and so goes last.
var browsers = []browser{
	{name: "firefox", apps: []string{"Firefox.app"}, bins: []string{"firefox"}, winOK: true},
	{name: "chrome", apps: []string{"Google Chrome.app"}, bins: []string{"google-chrome", "google-chrome-stable"}, winOK: true},
	{name: "brave", apps: []string{"Brave Browser.app"}, bins: []string{"brave-browser", "brave"}, winOK: true},
	{name: "edge", apps: []string{"Microsoft Edge.app"}, bins: []string{"microsoft-edge", "microsoft-edge-stable"}, winOK: true},
	{name: "vivaldi", apps: []string{"Vivaldi.app"}, bins: []string{"vivaldi"}},
	{name: "opera", apps: []string{"Opera.app"}, bins: []string{"opera"}},
	{name: "chromium", apps: []string{"Chromium.app"}, bins: []string{"chromium", "chromium-browser"}},
	{name: "safari", apps: []string{"Safari.app"}},
}

// InstalledBrowsers returns the yt-dlp browser names found on this machine, in
// the order they should be tried when YouTube asks for a signed-in session.
func InstalledBrowsers() []string {
	home, _ := os.UserHomeDir()

	var found []string
	for _, b := range browsers {
		switch runtime.GOOS {
		case "darwin":
			for _, app := range b.apps {
				if exists(filepath.Join("/Applications", app)) || (home != "" && exists(filepath.Join(home, "Applications", app))) {
					found = append(found, b.name)
					break
				}
			}
		case "windows":
			if b.winOK {
				found = append(found, b.name)
			}
		default:
			for _, bin := range b.bins {
				if _, err := exec.LookPath(bin); err == nil {
					found = append(found, b.name)
					break
				}
			}
		}
	}
	return found
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
