package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSanitize(t *testing.T) {
	for input, want := range map[string]string{"my portfolio": "my-portfolio", "...": "workspace", "UPPER_name-1": "UPPER_name-1"} {
		if got := sanitize(input); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDetectNode(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"scripts":{"dev":"vite"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got := detect(dir)
	if got.Cmd != "npm run dev" || got.URL != "http://localhost:5173" {
		t.Fatalf("detect() = %#v", got)
	}
}
