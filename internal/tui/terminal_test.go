package tui

import "testing"

func TestDecodeKey(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
		want string
	}{
		// Cursor keys in normal mode: CSI (ESC [ x)
		{"csi up", []byte{0x1b, '[', 'A'}, "up"},
		{"csi down", []byte{0x1b, '[', 'B'}, "down"},
		{"csi right", []byte{0x1b, '[', 'C'}, "right"},
		{"csi left", []byte{0x1b, '[', 'D'}, "left"},

		// Cursor keys in application mode (DECCKM): SS3 (ESC O x).
		// These are the exact bytes iTerm2 sends under zsh/zle — before the
		// fix they fell through to "esc" and quit the app.
		{"ss3 up", []byte{0x1b, 'O', 'A'}, "up"},
		{"ss3 down", []byte{0x1b, 'O', 'B'}, "down"},
		{"ss3 right", []byte{0x1b, 'O', 'C'}, "right"},
		{"ss3 left", []byte{0x1b, 'O', 'D'}, "left"},

		{"shift+tab", []byte{0x1b, '[', 'Z'}, "shift+tab"},
		{"delete", []byte{0x1b, '[', '3', '~'}, "delete"},

		// Single-byte controls
		{"enter", []byte{0x0d}, "enter"},
		{"tab", []byte{0x09}, "tab"},
		{"esc alone", []byte{0x1b}, "esc"},
		{"ctrl+c", []byte{0x03}, "ctrl+c"},
		{"backspace del", []byte{0x7f}, "backspace"},
		{"printable", []byte{'a'}, "a"},

		{"empty", []byte{}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := decodeKey(tt.in); got != tt.want {
				t.Errorf("decodeKey(% x) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
