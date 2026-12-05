// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package agents

import (
	"os"
	"path/filepath"
	"testing"

	pkgagents "github.com/maximilien/weave-cli/src/pkg/agents"
	"github.com/spf13/cobra"
)

func TestAgentCommandExecutionLifecycle(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("HOME", root)
	t.Setenv("EDITOR", "true")
	dir := filepath.Join(root, "configs", "agents")
	run := func(cmd *cobra.Command, args ...string) {
		t.Helper()
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
	}
	run(NewCreateCommand(), "fixture", "--type", "qa", "--output", dir)
	path := filepath.Join(dir, "fixture.yaml")
	cfg, err := pkgagents.LoadCustomAgentConfig(path)
	if err != nil || cfg.Name != "fixture" {
		t.Fatalf("config=%v error=%v", cfg, err)
	}
	run(NewListCommand())
	run(NewShowCommand(), "fixture", "--output", "json")
	run(NewValidateCommand(), path)
	run(NewCopyCommand(), "fixture", "copy", "--output", dir)
	run(NewEditCommand(), "copy")
	run(NewDeleteCommand(), "copy", "--force")
	if _, err := os.Stat(filepath.Join(dir, "copy.yaml")); !os.IsNotExist(err) {
		t.Fatalf("copy remains: %v", err)
	}
}
