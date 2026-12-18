package core

import (
	"strings"

	"github.com/nnivxix/utub/internal/config"
)

// AuthArgs returns the yt-dlp flags that carry the user's YouTube session, used
// by both the probe and the download so they never disagree.
//
// A pasted Cookie header (copied from the browser's network inspector) wins
// over cookies_from_browser: it is explicit, and it works where reading the
// browser's cookie store is blocked. A leading "Cookie:" is tolerated because
// that is how some devtools copy it.
func AuthArgs(cfg config.Config) []string {
	if cookie := cleanCookie(cfg.Cookie); cookie != "" {
		return []string{"--add-header", "Cookie:" + cookie}
	}
	if browser := strings.TrimSpace(cfg.CookiesFromBrowser); browser != "" {
		return []string{"--cookies-from-browser", browser}
	}
	return nil
}

func cleanCookie(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 7 && strings.EqualFold(s[:7], "cookie:") {
		s = strings.TrimSpace(s[7:])
	}
	return s
}

// ChallengeArgs lets yt-dlp fetch its YouTube JavaScript-challenge solver (the
// "EJS" scripts) on first use and cache it. Without the solver YouTube serves
// only storyboard images and every probe ends in "Requested format is not
// available". It is a yt-dlp flag, so it behaves the same on every OS; the
// JavaScript runtime that runs the solver is checked by `utub --doctor`.
func ChallengeArgs() []string {
	return []string{"--remote-components", "ejs:github"}
}
