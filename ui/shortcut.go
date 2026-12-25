package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
)

// combo is a key and the modifiers held with it.
type combo struct {
	key                         string
	ctrl, meta, alt, shift, mod bool
}

// lowerASCII lowers the letters A to Z, which is all the name of a key
// needs, without the tables of the other alphabets.
func lowerASCII(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 'A' && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

// parseCombo reads keys such as "mod+k", "ctrl+shift+p" or "f2".
func parseCombo(keys string) combo {
	var c combo
	keys = lowerASCII(keys)
	for start := 0; start <= len(keys); {
		end := start
		// A "+" right at the start of a part is the key itself, as in "ctrl++".
		for end < len(keys) && (keys[end] != '+' || end == start) {
			end++
		}
		switch part := keys[start:end]; part {
		case "ctrl", "control":
			c.ctrl = true
		case "meta", "cmd", "command":
			c.meta = true
		case "alt", "option":
			c.alt = true
		case "shift":
			c.shift = true
		case "mod":
			c.mod = true
		case "esc":
			c.key = "escape"
		default:
			c.key = part
		}
		start = end + 1
	}
	return c
}

// plainKey reports whether the key is a letter or a digit, for which Shift
// is a modifier of its own and not part of what the key writes.
func plainKey(key string) bool {
	return len(key) == 1 && (key[0] >= 'a' && key[0] <= 'z' || key[0] >= '0' && key[0] <= '9')
}

// functionKey reports whether the key is F1 to F12.
func functionKey(key string) bool {
	return len(key) > 1 && key[0] == 'f' && key[1] >= '0' && key[1] <= '9'
}

// match reports whether a key event is the combination.
func (c combo) match(e dom.Event) bool {
	key := lowerASCII(e.Key())
	if key == " " {
		key = "space"
	}
	if key != c.key {
		return false
	}
	ctrl, meta := c.ctrl, c.meta
	if c.mod {
		if dom.Apple() {
			meta = true
		} else {
			ctrl = true
		}
	}
	if e.CtrlKey() != ctrl || e.MetaKey() != meta || e.AltKey() != c.alt {
		return false
	}
	// A key that only Shift writes, such as "?", says nothing of Shift.
	if e.ShiftKey() != c.shift && (c.shift || len(c.key) > 1 || plainKey(c.key)) {
		return false
	}
	// What is typed in a field is text, not a shortcut.
	return ctrl || meta || functionKey(c.key) || !e.Editable()
}

type shortcutEl struct {
	combo combo
	fn    func()
}

// Shortcut returns a component that shows nothing and, while it is
// mounted, calls fn when the keys are pressed anywhere in the page.
//
// keys are the modifiers and a key joined by "+", in any case: "mod+k",
// "ctrl+shift+p", "alt+n", "f2", "?". The key is what KeyboardEvent.key
// reports ("escape", "enter", "arrowup", "space"), and "mod" is Command on
// Apple devices and Ctrl on the others. A shortcut without Ctrl or Command
// is not heard while the user types in a field, except for F1 to F12.
//
// The browser's own action for the keys is canceled; some combinations,
// such as the one that closes a tab, never reach the page.
func Shortcut(keys string, fn func()) Component { return &shortcutEl{parseCombo(keys), fn} }

// Mount implements Component.
//
//go:noinline
func (s *shortcutEl) Mount(ctx *core.Context) dom.Node {
	ctx.OnCleanup(dom.Root().On("keydown", func(e dom.Event) {
		if s.combo.match(e) {
			e.PreventDefault()
			s.fn()
		}
	}))
	return dom.Comment("shortcut")
}

// ShortcutLabel returns keys as the user reads them on this device:
// "mod+shift+k" is "⇧⌘K" on Apple devices and "Ctrl+Shift+K" on the others.
// Use it for the text of MenuItemKeys, a Command or a tooltip.
func ShortcutLabel(keys string) string {
	c := parseCombo(keys)
	apple := dom.Apple()
	if c.mod {
		if apple {
			c.meta = true
		} else {
			c.ctrl = true
		}
	}
	key := c.key
	switch {
	case len(key) == 1 && key[0] >= 'a' && key[0] <= 'z':
		key = string(key[0] - ('a' - 'A'))
	case len(key) > 1:
		key = string(key[0]-('a'-'A')) + key[1:]
	}
	names := [4]string{"Ctrl+", "Alt+", "Shift+", "Meta+"}
	if apple {
		names = [4]string{"⌃", "⌥", "⇧", "⌘"}
	}
	out := ""
	for i, on := range [4]bool{c.ctrl, c.alt, c.shift, c.meta} {
		if on {
			out += names[i]
		}
	}
	return out + key
}
