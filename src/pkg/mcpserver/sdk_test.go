// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package mcpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/maximilien/weave-cli/src/pkg/config"
	"github.com/maximilien/weave-cli/src/pkg/vectordb"
	_ "github.com/maximilien/weave-cli/src/pkg/vectordb/mock"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"
)

func TestSDKToolDiscoveryAndCall(t *testing.T) {
	cfg := &config.Config{Databases: config.DatabasesConfig{Default: "fixture", VectorDatabases: []config.VectorDBConfig{{Name: "fixture", Type: config.VectorDBTypeMock, Enabled: true}}}}
	s, err := NewServer(cfg, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Cleanup()
	s.dbClient = &mockVectorDBClient{collections: []vectordb.CollectionInfo{{Name: "Docs", Count: 3}}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	st, ct := sdk.NewInMemoryTransports()
	ss, err := s.SDKServer().Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := sdk.NewClient(&sdk.Implementation{Name: "fixture", Version: "1"}, nil)
	session, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != len(s.Tools) {
		t.Fatalf("tools=%d want=%d", len(tools.Tools), len(s.Tools))
	}
	result, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "list_collections", Arguments: map[string]interface{}{}})
	if err != nil || result.IsError {
		t.Fatalf("result=%+v error=%v", result, err)
	}
	if len(result.Content) == 0 {
		t.Fatal("missing tool output")
	}
}

func TestSDKHTTPTransport(t *testing.T) {
	s := &Server{logger: zap.NewNop(), Tools: map[string]Tool{"echo": {Name: "echo", Description: "fixture", InputSchema: map[string]interface{}{"type": "object"}, Handler: func(context.Context, map[string]interface{}) (interface{}, error) {
		return map[string]string{"answer": "fixture"}, nil
	}}}}
	httpServer := httptest.NewServer(sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return s.SDKServer() }, nil))
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := sdk.NewClient(&sdk.Implementation{Name: "fixture", Version: "1"}, nil)
	session, err := client.Connect(ctx, &sdk.StreamableClientTransport{Endpoint: httpServer.URL}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "echo", Arguments: map[string]interface{}{}})
	if err != nil || result.IsError || len(result.Content) != 1 {
		t.Fatalf("result=%+v error=%v", result, err)
	}
}
