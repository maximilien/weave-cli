// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package stack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	stackpkg "github.com/maximilien/weave-cli/src/pkg/stack"
	"github.com/maximilien/weave-cli/src/pkg/vectordb"
	"github.com/maximilien/weave-cli/src/pkg/vectordb/milvus"
)

type ingestionFixtureFactory struct {
	vectordb.ClientFactory
	created int
}

func (*ingestionFixtureFactory) ValidateConfig(*vectordb.Config) error { return nil }
func (f *ingestionFixtureFactory) CreateClient(*vectordb.Config) (vectordb.VectorDBClient, error) {
	f.created++
	return nil, nil
}
func TestIngestionEmptySourcesReportFailures(t *testing.T) {
	for _, all := range []bool{false, true} {
		t.Run(map[bool]string{false: "single", true: "all"}[all], func(t *testing.T) {
			root := t.TempDir()
			t.Chdir(root)
			t.Setenv("HOME", root)
			t.Setenv("PATH", root)
			t.Setenv("OPENAI_API_KEY", "fixture")
			if err := os.WriteFile(filepath.Join(root, "kubectl"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
				t.Fatal(err)
			}
			source := filepath.Join(root, "empty")
			if err := os.Mkdir(source, 0700); err != nil {
				t.Fatal(err)
			}
			cfg := generateQuickstartTemplate("kind")
			if err := stackpkg.SaveStackConfig(cfg, ""); err != nil {
				t.Fatal(err)
			}
			if all {
				f, err := os.OpenFile("weave-stack.yaml", os.O_APPEND|os.O_WRONLY, 0600)
				if err != nil {
					t.Fatal(err)
				}
				_, err = f.WriteString("\ningestion:\n  collections:\n    Docs:\n      source: " + source + "\n")
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := stackpkg.SaveClusterInfo(&stackpkg.ClusterInfo{Name: "fixture", Context: "fixture"}); err != nil {
				t.Fatal(err)
			}
			factory := &ingestionFixtureFactory{}
			vectordb.RegisterFactory(vectordb.VectorDBTypeMilvusLocal, factory)
			defer vectordb.RegisterFactory(vectordb.VectorDBTypeMilvusLocal, milvus.NewFactory())
			previous := ingestAll
			ingestAll = all
			defer func() { ingestAll = previous }()
			err := runIngest(nil, []string{"Docs", source})
			want := "no files found"
			if all {
				want = "collections failed to ingest"
			}
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("error=%v want=%s", err, want)
			}
			if factory.created != 1 {
				t.Fatalf("clients=%d", factory.created)
			}
		})
	}
}
