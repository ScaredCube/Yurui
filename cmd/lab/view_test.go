package main

import (
	"testing"
	"time"

	"github.com/ScaredCube/Yurui/yui"
	"github.com/egoist/mygo/ui"
)

func TestLabAppShellLayoutAndSidebar(t *testing.T) {
	app := newLabApp()
	tt := ui.NewTester(app.view, 1080, 720)
	defer tt.Close()

	tt.Frame()
	if app.sidebarMode.Peek() != yui.SidebarExpanded {
		t.Fatalf("expected initial SidebarExpanded, got %v", app.sidebarMode.Peek())
	}
	if app.activePageID.Peek() != "overview" {
		t.Fatalf("expected initial overview page, got %q", app.activePageID.Peek())
	}
	if !tt.HasText("Warm & Quiet native components for MyGo.") {
		t.Fatalf("expected Overview hero text to be visible")
	}

	// Ctrl+1 / Ctrl+2 shortcuts must NOT switch pages anymore.
	tt.Key(ui.Ctrl, ui.Key1)
	tt.Key(ui.Ctrl, ui.Key2)
	tt.Frame()
	if app.activePageID.Peek() != "overview" {
		t.Fatalf("expected Ctrl+digit shortcuts to be disabled, got page=%q", app.activePageID.Peek())
	}

	// Sidebar search filters pages cleanly and restores on clear.
	app.navSearch.Set("drawer")
	tt.Frame()
	if !tt.HasText("Dialogs & Drawers") {
		t.Fatalf("expected search for 'drawer' to show Dialogs & Drawers")
	}
	if tt.HasText("Text Inputs") {
		t.Fatalf("expected search for 'drawer' to filter out Text Inputs")
	}
	app.navSearch.Set("")
	tt.Frame()
	if !tt.HasText("Text Inputs") {
		t.Fatalf("expected clearing search to restore Text Inputs")
	}

	// Switch to Sidebar & Shell page via Sidebar item.
	if err := tt.Click("Sidebar & Shell"); err != nil {
		t.Fatalf("click Sidebar & Shell: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Three-State Sidebar") {
		t.Fatalf("expected Sidebar & Shell content to be visible")
	}

	// Embedded AppShell Menu button toggles demoShellNavOpen cleanly.
	tt.Scroll(ui.Point{X: 600, Y: 400}, 0, 350)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("Menu"); err != nil {
		t.Fatalf("click AppShell Menu button: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if app.demoShellNavOpen.Peek() {
		t.Fatalf("expected AppShell Menu button to collapse embedded nav")
	}

	// Cycle sidebar mode with Ctrl+B: Expanded -> Compact -> Collapsed -> Expanded.
	tt.Key(ui.Ctrl, ui.KeyB)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if app.sidebarMode.Peek() != yui.SidebarCompact {
		t.Fatalf("expected SidebarCompact after first Ctrl+B, got %v", app.sidebarMode.Peek())
	}

	tt.Key(ui.Ctrl, ui.KeyB)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if app.sidebarMode.Peek() != yui.SidebarCollapsed {
		t.Fatalf("expected SidebarCollapsed after second Ctrl+B, got %v", app.sidebarMode.Peek())
	}

	tt.Key(ui.Ctrl, ui.KeyB)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if app.sidebarMode.Peek() != yui.SidebarExpanded {
		t.Fatalf("expected SidebarExpanded after third Ctrl+B, got %v", app.sidebarMode.Peek())
	}

	// Switch to Dialogs & Drawers and test Right Drawer + Escape.
	if err := tt.Click("Dialogs & Drawers"); err != nil {
		t.Fatalf("click Dialogs & Drawers: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("Right Drawer"); err != nil {
		t.Fatalf("click Right Drawer: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Inspector Drawer") {
		t.Fatalf("expected Right Drawer header to be visible")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if app.demoDrawerRightOpen.Peek() {
		t.Fatalf("expected Right Drawer to close on Escape")
	}

	// Toggle Theme Popover from top-right page header controls.
	if err := tt.Click("Lavender"); err != nil {
		t.Fatalf("click theme popover button: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !app.themePopOpen.Peek() {
		t.Fatalf("expected theme popover to open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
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
