package main

import (
	"testing"
	"time"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/egoist/mygo/ui"
)

func TestWebDemoAllStoriesRenderCleanly(t *testing.T) {
	stories := allStoryIDs()
	if len(stories) < 30 {
		t.Fatalf("expected at least 30 stories, got %d", len(stories))
	}

	app := newDemoApp(stories[0], true, theme.PresetLavender, theme.ContrastStandard)
	tt := ui.NewTester(app.view, 960, 620)
	defer tt.Close()

	for _, id := range stories {
		app.storyID.Set(id)
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
	}

	// Verify live theme switching across presets, modes, and contrast levels
	app.storyID.Set("home-hero")
	tt.Frame()
	app.applyThemeParams("light", "sakura", "medium")
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	app.applyThemeParams("dark", "ink", "high")
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	app.applyThemeParams("dark", "lavender", "standard")
	tt.Advance(150 * time.Millisecond)
	tt.Frame()

	// Verify full-lab search & page switching
	app.storyID.Set("full-lab")
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Warm & Quiet native components for MyGo.") {
		t.Fatalf("expected full-lab overview hero text to be visible")
	}
	app.labNavSearch.Set("totp")
	tt.Frame()
	if !tt.HasText("Text Inputs") {
		t.Fatalf("expected search for 'totp' to show Text Inputs")
	}
	app.labNavSearch.Set("")
	tt.Frame()

	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("expected 0 Untracked reads, got: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("expected 0 StaticEffects, got: %v", se)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Fatalf("expected 0 OwnedWrites, got: %v", ow)
	}
	if dm := tt.DisposedMemos(); len(dm) > 0 {
		t.Fatalf("expected 0 DisposedMemos, got: %v", dm)
	}
}
