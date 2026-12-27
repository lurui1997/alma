package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yetone/alma/desktop-native/internal/api"
)

// A remote chat shows this computer's update badge; clicking it opens this
// computer's Software Update dialog over the remote chat. It used to open
// the remote chat's own dialog, which a remote chat never draws, so the
// badge did nothing until the window switched back to This Computer.
func TestRcUpdateBadgeOpensDialog(t *testing.T) {
	root := New()
	kid := New()
	kid.rc.parent = root
	kid.rc.host = "mbp"
	aboutUpd = aboutUpdate{status: "update-available", version: "9.9.9", pending: &pkgUpdate{Version: "9.9.9"}}
	t.Cleanup(func() { aboutUpd = aboutUpdate{} })
	view := func(c *ui.Context) {
		p := kid.palette(c)
		ui.Row(c).Fill().Children(func() { kid.cvUpdateBadgeButton(c, p) })
		kid.cvAppOverlays(c, p)
	}
	tt := ui.NewTester(view, 1000, 700)
	tt.Frame()
	if tt.HasText("Download Now") {
		t.Fatal("dialog shown before the click")
	}
	if err := tt.Click("Update"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !root.cvApp().updOpen || kid.cvApp().updOpen {
		t.Fatalf("updOpen root=%v kid=%v; want the root's", root.cvApp().updOpen, kid.cvApp().updOpen)
	}
	if !tt.HasText("Download Now") {
		t.Fatalf("the remote chat drew no Software Update dialog; texts %v", tt.Texts())
	}
}

// In compact footer mode with a downloaded update ("Restart to update"),
// hovering the Update badge must attach a single tooltip rather than stacking
// "Update available" under "Restart to update" (#432).
func TestUpdateBadgeCompactSingleTooltip(t *testing.T) {
	a := New()
	a.sidebarMode = "simple"
	aboutUpd = aboutUpdate{status: "update-downloaded", version: "9.9.9", pending: &pkgUpdate{Version: "9.9.9"}}
	t.Cleanup(func() { aboutUpd = aboutUpdate{} })
	// Narrow footer width forces sbFootPill into compact (icon-only) mode.
	view := func(c *ui.Context) {
		p := a.palette(c)
		ui.Column(c).Width(140).Children(func() { a.sbFooter(c, p) })
	}
	tt := ui.NewTester(view, 160, 200)
	tt.Frame()
	tt.Frame()
	btn, ok := tt.Find("Restart to update")
	if !ok {
		t.Fatalf("compact Update badge not found; texts=%v", tt.Texts())
	}
	tt.Move(btn.X+btn.W/2, btn.Y+btn.H/2)
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Restart to update") {
		t.Fatalf("expected compact tooltip %q, texts=%v", "Restart to update", tt.Texts())
	}
	if tt.HasText("Update available") {
		t.Fatalf("overlapping tooltip %q also rendered in compact mode, texts=%v", "Update available", tt.Texts())
	}
}

// In sbFooterPad (both Simple and Project sidebar modes), the Update badge
// must have a leading horizontal gap after the Archived pill, matching other
// footer pills (#432).
func TestUpdateBadgeFooterLeadingMargin(t *testing.T) {
	for _, mode := range []string{"simple", "project"} {
		t.Run(mode, func(t *testing.T) {
			a := New()
			a.sidebarMode = mode
			a.threads = []api.Thread{{
				ID:       "t-arch",
				Title:    "Old chat",
				Metadata: json.RawMessage(`{"gtdStatus":"archived"}`),
			}}
			aboutUpd = aboutUpdate{status: "update-available", version: "9.9.9", pending: &pkgUpdate{Version: "9.9.9"}}
			t.Cleanup(func() { aboutUpd = aboutUpdate{} })
			view := func(c *ui.Context) {
				p := a.palette(c)
				ui.Column(c).Width(360).Children(func() { a.sbFooter(c, p) })
			}
			tt := ui.NewTester(view, 400, 200)
			tt.Frame()
			tt.Frame()
			archB, ok := tt.Find("Archived 1")
			if !ok {
				t.Fatalf("Archived pill not found; texts=%v", tt.Texts())
			}
			updB, ok := tt.Find("Update")
			if !ok {
				t.Fatalf("Update badge not found; texts=%v", tt.Texts())
			}
			gap := updB.X - (archB.X + archB.W)
			if gap < 4 {
				t.Fatalf("%s mode: gap between Archived pill (right=%.2f) and Update badge (left=%.2f) = %.2f, want >= 4",
					mode, archB.X+archB.W, updB.X, gap)
			}
		})
	}
}
