// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package config

import "testing"

func TestREPLDoesNotRequireStandaloneMCP(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("WEAVE_MCP_STDIO_PATH", "")
	for _, key := range []string{"WEAVIATE_URL", "WEAVIATE_API_KEY", "OPENAI_API_KEY"} {
		t.Setenv(key, "fixture")
	}
	if err := CheckREPLRequiredEnvVars(); err != nil {
		t.Fatalf("standalone path must be optional: %v", err)
	}
}
