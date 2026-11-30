// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFishCompletionGeneration(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0700); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(bin, "weave")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf 'complete -c weave\\n'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	old := updateCompletion
	updateCompletion = true
	defer func() { updateCompletion = old }()
	path := filepath.Join(root, "fish", "weave.fish")
	setup := &ShellSetup{ConfigFile: path}
	if err := performSetup(setup); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "complete -c weave\n" {
		t.Fatalf("completion=%q error=%v", data, err)
	}
	if err = os.WriteFile(script, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = performSetup(setup); err == nil {
		t.Fatal("expected generation error")
	}
}

func TestFishCompletionFilesystemFailures(t *testing.T) {
	root := t.TempDir()
	blocker := filepath.Join(root, "blocked")
	if err := os.WriteFile(blocker, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := performSetup(&ShellSetup{ConfigFile: filepath.Join(blocker, "weave.fish")}); err == nil {
		t.Fatal("expected directory creation error")
	}
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "weave"), []byte("#!/bin/sh\nprintf fixture\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	target := filepath.Join(root, "weave.fish")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := performSetup(&ShellSetup{ConfigFile: target}); err == nil {
		t.Fatal("expected completion write error")
	}
	if err := performSetup(&ShellSetup{ConfigFile: root}); err == nil {
		t.Fatal("expected config read error")
	}
	if err := performSetup(&ShellSetup{ConfigFile: filepath.Join(root, "missing", "bashrc")}); err == nil {
		t.Fatal("expected config open error")
	}
}
