// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package supabase

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maximilien/weave-cli/src/pkg/llm"
	"github.com/maximilien/weave-cli/src/pkg/vectordb"
)

func TestSemanticEmbeddingProtocol(t *testing.T) {
	for _, mode := range []string{"success", "failure", "mismatch"} {
		t.Run(mode, func(t *testing.T) {
			a, state := newSupabaseSQLFixture(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct{ Input string }
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				if body.Input != "guide" {
					t.Errorf("input=%s", body.Input)
				}
				v := []float64{.25, .5, .75}
				if mode == "mismatch" {
					v = v[:1]
				}
				data := []interface{}{map[string]interface{}{"embedding": v, "index": 0}}
				if mode == "failure" {
					data = nil
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": data})
			}))
			defer server.Close()
			t.Setenv("OPENAI_BASE_URL", server.URL+"/v1")
			var err error
			a.llmClient, err = llm.NewOpenAIClientWithHTTP("fixture", server.Client())
			if err != nil {
				t.Fatal(err)
			}
			results, err := a.SearchSemantic(context.Background(), "docs", "guide", &vectordb.QueryOptions{TopK: 2})
			if mode == "mismatch" {
				if err == nil || !strings.Contains(err.Error(), "dimension mismatch") {
					t.Fatalf("error=%v", err)
				}
				return
			}
			if err != nil || len(results) != 1 || results[0].Document.ID != "doc-1" {
				t.Fatalf("results=%v error=%v", results, err)
			}
			if mode == "success" {
				found := false
				for _, q := range state.queries {
					if strings.Contains(q, "0.25") {
						found = true
					}
				}
				if !found {
					t.Fatal("vector missing from query")
				}
			}
		})
	}
}
func TestAdapterUnavailableDatabaseFallback(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	a, err := NewAdapter(&vectordb.Config{Type: vectordb.VectorDBTypeSupabaseLocal, DatabaseURL: "postgresql://fixture:fixture@127.0.0.1:1/fixture?sslmode=disable&connect_timeout=1"})
	if err != nil {
		t.Fatal(err)
	}
	if a.db != nil {
		t.Fatal("unexpected database connection")
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
}
