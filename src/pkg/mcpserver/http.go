// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package mcpserver

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// HTTPHandler exposes modern MCP and legacy endpoints under the same policy.
// An empty token is intended for loopback-only listeners.
func (s *Server) HTTPHandler(token string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/mcp", sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return s.SDKServer() }, nil))
	legacyRPC := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return s.SDKServer() }, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	mux.Handle("/mcp/v1/rpc", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clone := r.Clone(r.Context())
		clone.Header = r.Header.Clone()
		clone.Header.Set("Accept", "application/json, text/event-stream")
		legacyRPC.ServeHTTP(w, clone)
	}))
	mux.Handle("/", s.Handler())
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" {
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		} else {
			host := r.Host
			if h, _, err := net.SplitHostPort(host); err == nil {
				host = h
			}
			host = strings.Trim(host, "[]")
			ip := net.ParseIP(host)
			if !strings.EqualFold(host, "localhost") && (ip == nil || !ip.IsLoopback()) {
				http.Error(w, "Invalid localhost Host header", http.StatusForbidden)
				return
			}
		}
		protected.ServeHTTP(w, r)
	})
}
