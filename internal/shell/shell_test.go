package shell

import (
	"strings"
	"testing"
)

func TestInitZshUsesAliasAndFc(t *testing.T) {
	out, err := Init("zsh", "fk")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(out, "fk()") || !strings.Contains(out, "fc -ln -1") {
		t.Fatalf("zsh shim wrong:\n%s", out)
	}
	if strings.Contains(out, "{{") {
		t.Fatalf("template not rendered:\n%s", out)
	}
}

func TestInitFishAndBash(t *testing.T) {
	b, _ := Init("bash", "oops")
	if !strings.Contains(b, "oops()") || !strings.Contains(b, "history -s") {
		t.Fatalf("bash shim wrong:\n%s", b)
	}
	f, _ := Init("fish", "oops")
	if !strings.Contains(f, "function oops") || !strings.Contains(f, "$history[1]") {
		t.Fatalf("fish shim wrong:\n%s", f)
	}
}

func TestInitUnsupported(t *testing.T) {
	if _, err := Init("powershell", "fk"); err == nil {
		t.Fatal("expected error for unsupported shell")
	}
}
