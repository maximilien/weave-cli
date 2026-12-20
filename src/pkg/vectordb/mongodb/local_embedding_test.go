// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package mongodb

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maximilien/weave-cli/src/pkg/vectordb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestLocalSemanticEmbeddingProtocol(t *testing.T) {
	for _, fail := range []bool{false, true} {
		runMongoMock(t, map[bool]string{false: "local success", true: "local failure"}[fail], func(mt *mtest.T, a *Adapter) {
			// This protocol fixture launches Python subprocesses; a one-second
			// database deadline also includes process startup under race/coverage.
			// Timeout behavior is tested separately; allow loaded runners here.
			a.config.Timeout = 30
			root := mt.TempDir()
			mt.Setenv("PATH", root)
			mt.Setenv("HOME", root)
			v := make([]float64, 384)
			v[0] = .25
			data, _ := json.Marshal([][]float64{v})
			script := "#!/bin/sh\nprintf '%s' '" + string(data) + "'\n"
			if fail {
				script = "#!/bin/sh\nif [ \"$#\" -eq 2 ]; then exit 0; fi\nexit 1\n"
			}
			if err := os.WriteFile(filepath.Join(root, "python3"), []byte(script), 0700); err != nil {
				mt.Fatal(err)
			}
			metadata := bson.D{{Key: "vector_dimensions", Value: 384}}
			mt.AddMockResponses(mtest.CreateCursorResponse(0, "weave.docs", mtest.FirstBatch, metadata), mtest.CreateCursorResponse(0, "weave.docs", mtest.FirstBatch, metadata))
			if !fail {
				mt.AddMockResponses(mtest.CreateCursorResponse(0, "weave.docs", mtest.FirstBatch, append(mongoFixtureDocument(), bson.E{Key: "score", Value: .75})))
			}
			results, err := a.SearchSemantic(context.Background(), "docs", "guide", &vectordb.QueryOptions{TopK: 2})
			if fail {
				if err == nil || !strings.Contains(err.Error(), "failed to generate query embedding") {
					mt.Fatalf("error=%v", err)
				}
				return
			}
			if err != nil || len(results) != 1 || results[0].Document.ID != "doc-1" {
				mt.Fatalf("results=%v error=%v", results, err)
			}
		})
	}
}
