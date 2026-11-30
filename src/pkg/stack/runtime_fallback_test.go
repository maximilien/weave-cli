// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package stack

import (
	"os"
	"path/filepath"
	"testing"
)

func TestContainerRuntimeDockerFallback(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", root)
	if err := os.WriteFile(filepath.Join(root, "docker"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	got, err := DetectContainerRuntime()
	if err != nil || got != RuntimeDocker {
		t.Fatalf("runtime=%s error=%v", got, err)
	}
	if err := os.Rename(filepath.Join(root, "docker"), filepath.Join(root, "disabled")); err != nil {
		t.Fatal(err)
	}
	got, err = DetectContainerRuntime()
	if err == nil || got != RuntimeNone {
		t.Fatalf("missing runtime=%s error=%v", got, err)
	}
}
