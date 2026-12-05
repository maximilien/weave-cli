// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package milvus

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/maximilien/weave-cli/src/pkg/vectordb"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

func TestLocalEmbeddingDocumentWrites(t *testing.T) {
	for _, batch := range []bool{false, true} {
		for _, mode := range []string{"success", "generation failure", "provider failure"} {
			t.Run(mode+map[bool]string{false: "single", true: "batch"}[batch], func(t *testing.T) {
				root := t.TempDir()
				t.Setenv("PATH", root)
				t.Setenv("HOME", root)
				vector := make([]float64, 384)
				vector[0] = .25
				data, _ := json.Marshal([][]float64{vector})
				script := "#!/bin/sh\nprintf '%s' '" + string(data) + "'\n"
				if mode == "generation failure" {
					script = "#!/bin/sh\nif [ \"$#\" -eq 2 ]; then exit 0; fi\nexit 1\n"
				}
				if err := os.WriteFile(filepath.Join(root, "python3"), []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
				model := "sentence-transformers/all-MiniLM-L6-v2"
				if mode == "provider failure" {
					model = "unsupported-provider"
				}
				f := &milvusFixture{described: fixtureCollection("docs", model, 384)}
				a := newMilvusAdapter(f)
				doc := &vectordb.Document{ID: "fixture", Text: "guide", Metadata: map[string]interface{}{"kind": "technical"}}
				var err error
				if batch {
					err = a.CreateDocuments(context.Background(), "docs", []*vectordb.Document{doc})
				} else {
					err = a.CreateDocument(context.Background(), "docs", doc)
				}
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, col := range f.insertedColumns {
					if col.Name() == FieldEmbedding {
						v := col.(*entity.ColumnFloatVector).Data()
						if len(v) != 1 || len(v[0]) == 0 {
							t.Fatalf("vectors=%v", v)
						}
						want := float32(0)
						if mode == "success" {
							want = .25
						}
						if v[0][0] != want {
							t.Fatalf("first vector value=%v want=%v", v[0][0], want)
						}
						found = true
					}
				}
				if !found {
					t.Fatal("missing embedding column")
				}
			})
		}
	}
}
