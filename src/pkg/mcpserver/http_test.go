// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package mcpserver

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	clientmcp "github.com/maximilien/weave-cli/src/pkg/mcp"
	"github.com/maximilien/weave-cli/src/pkg/vectordb"
)

func TestLegacyHTTPClientCompatibility(t *testing.T) {
	for _, token := range []string{"", "fixture-token"} {
		t.Run(map[bool]string{false: "loopback", true: "authenticated"}[token != ""], func(t *testing.T) {
			s := createTestServer(&mockVectorDBClient{collections: []vectordb.CollectionInfo{{Name: "Docs", Count: 3}}})
			s.corsConfig = DefaultCORSConfig()
			s.registerTools()
			srv := httptest.NewServer(s.HTTPHandler(token))
			defer srv.Close()
			cfg := &clientmcp.Config{ServerURL: srv.URL, Transport: clientmcp.TransportHTTP, Timeout: 5 * time.Second}
			if token != "" {
				cfg.Auth = &clientmcp.Auth{Type: "bearer", Token: token}
			}
			client, err := clientmcp.NewMCPClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err = client.Connect(ctx); err != nil {
				t.Fatal(err)
			}
			tools, err := client.ListTools(ctx)
			if err != nil || len(tools) != len(s.Tools) {
				t.Fatalf("tools=%d error=%v", len(tools), err)
			}
			result, err := client.CallTool(ctx, "list_collections", map[string]interface{}{})
			if err != nil || result == nil {
				t.Fatalf("result=%v error=%v", result, err)
			}
		})
	}
}
func TestHTTPCompatibilitySecurityPolicy(t *testing.T) {
	s := createTestServer(&mockVectorDBClient{})
	s.corsConfig = DefaultCORSConfig()
	s.registerTools()
	for _, tc := range []struct {
		name, token, auth, host, origin string
		status                          int
	}{
		{name: "missing token", token: "secret", status: 401}, {name: "wrong token", token: "secret", auth: "Bearer wrong", status: 401}, {name: "valid token", token: "secret", auth: "Bearer secret", status: 200}, {name: "invalid localhost host", host: "attacker.example", status: 403}, {name: "cross origin", origin: "https://attacker.example", status: 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "http://127.0.0.1/mcp/tools/call", strings.NewReader(`{"name":"list_collections","arguments":{}}`))
			req.Header.Set("Content-Type", "application/json")
			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}
			if tc.host != "" {
				req.Host = tc.host
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			s.HTTPHandler(tc.token).ServeHTTP(w, req)
			if w.Code != tc.status {
				data, _ := io.ReadAll(w.Result().Body)
				t.Fatalf("status=%d want=%d response=%s", w.Code, tc.status, data)
			}
		})
	}
}
