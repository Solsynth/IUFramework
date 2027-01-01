package terminal

import "testing"

func TestCommandTracker(t *testing.T) {
	cases := []struct {
		name, input, want string
	}{
		{"simple", "ls -la\r", "ls -la"},
		{"newline", "echo hi\n", "echo hi"},
		{"trimmed", "  pwd  \r", "pwd"},
		{"empty", "\r", ""},
		{"backspace", "lss\x7f -l\r", "ls -l"},
		{"ctrl-u", "rm -rf /tmp\x15ls\r", "ls"},
		{"ctrl-c discards", "sleep 10\x03\r", ""},
		{"arrows ignored", "git status\x1b[D\x1b[A\r", "git status"},
		{"unicode", "echo 你好\r", "echo 你好"},
		{"escape only", "\x1b", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var tr commandTracker
			if got := tr.feed([]byte(tc.input)); got != tc.want {
				t.Fatalf("feed(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
