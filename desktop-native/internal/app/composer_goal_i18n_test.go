package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yetone/alma/desktop-native/internal/i18n"
)

// The "keep this thread working" dialog translated its two field titles,
// but the placeholders, hints, Cancel and Start stayed English literals.
// In a Chinese UI those strings now follow the locale; English is unchanged.
func TestGoalDialogStringsFollowLocale(t *testing.T) {
	prev := i18n.Language()
	t.Cleanup(func() { i18n.SetLanguage(prev) })

	openGoal := func(t *testing.T, lang, more, item string) []string {
		t.Helper()
		i18n.SetLanguage(lang)
		a, _ := liveApp()
		tt := ui.NewTester(a.View, 1200, 700)
		rfFrames(tt, 10)
		if err := tt.Click(more); err != nil {
			t.Fatalf("%s more: %v; texts: %q", lang, err, tt.Texts())
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if err := tt.Click(item); err != nil {
			t.Fatalf("%s goal item: %v; texts: %q", lang, err, tt.Texts())
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !a.cmp.goalP.open {
			t.Fatalf("%s: goal dialog did not open; texts: %q", lang, tt.Texts())
		}
		return tt.Texts()
	}

	has := func(texts []string, want string) bool {
		for _, s := range texts {
			if s == want {
				return true
			}
		}
		return false
	}

	zh := openGoal(t, "zh", "添加文件和更多", "让此会话持续工作")
	// Placeholders are painted by the input, not listed among the frame texts.
	for _, want := range []string{
		"每轮结束后由单独的模型检查。请写明它能在对话中看到的证据。",
		"以间隔开头——5m、2h、1d。7 天后停止。",
		"取消",
		"开始",
	} {
		if !has(zh, want) {
			t.Errorf("zh goal dialog missing %q; texts: %q", want, zh)
		}
	}
	for _, bad := range []string{
		"Checked after every turn by a separate model. Name evidence it can see in the conversation.",
		"Lead with an interval — 5m, 2h, 1d. Stops after 7 days.",
		"Cancel",
		"Start",
	} {
		if has(zh, bad) {
			t.Errorf("zh goal dialog still shows English %q", bad)
		}
	}

	en := openGoal(t, "en", "Add files and more", "Keep this thread working")
	for _, want := range []string{
		"Checked after every turn by a separate model. Name evidence it can see in the conversation.",
		"Lead with an interval — 5m, 2h, 1d. Stops after 7 days.",
		"Cancel",
		"Start",
	} {
		if !has(en, want) {
			t.Errorf("en goal dialog missing %q; texts: %q", want, en)
		}
	}
}
