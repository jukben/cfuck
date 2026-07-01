package ui

import "testing"

func TestDecodeKey(t *testing.T) {
	cases := []struct {
		in   []byte
		want Key
	}{
		{[]byte{'\r'}, KeyEnter},
		{[]byte{'\n'}, KeyEnter},
		{[]byte{3}, KeyAbort},
		{[]byte{'y'}, KeyConfirmYes},
		{[]byte{0x1b, '[', 'A'}, KeyUp},
		{[]byte{0x1b, '[', 'B'}, KeyDown},
		{[]byte{'z'}, KeyNone},
	}
	for _, c := range cases {
		if got := DecodeKey(c.in); got != c.want {
			t.Errorf("DecodeKey(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestModelApply(t *testing.T) {
	m := &model{cands: []string{"a", "b", "c"}}
	if _, done := m.apply(KeyDown); done || m.cursor != 1 {
		t.Fatalf("down: cursor=%d done=%v", m.cursor, done)
	}
	if _, done := m.apply(KeyUp); done || m.cursor != 0 {
		t.Fatalf("up: cursor=%d", m.cursor)
	}
	m.apply(KeyUp) // clamp at 0
	if m.cursor != 0 {
		t.Fatalf("cursor should clamp at 0, got %d", m.cursor)
	}
	if chosen, done := m.apply(KeyEnter); !done || chosen != 0 {
		t.Fatalf("enter: chosen=%d done=%v", chosen, done)
	}
	if chosen, done := m.apply(KeyAbort); !done || chosen != -1 {
		t.Fatalf("abort: chosen=%d done=%v", chosen, done)
	}
}
