package server

import (
	"context"
	"testing"

	"github.com/yetone/alma/server-go/internal/routetest"
)

// Bot Room lane replies that finish via AttemptCompletion (e.g. Gemini) must
// extract tool-AttemptCompletion's result instead of returning only an opening
// narration line or an empty string (GitHub: #1483).
func TestRoomMessageTextAttemptCompletion(t *testing.T) {
	db := routetest.DB(t, `
CREATE TABLE chat_messages (
	id TEXT PRIMARY KEY,
	thread_id TEXT NOT NULL,
	message TEXT NOT NULL,
	metadata TEXT
);
`)
	insert := func(id, msg string) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO chat_messages (id, thread_id, message) VALUES (?, 'lane-1', ?)`, id, msg); err != nil {
			t.Fatal(err)
		}
	}

	// Case 1: opening text before tools + AttemptCompletion with input.result & output.success=true
	insert("m-opening", `{
		"role": "assistant",
		"parts": [
			{"type": "text", "text": "Let me check that first."},
			{"type": "tool-Read", "input": {"path": "README.md"}, "output": "ok"},
			{"type": "tool-AttemptCompletion", "input": {"result": "Here is the complete final answer."}, "output": {"success": true}}
		]
	}`)

	// Case 2: no plain text part at all + AttemptCompletion with input.result
	insert("m-only-ac", `{
		"role": "assistant",
		"parts": [
			{"type": "tool-Read", "input": {"path": "README.md"}, "output": "ok"},
			{"type": "tool-AttemptCompletion", "input": {"result": "Final answer without opening text."}, "output": {"success": true}}
		]
	}`)

	// Case 3: AttemptCompletion with output.result takes precedence over input.result
	insert("m-out-ac", `{
		"role": "assistant",
		"parts": [
			{"type": "tool-AttemptCompletion", "input": {"result": "from input"}, "output": {"result": "from output"}}
		]
	}`)

	// Case 4: plain assistant text without AttemptCompletion
	insert("m-plain", `{
		"role": "assistant",
		"parts": [
			{"type": "text", "text": "Plain reply."}
		]
	}`)

	h := &serverBotHost{s: &Server{db: db}}
	ctx := context.Background()

	cases := []struct {
		id   string
		want string
	}{
		{"m-opening", "Here is the complete final answer."},
		{"m-only-ac", "Final answer without opening text."},
		{"m-out-ac", "from output"},
		{"m-plain", "Plain reply."},
	}
	for _, tc := range cases {
		if got := h.MessageText(ctx, tc.id); got != tc.want {
			t.Errorf("MessageText(%q) = %q, want %q", tc.id, got, tc.want)
		}
	}
}
