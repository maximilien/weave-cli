// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package stack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	stackpkg "github.com/maximilien/weave-cli/src/pkg/stack"
)

func TestPortForwardServiceRouting(t *testing.T) {
	for _, service := range []string{"milvus", "vectordb", "vector-db", "dashboard", "ui", "web", "redis"} {
		for _, exit := range []string{"0", "1", "130"} {
			t.Run(service+exit, func(t *testing.T) {
				root := t.TempDir()
				t.Chdir(root)
				t.Setenv("HOME", root)
				t.Setenv("PATH", root)
				cfg := generateQuickstartTemplate("kind")
				cfg.Name = "fixture"
				if err := stackpkg.SaveStackConfig(cfg, ""); err != nil {
					t.Fatal(err)
				}
				if err := stackpkg.SaveClusterInfo(&stackpkg.ClusterInfo{Name: "fixture", Context: "fixture-context"}); err != nil {
					t.Fatal(err)
				}
				log := filepath.Join(root, "args")
				t.Setenv("FIXTURE_ARGS", log)
				script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$FIXTURE_ARGS\"\nexit " + exit + "\n"
				if err := os.WriteFile(filepath.Join(root, "kubectl"), []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
				err := runPortForward(nil, []string{service, "8123:9000"})
				if (err != nil) != (exit == "1") {
					t.Fatalf("exit=%s error=%v", exit, err)
				}
				data, err := os.ReadFile(log)
				if err != nil {
					t.Fatal(err)
				}
				target := service
				if service == "vectordb" || service == "vector-db" {
					target = "milvus"
				}
				if service == "ui" || service == "web" {
					target = "dashboard"
				}
				for _, want := range []string{"port-forward", "svc/fixture-weave-stack-" + target, "8123:9000", "--context", "fixture-context"} {
					if !strings.Contains(string(data), want) {
						t.Fatalf("missing %q: %s", want, data)
					}
				}
			})
		}
	}
}
