package config

import (
	"os"
	"path/filepath"
	"testing"
)

func useConfigDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	return filepath.Join(root, "ws")
}

func TestDeleteStaysInsideConfigDir(t *testing.T) {
	dir := useConfigDir(t)
	root := t.TempDir()
	outside := filepath.Join(root, "keep")
	if err := os.WriteFile(outside, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Save(&Project{Name: "sample", Root: root}); err != nil {
		t.Fatal(err)
	}
	logs, _ := LogDir()
	run, _ := RunDir()
	if err := os.MkdirAll(logs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(run, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(logs, "sample-app.log"), filepath.Join(run, "sample.pid")} {
		if err := os.WriteFile(path, []byte("owned"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"../x", "bad/name"} {
		if err := Delete(name); err == nil {
			t.Errorf("Delete(%q) unexpectedly succeeded", name)
		}
	}
	if err := Delete("sample"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("project file changed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sample.yaml")); !os.IsNotExist(err) {
		t.Fatalf("config remains: %v", err)
	}
	for _, path := range []string{filepath.Join(logs, "sample-app.log"), filepath.Join(run, "sample.pid")} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("workspace file remains %s: %v", path, err)
		}
	}
}

func TestRenameRefusesExistingTarget(t *testing.T) {
	root := t.TempDir()
	useConfigDir(t)
	for _, name := range []string{"old", "new"} {
		if _, err := Save(&Project{Name: name, Root: root}); err != nil {
			t.Fatal(err)
		}
	}
	if err := Rename("old", "new"); err == nil {
		t.Fatal("Rename unexpectedly replaced an existing target")
	}
	if err := Rename("../old", "safe"); err == nil {
		t.Fatal("Rename accepted an unsafe old name")
	}
	if err := Rename("old", "bad/name"); err == nil {
		t.Fatal("Rename accepted an unsafe new name")
	}
}
