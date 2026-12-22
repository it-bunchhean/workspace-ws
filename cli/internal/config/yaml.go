package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Path returns the config file path for a workspace name.
func Path(name string) (string, error) {
	if err := ValidName(name); err != nil {
		return "", err
	}

	dir, err := Dir()

	if err != nil {
		return "", err
	}

	return filepath.Join(dir, name+".yaml"), nil
}

// Load reads a workspace. The file name is the workspace's identity.
func Load(name string) (*Project, error) {
	path, err := Path(name)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)

	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("workspace %q not found (expected %s)", name, path)
		}
		return nil, err
	}

	var p Project

	if err := yaml.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	p.Name = name
	p.Root = Expand(p.Root)

	return &p, nil
}

// Save writes a workspace and returns the file it wrote.
func Save(p *Project) (string, error) {
	path, err := Path(p.Name)
	if err != nil {
		return "", err
	}
	data, err := yaml.Marshal(p)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, data, 0o644)
}

// List returns the names of all configured workspaces.
func List() ([]string, error) {
	dir, err := Dir()

	if err != nil {
		return nil, err
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))

	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(files))

	for _, f := range files {
		names = append(names, strings.TrimSuffix(filepath.Base(f), ".yaml"))
	}

	return names, nil
}
