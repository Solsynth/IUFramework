package terminal

import (
	"strings"
	"unicode/utf8"
)

// commandTracker builds the line a user types so Options.OnCommand can
// report what was submitted with Enter. It understands backspace, Ctrl+U and
// Ctrl+C, ignores cursor keys and other escape sequences, and ignores
// control characters that do not edit the line.
type commandTracker struct {
	line []rune
	// esc is the escape sequence state: 0 none, 1 after ESC, 2 in CSI
	// (ESC [), 3 in SS3 (ESC O).
	esc uint8
}

// feed adds user input bytes and returns the submitted command, or "" when
// the input did not submit one.
func (c *commandTracker) feed(data []byte) string {
	var completed string
	for len(data) > 0 {
		if c.esc != 0 {
			b := data[0]
			data = data[1:]
			switch c.esc {
			case 1:
				switch b {
				case '[':
					c.esc = 2
				case 'O':
					c.esc = 3
				default:
					c.esc = 0
				}
			case 2:
				if b >= 0x40 && b <= 0x7e {
					c.esc = 0
				}
			case 3:
				c.esc = 0
			}
			continue
		}
		b := data[0]
		if b == 0x1b {
			c.esc = 1
			data = data[1:]
			continue
		}
		if b < 0x20 || b == 0x7f {
			data = data[1:]
			switch b {
			case '\r', '\n':
				if cmd := strings.TrimSpace(string(c.line)); cmd != "" {
					completed = cmd
				}
				c.line = c.line[:0]
			case 0x7f, 0x08: // Backspace
				if len(c.line) > 0 {
					c.line = c.line[:len(c.line)-1]
				}
			case 0x15, 0x03: // Ctrl+U, Ctrl+C
				c.line = c.line[:0]
			}
			continue
		}
		if b < 0x80 {
			c.line = append(c.line, rune(b))
			data = data[1:]
			continue
		}
		r, size := utf8.DecodeRune(data)
		if r == utf8.RuneError && size == 1 {
			data = data[1:]
			continue
		}
		c.line = append(c.line, r)
		data = data[size:]
	}
	return completed
}

// noteCommand feeds bytes typed by the user and reports a submitted command.
// t.mu is held by the caller; the callback runs after the lock is released by
// the caller (see encodeKey and sendText).
func (t *Terminal) noteCommandLocked(data []byte) string {
	if t.opts.OnCommand == nil {
		return ""
	}
	return t.cmd.feed(data)
}

func (t *Terminal) noteCommandText(text string) {
	t.mu.Lock()
	command := t.noteCommandLocked([]byte(text))
	t.mu.Unlock()
	if command != "" {
		t.opts.OnCommand(command)
	}
}
