package core

import (
	"context"
	"errors"
	"strings"
	"sync"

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

// AutoAuth borrows the user's YouTube session from a browser they are already
// signed in to, so nobody has to copy a Cookie header by hand.
//
// It is only consulted when yt-dlp reports the "confirm you're not a bot"
// check and the user has configured no cookie of their own. The browser that
// works is remembered, so the download that follows the probe reuses it
// instead of searching again. Safe for concurrent use; a nil *AutoAuth is a
// valid "disabled" value.
type AutoAuth struct {
	// Browsers lists yt-dlp browser names to try, in order.
	Browsers []string

	mu    sync.Mutex
	found string
}

// Browser returns the browser that last worked, or "".
func (a *AutoAuth) Browser() string {
	if a == nil {
		return ""
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.found
}

func (a *AutoAuth) remember(browser string) {
	a.mu.Lock()
	a.found = browser
	a.mu.Unlock()
}

// authArgs is AuthArgs plus the remembered browser: an explicit setting always
// wins, then whatever the auto-detection last found.
func authArgs(cfg config.Config, auto *AutoAuth) []string {
	// A browser only gets remembered after the configured session (if any)
	// failed the bot check, so it takes precedence over a stale saved cookie.
	if b := auto.Browser(); b != "" {
		return []string{"--cookies-from-browser", b}
	}
	return AuthArgs(cfg)
}

// withoutAuth drops the configured session, so a retry with a browser does not
// also send an expired cookie.
func withoutAuth(cfg config.Config) config.Config {
	cfg.Cookie, cfg.CookiesFromBrowser = "", ""
	return cfg
}

// retryWithBrowsers re-runs attempt once per candidate browser until one stops
// hitting the bot check, including when a saved cookie has expired. attempt
// receives the extra auth flags. It returns the
// first non-bot-check outcome, or the original error when nothing helps, so the
// user still sees the real reason.
func (a *AutoAuth) retryWithBrowsers(ctx context.Context, cfg config.Config, first error,
	attempt func(extra []string) error) error {
	if a == nil || len(a.Browsers) == 0 || !errors.Is(first, ErrBotCheck) {
		return first
	}

	for _, browser := range a.Browsers {
		if ctx.Err() != nil {
			return first
		}
		err := attempt([]string{"--cookies-from-browser", browser})
		if err == nil {
			a.remember(browser)
			return nil
		}
		if !errors.Is(err, ErrBotCheck) && !isCookieReadFailure(err) {
			// The browser worked well enough to get past the check; this is a
			// different problem (private video, no network), so stop guessing.
			a.remember(browser)
			return err
		}
	}
	return first
}

// isCookieReadFailure recognises yt-dlp being unable to open a browser's cookie
// store (not installed, never run, keychain denied, no Full Disk Access).
func isCookieReadFailure(err error) bool {
	text := strings.ToLower(err.Error())
	for _, needle := range []string{
		"could not find", "could not copy", "failed to decrypt", "cookies database",
		"operation not permitted", "permission denied", "unsupported browser", "no such file",
	} {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}
