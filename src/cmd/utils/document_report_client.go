// SPDX-License-Identifier: MIT
package utils

import (
	"context"
	"sync"

	"github.com/maximilien/weave-cli/src/pkg/vectordb"
)

// reportingDocumentClient records actual backend write outcomes, including failures.
type reportingDocumentClient struct {
	vectordb.VectorDBClient
	report *ProcessingReport
	mu     sync.Mutex
}

func (c *reportingDocumentClient) CreateDocument(ctx context.Context, collection string, doc *vectordb.Document) error {
	err := c.VectorDBClient.CreateDocument(ctx, collection, doc)
	message := ""
	if err != nil {
		message = err.Error()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if doc.ImageData != "" || doc.Image != "" {
		c.report.Images = append(c.report.Images, ImageReport{ImageNumber: len(c.report.Images) + 1, Success: err == nil, Error: message, SizeBytes: len(doc.ImageData), Filename: doc.ID})
	} else {
		c.report.TextChunks = append(c.report.TextChunks, ChunkReport{ChunkNumber: len(c.report.TextChunks) + 1, Success: err == nil, Error: message, SizeBytes: len(doc.Content)})
	}
	return err
}
