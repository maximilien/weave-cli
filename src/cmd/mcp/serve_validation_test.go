// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package mcp

import (
	"strings"
	"testing"

	clientmcp "github.com/maximilien/weave-cli/src/pkg/mcp"
)

func TestServerLaunchValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"transport", []string{"--transport", "invalid"}, "unsupported server transport"},
		{"public without auth", []string{"--transport", "http", "--listen", "0.0.0.0:8030"}, "require --auth-token-env"},
		{"empty token", []string{"--transport", "http", "--auth-token-env", "WEAVE_TEST_MCP_TOKEN"}, "is empty"},
		{"tls pair", []string{"--transport", "http", "--tls-cert", "certificate.pem"}, "must be provided together"},
		{"address", []string{"--transport", "http", "--listen", "invalid"}, "invalid listen address"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("WEAVE_TEST_MCP_TOKEN", "")
			cmd := newServeCommand()
			cmd.SetArgs(tc.args)
			err := cmd.Execute()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error=%v want=%s", err, tc.want)
			}
		})
	}
}

func TestMCPClientAuthenticationEnvironment(t *testing.T) {
	previous := clientTokenEnv
	clientTokenEnv = "WEAVE_TEST_CLIENT_TOKEN"
	defer func() { clientTokenEnv = previous }()
	cfg := &clientmcp.Config{}
	t.Setenv(clientTokenEnv, "")
	if err := applyClientAuthentication(cfg); err == nil {
		t.Fatal("expected missing token error")
	}
	t.Setenv(clientTokenEnv, "fixture-secret")
	if err := applyClientAuthentication(cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Auth == nil || cfg.Auth.Type != "bearer" || cfg.Auth.Token != "fixture-secret" {
		t.Fatal("missing bearer auth")
	}
}
