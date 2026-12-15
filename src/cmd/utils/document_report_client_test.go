// SPDX-License-Identifier: MIT
package utils

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/maximilien/weave-cli/src/pkg/vectordb"
)

type reportFixtureClient struct {
	vectordb.VectorDBClient
	calls int
}

func (c *reportFixtureClient) CreateDocument(_ context.Context, _ string, _ *vectordb.Document) error {
	c.calls++
	if c.calls == 2 {
		return errors.New("write rejected")
	}
	return nil
}

func TestGenericTextReportsActualWriteOutcomes(t *testing.T) {
	file := filepath.Join(t.TempDir(), "source.txt")
	if err := os.WriteFile(file, []byte("first paragraph\n\nsecond paragraph\n\nthird paragraph"), 0600); err != nil {
		t.Fatal(err)
	}
	report := &ProcessingReport{}
	backend := &reportFixtureClient{}
	client := &reportingDocumentClient{VectorDBClient: backend, report: report}
	_ = processTextFileGeneric(context.Background(), client, "docs", file, 16, 1, "")
	if backend.calls < 2 || len(report.TextChunks) != backend.calls {
		t.Fatalf("calls=%d report=%+v", backend.calls, report)
	}
	failed := 0
	for _, chunk := range report.TextChunks {
		if !chunk.Success {
			failed++
			if chunk.Error != "write rejected" {
				t.Fatalf("error=%q", chunk.Error)
			}
		}
	}
	if failed != 1 {
		t.Fatalf("failures=%d", failed)
	}
}
func TestImageWriteReportsFailure(t *testing.T) {
	report := &ProcessingReport{}
	backend := &reportFixtureClient{calls: 1}
	client := &reportingDocumentClient{VectorDBClient: backend, report: report}
	err := client.CreateDocument(context.Background(), "images", &vectordb.Document{ID: "image", ImageData: "encoded"})
	if err == nil || len(report.Images) != 1 || report.Images[0].Success || len(report.TextChunks) != 0 {
		t.Fatalf("report=%+v err=%v", report, err)
	}
}
