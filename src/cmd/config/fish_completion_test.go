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
