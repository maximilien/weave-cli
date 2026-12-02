// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package backup

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRemoteBackupDownloadLocalFixture(t *testing.T) {
	resetBackupCommandState(t)
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	requests := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
		if r.Method != "GET" {
			t.Errorf("method=%s", r.Method)
		}
		_, _ = w.Write([]byte("fixture backup bytes"))
	}))
	defer server.Close()
	restoreRemoteStorage = "minio"
	restoreS3Bucket = "fixtures"
	restoreS3Endpoint = server.URL
	restoreS3NoSSL = true
	restoreS3Prefix = "daily"
	path, err := downloadFromRemoteStorage(context.Background(), "sample.weavebak")
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(os.TempDir(), "sample.weavebak") {
		t.Fatalf("path=%s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "fixture backup bytes" {
		t.Fatalf("data=%q error=%v", data, err)
	}
	if got := <-requests; got != "/fixtures/daily/sample.weavebak" {
		t.Fatalf("request=%s", got)
	}
}
