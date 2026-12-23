package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/nnivxix/utub/internal/binmgr"
)

func missingTools() binmgr.Set {
	return binmgr.Set{
		YTDLP:  binmgr.Tool{Name: "yt-dlp", Required: true, Err: binmgr.ErrNotFound},
		FFmpeg: binmgr.Tool{Name: "ffmpeg", Required: true, Path: "/bin/ffmpeg", Version: "7.0"},
	}
}

func TestSetupScreenOpensWhenToolMissing(t *testing.T) {
	t.Parallel()

	r := newRoot(Deps{Tools: missingTools()})
	if r.screen != screenSetup {
		t.Fatalf("screen = %v, want setup", r.screen)
	}

	view := r.setup.View()
	for _, want := range []string{"yt-dlp", "not installed", "ffmpeg"} {
		if !strings.Contains(view, want) {
			t.Errorf("setup view missing %q:\n%s", want, view)
		}
	}
}

func TestSetupContinuesToHomeOnceInstalled(t *testing.T) {
	t.Parallel()

	r := newRoot(Deps{Tools: missingTools()})
	ok := binmgr.Set{
		YTDLP:  binmgr.Tool{Name: "yt-dlp", Required: true, Path: "/bin/yt-dlp", Version: "2025.01.01"},
		FFmpeg: binmgr.Tool{Name: "ffmpeg", Required: true, Path: "/bin/ffmpeg", Version: "7.0"},
	}

	model, _ := r.Update(setupCheckMsg{set: ok})
	if got := model.(root).screen; got != screenHome {
		t.Fatalf("screen = %v, want home after install", got)
	}
}

func TestSetupSkippedWhenReadyOrDemo(t *testing.T) {
	t.Parallel()

	if r := newRoot(Deps{}); r.screen != screenHome {
		t.Errorf("zero Tools: screen = %v, want home", r.screen)
	}
	if r := newRoot(Deps{Tools: missingTools(), Demo: true}); r.screen != screenHome {
		t.Errorf("demo: screen = %v, want home", r.screen)
	}
}

func TestSetupFlagsOldYTDLP(t *testing.T) {
	t.Parallel()

	tool := binmgr.Tool{Name: "yt-dlp", Required: true, Path: "/bin/yt-dlp", Version: "2020.01.01",
		Err: errors.Join(binmgr.ErrTooOld)}
	if out := toolBlock(tool); !strings.Contains(out, "too old") {
		t.Errorf("toolBlock = %q, want an update prompt", out)
	}
}

func readyTools() binmgr.Set {
	return binmgr.Set{
		YTDLP:  binmgr.Tool{Name: "yt-dlp", Required: true, Path: "/bin/yt-dlp", Version: "2025.01.01"},
		FFmpeg: binmgr.Tool{Name: "ffmpeg", Required: true, Path: "/bin/ffmpeg", Version: "7.0"},
	}
}

func TestSetupOffersSkippableJSRuntime(t *testing.T) {
	t.Parallel()

	r := newRoot(Deps{Tools: readyTools(), NeedJS: true})
	if r.screen != screenSetup || !r.setup.canSkip() {
		t.Fatalf("screen = %v canSkip = %v, want setup with skip", r.screen, r.setup.canSkip())
	}

	model, _ := r.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if got := model.(root).screen; got != screenHome {
		t.Fatalf("after enter screen = %v, want home", got)
	}
}

func TestSetupJSRuntimeInstalledContinues(t *testing.T) {
	t.Parallel()

	r := newRoot(Deps{Tools: readyTools(), NeedJS: true})
	model, _ := r.Update(setupCheckMsg{set: readyTools(), needJS: false})
	if got := model.(root).screen; got != screenHome {
		t.Fatalf("screen = %v, want home once the runtime appears", got)
	}
}
