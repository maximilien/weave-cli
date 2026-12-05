// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package mcp

import (
	"context"
	"os"
	"reflect"
	"testing"
)

func TestStdioClientPreservesExplicitArguments(t *testing.T) {
	t.Setenv("WEAVE_MCP_TEST_HELPER", "1")
	t.Setenv("WEAVE_MCP_TEST_MODE", "")
	args := []string{"argument with spaces", "literal;value"}
	client, err := NewClient(os.Args[0], args...)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if !reflect.DeepEqual(client.cmd.Args[1:], args) {
		t.Fatalf("arguments=%q", client.cmd.Args)
	}
	tools, err := client.ListTools(context.Background())
	if err != nil || len(tools) != 1 {
		t.Fatalf("tools=%v error=%v", tools, err)
	}
}
