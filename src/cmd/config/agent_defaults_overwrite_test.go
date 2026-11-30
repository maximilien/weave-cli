// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgentDefaultsOverwrite(t *testing.T) {
	for _, answer := range []string{"yes\n", "no\n", ""} {
		t.Run(answer, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "agents.yaml")
			if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
				t.Fatal(err)
			}
			input, err := os.CreateTemp(root, "stdin")
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			if _, err = input.WriteString(answer); err != nil {
				t.Fatal(err)
			}
			if _, err = input.Seek(0, 0); err != nil {
				t.Fatal(err)
			}
			previous := os.Stdin
			os.Stdin = input
			defer func() { os.Stdin = previous }()
			err = createDefaultAgentsFile(path)
			if answer == "" {
				if err == nil {
					t.Fatal("expected input error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if answer == "no\n" && string(data) != "original" {
				t.Fatalf("file changed: %s", data)
			}
			if answer == "yes\n" && !strings.Contains(string(data), "schema_agent:") {
				t.Fatalf("defaults missing: %s", data)
			}
		})
	}
}

func TestAgentDefaultsMissingParent(t *testing.T) {
	if err := createDefaultAgentsFile(filepath.Join(t.TempDir(), "missing", "agents.yaml")); err == nil {
		t.Fatal("expected file write error")
	}
}
