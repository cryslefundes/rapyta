package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	version = "0.1.0"
	built = "Wed Dec 19 18:13:34 2025"

	buf := new(bytes.Buffer)
	versionCmd.SetOut(buf)

	if err := versionCmd.RunE(versionCmd, []string{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()

	expected := []string{
		"Version:          0.1.0",
		"Built:            Wed Dec 19 18:13:34 2025",
		"OS/Arch:          ",
	}

	for _, e := range expected {
		if !strings.Contains(out, e) {
			t.Errorf("expected output to contain %q, got:\n%s", e, out)
		}
	}
}
