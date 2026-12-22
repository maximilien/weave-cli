// SPDX-License-Identifier: MIT
package schema

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maximilien/weave-cli/src/pkg/agents"
	"github.com/maximilien/weave-cli/src/pkg/config"
)

func TestApplyWeaviateCreateOnlyAndConfirmation(t *testing.T) {
	for _, mode := range []string{"create", "decline", "exists", "preflight failure", "create failure", "canceled"} {
		t.Run(mode, func(t *testing.T) {
			writes := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer fixture" {
					t.Error("missing auth")
				}
				if r.Method == http.MethodGet {
					if r.URL.Path != "/v1/schema/Docs" {
						t.Error(r.URL.Path)
					}
					if mode == "exists" {
						w.WriteHeader(200)
					} else if mode == "preflight failure" {
						w.WriteHeader(503)
					} else {
						w.WriteHeader(404)
					}
					return
				}
				writes++
				if r.Method != "POST" || r.URL.Path != "/v1/schema" {
					t.Error("unexpected request")
				}
				var body map[string]interface{}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				if body["class"] != "Docs" || body["vectorizer"] != "none" {
					t.Errorf("payload=%v", body)
				}
				if mode == "create failure" {
					w.WriteHeader(500)
				} else {
					w.WriteHeader(201)
				}
			}))
			defer server.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "canceled" {
				cancel()
			}
			input := "Docs\n"
			if mode == "decline" {
				input = "no\n"
			}
			schema := agents.SchemaConfig{CollectionName: "Docs", VectorDimensions: 384, SimilarityMetric: "cosine", Fields: []agents.FieldConfig{{Name: "content", Type: "text", Indexed: true, Filterable: true}}}
			var preview bytes.Buffer
			err := applyWeaviateSuggestion(ctx, &config.VectorDBConfig{Name: "fixture", URL: server.URL, APIKey: "fixture"}, schema, strings.NewReader(input), &preview)
			if (err == nil) != (mode == "create") {
				t.Fatalf("mode=%s error=%v", mode, err)
			}
			expected := 0
			if mode == "create" || mode == "create failure" {
				expected = 1
			}
			if writes != expected {
				t.Fatalf("writes=%d", writes)
			}
			if mode == "create" && !strings.Contains(preview.String(), "Type Docs to confirm") {
				t.Fatal("missing preview")
			}
		})
	}
}
func TestApplyRejectsUnsupportedSchemaAndAmbiguousTarget(t *testing.T) {
	schema := agents.SchemaConfig{CollectionName: "Docs", VectorDimensions: 384, SimilarityMetric: "cosine", Fields: []agents.FieldConfig{{Name: "title", Type: "text", Required: true}}}
	if _, err := mapWeaviateSuggestion(schema); err == nil {
		t.Fatal("required constraint ignored")
	}
	oldDB, oldConfig := applyDatabase, applyConfig
	defer func() { applyDatabase, applyConfig = oldDB, oldConfig }()
	applyConfig = filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(applyConfig, []byte("databases:\n  default: prod-cloud\n  vector_databases:\n    - name: prod-cloud\n      type: weaviate-cloud\n      url: https://fixture.example\n"), 0600); err != nil {
		t.Fatal(err)
	}
	applyDatabase = "prod"
	if _, err := loadApplyDatabase(); err == nil {
		t.Fatal("shortcut accepted")
	}
	applyDatabase = "prod-cloud"
	if _, err := loadApplyDatabase(); err != nil {
		t.Fatal(err)
	}
}
