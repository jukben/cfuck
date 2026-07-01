package safety

import "testing"

func TestMatcher(t *testing.T) {
	m, err := New([]string{`\brm\b`, `\bgit\s+push\b`}, []string{`\brm\b`})
	if err != nil {
		t.Fatalf("New err = %v", err)
	}
	cases := []struct {
		cmd        string
		skip, conf bool
	}{
		{"rm -rf /tmp/x", true, true},
		{"git push origin main", true, false},
		{"ls -la", false, false},
	}
	for _, c := range cases {
		if got := m.ShouldSkipRerun(c.cmd); got != c.skip {
			t.Errorf("ShouldSkipRerun(%q) = %v, want %v", c.cmd, got, c.skip)
		}
		if got := m.NeedsConfirm(c.cmd); got != c.conf {
			t.Errorf("NeedsConfirm(%q) = %v, want %v", c.cmd, got, c.conf)
		}
	}
}

func TestNewRejectsBadRegex(t *testing.T) {
	if _, err := New([]string{"("}, nil); err == nil {
		t.Fatal("expected error for invalid regex")
	}
}
