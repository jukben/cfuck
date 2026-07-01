package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaults(t *testing.T) {
	d := Defaults()
	if d.Model != "haiku" || d.Alias != "fk" || d.MaxCandidates != 3 || d.TimeoutSeconds != 20 {
		t.Fatalf("unexpected defaults: %+v", d)
	}
	if len(d.DenyPatterns) == 0 {
		t.Fatal("expected built-in deny patterns")
	}
}

func TestLoadFromMissingReturnsDefaults(t *testing.T) {
	c, err := LoadFrom(filepath.Join(t.TempDir(), "nope.toml"))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if c.Alias != "fk" {
		t.Fatalf("alias = %q, want fk", c.Alias)
	}
}

func TestLoadFromOverlaysValues(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.toml")
	os.WriteFile(p, []byte("alias = \"oops\"\nmax_candidates = 5\n"), 0o644)
	c, err := LoadFrom(p)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if c.Alias != "oops" || c.MaxCandidates != 5 {
		t.Fatalf("overlay failed: %+v", c)
	}
	if c.Model != "haiku" { // untouched key keeps default
		t.Fatalf("model = %q, want haiku", c.Model)
	}
}
