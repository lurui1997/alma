package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Under QQ 2006 (and other retro themes), sbChrome swaps to w3BandP for the
// white icons on the dark-blue title bar, but popovers opened from sbNewButton
// (such as Herdr's New Session menu) sit on a light #f2f8ff panel and must use
// the window palette's dark foreground text rather than white (GitHub: lemyx, #1535).
func TestQQ2006HerdrNewSessionMenuContrast(t *testing.T) {
	f := &hdsAgentsFake{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !f.serve(w, r) {
			w.Write([]byte("{}"))
		}
	}))
	t.Cleanup(srv.Close)

	a, _ := liveApp()
	a.themeSetting = "light"
	a.settingsTree = map[string]any{
		"general":     map[string]any{"theme": "light"},
		"themeConfig": map[string]any{"lightTheme": "qq2006"},
	}
	ch := make(chan func(), 1024)
	a.post = func(fn func()) { ch <- fn }
	a.hdsConnect(srv.URL)
	tt := ui.NewTester(a.View, 1200, 760)
	frames := func(n int) {
		for range n {
			for drained := false; !drained; {
				select {
				case fn := <-ch:
					fn()
				default:
					drained = true
				}
			}
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
	}
	frames(2)
	if a.hds.reg == nil {
		t.Fatal("no herdr registry")
	}
	t.Cleanup(a.hds.reg.Close)
	a.navigate(a.hdsSidePath(true))
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	for ctx.Err() == nil && !(a.hdsSelected().State.HerdrOnline && len(a.hdsSelected().State.Snapshot.Workspaces) > 0 && a.hdsSelected().State.Installed != nil) {
		frames(4)
		time.Sleep(10 * time.Millisecond)
	}
	if !a.hdsSelected().State.HerdrOnline {
		t.Fatal("fake herdr never came online")
	}

	// Open the Herdr New Session popover from the sidebar title bar under QQ 2006.
	a.settingsTree = map[string]any{
		"general":     map[string]any{"theme": "light"},
		"themeConfig": map[string]any{"lightTheme": "qq2006"},
	}
	a.sidebarShown = true
	a.hds.newTabMenu = true
	frames(12)
	if !qq2006On() {
		t.Fatalf("expected qq2006On() to be true, retroName=%q", a.retroName(false))
	}

	// Locate the "Terminal" row inside the sidebar New Session popover (left side).
	var rect ui.Rect
	found := false
	for _, r := range tt.FindAll("Terminal") {
		if r.X < 400 && r.W > 0 && r.H > 0 {
			rect, found = r, true
			break
		}
	}
	if !found {
		t.Fatalf("expected Terminal item in Herdr new-session popover on left side; matches=%+v", tt.FindAll("Terminal"))
	}

	// Sample pixels inside the Terminal label. On the #f2f8ff QQ 2006 menu surface,
	// dark navy text (#0b2545) produces clearly dark pixels rather than invisible white text.
	img := tt.Image()
	b := img.Bounds()
	x0 := max(b.Min.X, int(rect.X))
	x1 := min(b.Max.X, int(rect.X+rect.W))
	y0 := max(b.Min.Y, int(rect.Y))
	y1 := min(b.Max.Y, int(rect.Y+rect.H))
	darkPixels := 0
	minLuma := 255.0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			luma := 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(bl>>8)
			if luma < minLuma {
				minLuma = luma
			}
			if luma < 120 {
				darkPixels++
			}
		}
	}
	if darkPixels < 10 {
		t.Fatalf("Terminal menu label in QQ 2006 Herdr new-session menu has low contrast: darkPixels=%d minLuma=%.1f rect=%+v", darkPixels, minLuma, rect)
	}
}
