// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

func TestGlobalConfigurationCreation(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("HOME", root)
	oldEnv, oldYAML, oldGlobal := createEnv, createConfigYAML, createGlobal
	defer func() { createEnv, createConfigYAML, createGlobal = oldEnv, oldYAML, oldGlobal }()
	createEnv, createConfigYAML, createGlobal = false, true, true
	if err := os.WriteFile("config.yaml.example", []byte("fixture: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	withConfigStdin(t, "y\n", func() { runConfigCreate(&cobra.Command{}, nil) })
	target := filepath.Join(root, ".weave-cli", "config.yaml")
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "fixture: true\n" {
		t.Fatalf("config=%s error=%v", data, err)
	}
	withConfigStdin(t, "no\n", func() { runConfigCreate(&cobra.Command{}, nil) })
	createEnv, createConfigYAML = true, false
	if err := os.WriteFile(filepath.Join(root, ".weave-cli", ".env"), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	withConfigStdin(t, "no\n", func() { runConfigCreate(&cobra.Command{}, nil) })
	for _, name := range []string{"config.yaml", ".env"} {
		withConfigStdin(t, "", func() {
			var err error
			if name == "config.yaml" {
				err = createConfigYAMLFileInDir(filepath.Join(root, ".weave-cli"))
			} else {
				err = createEnvFileInDir(filepath.Join(root, ".weave-cli"))
			}
			if err == nil {
				t.Fatal("expected input error")
			}
		})
	}
}
