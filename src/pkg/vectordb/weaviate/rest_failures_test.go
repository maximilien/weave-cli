// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package weaviate

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type restFailureTransport func(*http.Request) (*http.Response, error)

func (f restFailureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type failingRESTBody struct{}

func (failingRESTBody) Read([]byte) (int, error) { return 0, errors.New("fixture body failure") }
func (failingRESTBody) Close() error             { return nil }
func TestRESTFailuresPropagate(t *testing.T) {
	for _, mode := range []string{"invalid URL", "transport", "body", "server"} {
		t.Run(mode, func(t *testing.T) {
			url := "https://fixture.invalid"
			if mode == "invalid URL" {
				url = "https://[invalid"
			}
			wc := &WeaveClient{config: &Config{URL: url, APIKey: "fixture"}, httpClient: &http.Client{Transport: restFailureTransport(func(r *http.Request) (*http.Response, error) {
				if mode == "transport" {
					return nil, errors.New("fixture transport failure")
				}
				var body io.ReadCloser = io.NopCloser(strings.NewReader("fixture server failure"))
				if mode == "body" {
					body = failingRESTBody{}
				}
				return &http.Response{StatusCode: 500, Body: body, Header: make(http.Header), Request: r}, nil
			})}}
			ctx := context.Background()
			for name, run := range map[string]func() error{
				"query metadata": func() error {
					_, err := wc.queryDocumentsByMetadata(ctx, "Docs", map[string]string{"kind": "guide"})
					return err
				},
				"delete schema":  func() error { return wc.deleteCollectionViaREST(ctx, "Docs") },
				"delete graphql": func() error { return wc.deleteCollectionViaGraphQL(ctx, "Docs") },
				"list objects":   func() error { _, err := wc.getAllObjectsInCollection(ctx, "Docs"); return err },
				"delete object":  func() error { return wc.deleteObjectViaREST(ctx, "id") },
				"create":         func() error { return wc.CreateDocument(ctx, "Docs", Document{ID: "id", Content: "fixture"}) },
			} {
				if err := run(); err == nil {
					t.Errorf("%s did not propagate %s failure", name, mode)
				}
			}
		})
	}
}
