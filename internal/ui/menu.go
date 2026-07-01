// Package ui renders the interactive candidate menu on /dev/tty and returns
// the chosen command. Pure logic (key decoding, cursor model) is separated
// from the raw-terminal driver so it can be unit-tested.
package ui

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

type Key int

const (
	KeyNone Key = iota
	KeyUp
	KeyDown
	KeyEnter
	KeyConfirmYes
	KeyAbort
)

func DecodeKey(b []byte) Key {
	switch {
	case len(b) == 1 && (b[0] == '\r' || b[0] == '\n'):
		return KeyEnter
	case len(b) == 1 && b[0] == 3:
		return KeyAbort
	case len(b) == 1 && (b[0] == 'y' || b[0] == 'Y'):
		return KeyConfirmYes
	case len(b) == 3 && b[0] == 0x1b && b[1] == '[' && b[2] == 'A':
		return KeyUp
	case len(b) == 3 && b[0] == 0x1b && b[1] == '[' && b[2] == 'B':
		return KeyDown
	default:
		return KeyNone
	}
}

type model struct {
	cands  []string
	cursor int
}

func (m *model) apply(k Key) (int, bool) {
	switch k {
	case KeyUp:
		if m.cursor > 0 {
			m.cursor--
		}
	case KeyDown:
		if m.cursor < len(m.cands)-1 {
			m.cursor++
		}
	case KeyEnter, KeyConfirmYes:
		return m.cursor, true
	case KeyAbort:
		return -1, true
	}
	return -1, false
}

// Select drives the menu on /dev/tty. Returns (chosenCommand, accepted).
func Select(cands []string, needConfirm func(string) bool) (string, bool) {
	if len(cands) == 0 {
		return "", false
	}
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", false
	}
	defer tty.Close()

	state, err := term.MakeRaw(int(tty.Fd()))
	if err != nil {
		return "", false
	}
	defer term.Restore(int(tty.Fd()), state)

	m := &model{cands: cands}
	buf := make([]byte, 8)
	for {
		render(tty, m)
		n, err := tty.Read(buf)
		if err != nil || n == 0 {
			return "", false
		}
		key := DecodeKey(buf[:n])
		chosen, done := m.apply(key)
		if !done {
			continue
		}
		clearLines(tty, len(m.cands)+1)
		if chosen < 0 {
			return "", false
		}
		cmd := m.cands[chosen]
		if key == KeyEnter && needConfirm != nil && needConfirm(cmd) {
			if !confirm(tty, cmd) {
				return "", false
			}
		}
		return cmd, true
	}
}

func render(tty *os.File, m *model) {
	clearLines(tty, len(m.cands)+1)
	fmt.Fprint(tty, "  Did you mean:  [Enter=run  ↑/↓=cycle  ^C=abort]\r\n")
	for i, c := range m.cands {
		marker := "  "
		if i == m.cursor {
			marker = "❯ "
		}
		fmt.Fprintf(tty, "%s%s\r\n", marker, c)
	}
}

func clearLines(tty *os.File, lines int) {
	for i := 0; i < lines; i++ {
		fmt.Fprint(tty, "\r\033[K\033[1A")
	}
	fmt.Fprint(tty, "\r\033[K")
}

func confirm(tty *os.File, cmd string) bool {
	fmt.Fprintf(tty, "  dangerous: run %q? [y/N] ", cmd)
	buf := make([]byte, 4)
	n, err := tty.Read(buf)
	if err != nil || n == 0 {
		return false
	}
	return DecodeKey(buf[:n]) == KeyConfirmYes
}
