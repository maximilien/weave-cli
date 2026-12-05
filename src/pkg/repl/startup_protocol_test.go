// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package repl

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestMain(m *testing.M) {
	if os.Getenv("WEAVE_REPL_PROTOCOL_HELPER") == "1" {
		s := bufio.NewScanner(os.Stdin)
		for s.Scan() {
			var r struct {
				ID     *int   `json:"id"`
				Method string `json:"method"`
			}
			if json.Unmarshal(s.Bytes(), &r) != nil || r.ID == nil {
				continue
			}
			result := map[string]interface{}{}
			if r.Method == "tools/list" {
				result["tools"] = []interface{}{map[string]interface{}{"name": "list_collections", "description": "fixture", "inputSchema": map[string]interface{}{"type": "object"}}}
			}
			_ = json.NewEncoder(os.Stdout).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": *r.ID, "result": result})
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestBatchStartupWithProtocolFixture(t *testing.T) {
	for _, mode := range []string{"batch", "missing file", "optional MCP failure"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			t.Chdir(root)
			t.Setenv("HOME", root)
			t.Setenv("OPENAI_API_KEY", "fixture-key")
			t.Setenv("OPIK_ENABLED", "false")
			t.Setenv("OPIK_API_KEY", "")
			t.Setenv("WEAVE_MCP_STDIO_PATH", os.Args[0])
			t.Setenv("WEAVE_REPL_PROTOCOL_HELPER", "1")
			viper.Reset()
			defer viper.Reset()
			path := filepath.Join(root, "queries.txt")
			if mode != "missing file" {
				if err := os.WriteFile(path, []byte("# fixture\n\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			opts := Options{QueryStringsFile: path, NoConfirm: true}
			if mode == "optional MCP failure" {
				opts.MCPServerURL = "http://127.0.0.1:1"
				opts.MCPTimeout = 1
			}
			if mode == "interactive" {
				opts.QueryStringsFile = ""
			}
			r, err := NewWithOptions(opts)
			if mode == "missing file" {
				if err == nil || !strings.Contains(err.Error(), "failed to load queries") {
					t.Fatalf("error=%v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if mode == "interactive" {
				if r.rl == nil {
					t.Fatal("missing interactive reader")
				}
				r.rl.Close()
				r.executor.Close()
				return
			}
			if !r.batchMode || r.executor == nil || len(r.queries) != 0 {
				t.Fatalf("startup=%+v", r)
			}
			if err = r.Run(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOptionalMCPStartupProtocol(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Method string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		if req.Method == "notifications/initialized" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": 1, "result": map[string]interface{}{"serverInfo": map[string]string{"name": "fixture"}}})
	}))
	defer server.Close()
	r := &REPL{}
	if err := r.initMCPClient(Options{MCPServerURL: server.URL}); err != nil {
		t.Fatal(err)
	}
	defer r.closeMCPClient()
	if !r.mcpEnabled || r.mcpClient == nil {
		t.Fatal("MCP not enabled")
	}
}
