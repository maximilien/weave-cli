package mcpserver

import (
	"context"
	"errors"
	"testing"

	"github.com/maximilien/weave-cli/src/pkg/vectordb"
	"github.com/stretchr/testify/require"
)

// Capture requests at the database boundary so tool responses are checked
// against the actual write, pagination, and search inputs.
type crudClient struct {
	mockVectorDBClient
	collection string
	schema     *vectordb.CollectionSchema
	doc        *vectordb.Document
	batch      []*vectordb.Document
	limit      int
	query      string
	failure    error
	calls      int
}

func (c *crudClient) record(ctx context.Context, collection string) error {
	c.calls++
	c.collection = collection
	if _, ok := ctx.Deadline(); !ok {
		return errors.New("missing database operation deadline")
	}
	return c.failure
}
func (c *crudClient) CreateCollection(ctx context.Context, n string, s *vectordb.CollectionSchema) error {
	c.schema = s
	return c.record(ctx, n)
}
func (c *crudClient) DeleteCollection(ctx context.Context, n string) error { return c.record(ctx, n) }
func (c *crudClient) CreateDocument(ctx context.Context, n string, d *vectordb.Document) error {
	c.doc = d
	return c.record(ctx, n)
}
func (c *crudClient) CreateDocuments(ctx context.Context, n string, d []*vectordb.Document) error {
	c.batch = d
	return c.record(ctx, n)
}
func (c *crudClient) GetDocument(ctx context.Context, n, id string) (*vectordb.Document, error) {
	if err := c.record(ctx, n); err != nil {
		return nil, err
	}
	return c.doc, nil
}
func (c *crudClient) UpdateDocument(ctx context.Context, n string, d *vectordb.Document) error {
	c.doc = d
	return c.record(ctx, n)
}
func (c *crudClient) DeleteDocument(ctx context.Context, n, id string) error {
	c.deletedDocs = append(c.deletedDocs, id)
	return c.record(ctx, n)
}
func (c *crudClient) ListDocuments(ctx context.Context, n string, limit, offset int) ([]*vectordb.Document, error) {
	c.limit = limit
	if err := c.record(ctx, n); err != nil {
		return nil, err
	}
	return c.documents, nil
}
func (c *crudClient) SearchSemantic(ctx context.Context, n, q string, o *vectordb.QueryOptions) ([]*vectordb.QueryResult, error) {
	c.limit = o.TopK
	c.query = q
	if err := c.record(ctx, n); err != nil {
		return nil, err
	}
	return c.searchResults, nil
}

func TestMCPCollectionCreationContract(t *testing.T) {
	for _, tc := range []struct {
		name       string
		args       map[string]interface{}
		model      string
		image      bool
		dimensions int
	}{
		{"default", map[string]interface{}{"name": "Docs", "type": "text"}, "text2vec-openai", false, 0},
		{"known model", map[string]interface{}{"name": "Docs", "type": "image", "embedding_model": "text-embedding-3-small", "vectorizer": "ignored", "description": "images"}, "text-embedding-3-small", true, 1536},
		{"legacy model", map[string]interface{}{"name": "Docs", "type": "text", "vectorizer": "custom-model"}, "custom-model", false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &crudClient{}
			s := createTestServer(c)
			result, err := s.handleCreateCollection(context.Background(), tc.args)
			require.NoError(t, err)
			require.Equal(t, "Docs", c.collection)
			require.Equal(t, tc.model, c.schema.Vectorizer)
			require.Equal(t, "Docs", c.schema.Class)
			require.Len(t, c.schema.Properties, map[bool]int{true: 4, false: 3}[tc.image])
			response := result.(map[string]interface{})
			require.Equal(t, tc.model, response["embedding_model"])
			require.Equal(t, "created", response["status"])
			if tc.dimensions > 0 {
				require.Equal(t, tc.dimensions, response["dimensions"])
			} else {
				require.NotContains(t, response, "dimensions")
			}
		})
	}
}

func TestMCPDocumentWriteContracts(t *testing.T) {
	ctx := context.Background()
	c := &crudClient{}
	s := createTestServer(c)
	result, err := s.handleCreateDocument(ctx, map[string]interface{}{"collection": "Docs", "url": "file:///note", "text": "original"})
	require.NoError(t, err)
	require.Equal(t, "created", result.(map[string]interface{})["status"])
	require.Equal(t, "Docs", c.collection)
	require.Equal(t, "original", c.doc.Content)
	require.NotNil(t, c.doc.Metadata)
	c.doc.ID = "doc-1"
	result, err = s.handleGetDocument(ctx, map[string]interface{}{"collection": "Docs", "document_id": "doc-1"})
	require.NoError(t, err)
	require.Equal(t, "original", result.(map[string]interface{})["text"])
	_, err = s.handleUpdateDocument(ctx, map[string]interface{}{"collection": "Docs", "document_id": "doc-1", "content": "updated", "metadata": map[string]interface{}{"source": "fixture"}})
	require.NoError(t, err)
	require.Equal(t, "updated", c.doc.Text)
	require.Equal(t, "updated", c.doc.Content)
	require.Equal(t, "fixture", c.doc.Metadata["source"])
	_, err = s.handleUpdateDocument(ctx, map[string]interface{}{"collection": "Docs", "document_id": "doc-1", "metadata": map[string]interface{}{"category": "notes"}})
	require.NoError(t, err)
	require.Equal(t, "fixture", c.doc.Metadata["source"])
	require.Equal(t, "notes", c.doc.Metadata["category"])
	require.Equal(t, "updated", c.doc.Content)
	result, err = s.handleBatchCreateDocuments(ctx, map[string]interface{}{"collection": "Docs", "documents": []interface{}{map[string]interface{}{"url": "a", "text": "first"}, map[string]interface{}{"url": "b", "text": "second", "metadata": map[string]interface{}{"order": 2}}}})
	require.NoError(t, err)
	require.Equal(t, 2, result.(map[string]interface{})["count"])
	require.Len(t, c.batch, 2)
	require.Equal(t, "first", c.batch[0].Content)
	require.NotNil(t, c.batch[0].Metadata)
	require.Equal(t, 2, c.batch[1].Metadata["order"])
	result, err = s.handleDeleteDocument(ctx, map[string]interface{}{"collection": "Docs", "document_id": "doc-1"})
	require.NoError(t, err)
	require.Equal(t, []string{"doc-1"}, c.deletedDocs)
	require.Equal(t, "deleted", result.(map[string]interface{})["status"])
	result, err = s.handleDeleteCollection(ctx, map[string]interface{}{"name": "Docs"})
	require.NoError(t, err)
	require.Equal(t, "deleted", result.(map[string]interface{})["status"])
}

func TestMCPReadPaginationAndEmbeddingMetadata(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit interface{}
		want  int
	}{{"default", nil, 10}, {"integer", 3, 3}, {"string", "7", 7}, {"invalid string", "bad", 10}} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &vectordb.Document{ID: "doc-1", Text: "text", Content: "content", URL: "file:///note", Metadata: map[string]interface{}{"source": "test"}}
			c := &crudClient{mockVectorDBClient: mockVectorDBClient{documents: []*vectordb.Document{doc}, collectionSchema: &vectordb.CollectionSchema{Vectorizer: "text-embedding-3-small"}, collectionCount: 4, searchResults: []*vectordb.QueryResult{{Document: *doc, Score: .9}}}}
			s := createTestServer(c)
			args := map[string]interface{}{"collection": "Docs", "limit": tc.limit}
			result, err := s.handleListDocuments(context.Background(), args)
			require.NoError(t, err)
			require.Equal(t, tc.want, c.limit)
			response := result.(map[string]interface{})
			require.Equal(t, 1, response["count"])
			require.Equal(t, "doc-1", response["documents"].([]map[string]interface{})[0]["id"])
			args["query"] = "find notes"
			result, err = s.handleQueryDocuments(context.Background(), args)
			require.NoError(t, err)
			want := tc.want
			if tc.limit == nil || tc.name == "invalid string" {
				want = 5
			}
			require.Equal(t, want, c.limit)
			require.Equal(t, "find notes", c.query)
			response = result.(map[string]interface{})
			require.Equal(t, 1536, response["dimensions"])
			require.Equal(t, .9, response["results"].([]map[string]interface{})[0]["score"])
			result, err = s.handleCountDocuments(context.Background(), args)
			require.NoError(t, err)
			require.Equal(t, int64(4), result.(map[string]interface{})["count"])
			c.getSchemaError = errors.New("schema unavailable")
			result, err = s.handleCountDocuments(context.Background(), args)
			require.NoError(t, err)
			require.Equal(t, "unknown", result.(map[string]interface{})["embedding_model"])
			require.NotContains(t, result.(map[string]interface{}), "dimensions")
		})
	}
}

func TestMCPCRUDValidationAndBackendFailures(t *testing.T) {
	c := &crudClient{failure: errors.New("backend unavailable")}
	s := createTestServer(c)
	for _, tc := range []struct {
		name     string
		handler  func(context.Context, map[string]interface{}) (interface{}, error)
		valid    map[string]interface{}
		required []string
	}{
		{"create collection", s.handleCreateCollection, map[string]interface{}{"name": "Docs", "type": "text"}, []string{"name", "type"}},
		{"delete collection", s.handleDeleteCollection, map[string]interface{}{"name": "Docs"}, []string{"name"}},
		{"create document", s.handleCreateDocument, map[string]interface{}{"collection": "Docs", "url": "a", "text": "text"}, []string{"collection", "url", "text"}},
		{"get document", s.handleGetDocument, map[string]interface{}{"collection": "Docs", "document_id": "id"}, []string{"collection", "document_id"}},
		{"delete document", s.handleDeleteDocument, map[string]interface{}{"collection": "Docs", "document_id": "id"}, []string{"collection", "document_id"}},
		{"list documents", s.handleListDocuments, map[string]interface{}{"collection": "Docs"}, []string{"collection"}},
		{"query documents", s.handleQueryDocuments, map[string]interface{}{"collection": "Docs", "query": "text"}, []string{"collection", "query"}},
		{"update document", s.handleUpdateDocument, map[string]interface{}{"collection": "Docs", "document_id": "id", "content": "new"}, []string{"collection", "document_id"}},
		{"batch documents", s.handleBatchCreateDocuments, map[string]interface{}{"collection": "Docs", "documents": []interface{}{map[string]interface{}{"url": "a", "text": "text"}}}, []string{"collection", "documents"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, missing := range tc.required {
				args := map[string]interface{}{}
				for k, v := range tc.valid {
					if k != missing {
						args[k] = v
					}
				}
				before := c.calls
				_, err := tc.handler(context.Background(), args)
				require.Error(t, err)
				require.Equal(t, before, c.calls, "invalid request must not reach backend")
			}
			_, err := tc.handler(context.Background(), tc.valid)
			require.ErrorContains(t, err, "backend unavailable")
		})
	}
	for _, documents := range []interface{}{[]interface{}{}, []interface{}{42}, []interface{}{map[string]interface{}{"text": "missing url"}}, []interface{}{map[string]interface{}{"url": "missing text"}}} {
		before := c.calls
		_, err := s.handleBatchCreateDocuments(context.Background(), map[string]interface{}{"collection": "Docs", "documents": documents})
		require.Error(t, err)
		require.Equal(t, before, c.calls)
	}
	_, err := s.handleUpdateDocument(context.Background(), map[string]interface{}{"collection": "Docs", "document_id": "id"})
	require.ErrorContains(t, err, "must provide at least one")
}
