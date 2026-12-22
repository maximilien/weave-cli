// SPDX-License-Identifier: MIT
package schema

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/maximilien/weave-cli/src/pkg/agents"
	"github.com/maximilien/weave-cli/src/pkg/config"
)

var applyDatabase, applyConfig string

func loadApplyDatabase() (*config.VectorDBConfig, error) {
	if applyDatabase == "" || applyConfig == "" {
		return nil, fmt.Errorf("--apply requires --apply-database and --apply-config")
	}
	cfg, err := config.LoadConfig(applyConfig, "")
	if err != nil {
		return nil, err
	}
	for i := range cfg.Databases.VectorDatabases {
		db := &cfg.Databases.VectorDatabases[i]
		if db.Name != applyDatabase {
			continue
		}
		if db.Type != "weaviate-local" && db.Type != "weaviate-cloud" {
			return nil, fmt.Errorf("schema application supports Weaviate only")
		}
		parsed, err := url.Parse(db.URL)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, fmt.Errorf("application requires an HTTP(S) database URL without userinfo, query, or fragment")
		}
		return db, nil
	}
	return nil, fmt.Errorf("configured database %q not found (exact name required)", applyDatabase)
}

func mapWeaviateSuggestion(s agents.SchemaConfig) (map[string]interface{}, error) {
	if !regexp.MustCompile(`^[A-Z][A-Za-z0-9_]*$`).MatchString(s.CollectionName) {
		return nil, fmt.Errorf("Weaviate collection names must start with an uppercase letter")
	}
	if len(s.Indexes) > 0 || len(s.Metadata) > 0 {
		return nil, fmt.Errorf("custom indexes and schema metadata are not supported for application")
	}
	if s.VectorDimensions <= 0 {
		return nil, fmt.Errorf("positive vector dimensions are required")
	}
	metric := s.SimilarityMetric
	switch metric {
	case "cosine", "dot", "l2-squared":
	case "l2", "euclidean":
		metric = "l2-squared"
	default:
		return nil, fmt.Errorf("unsupported similarity metric %q", metric)
	}
	if len(s.Fields) == 0 {
		return nil, fmt.Errorf("at least one field is required")
	}
	properties := []map[string]interface{}{}
	seen := map[string]bool{}
	for _, field := range s.Fields {
		if !regexp.MustCompile(`^[a-z][A-Za-z0-9_]*$`).MatchString(field.Name) || seen[field.Name] || field.Name == "id" {
			return nil, fmt.Errorf("invalid, duplicate, or reserved field %q", field.Name)
		}
		seen[field.Name] = true
		if field.Required {
			return nil, fmt.Errorf("required constraints cannot be enforced for %s", field.Name)
		}
		typ := field.Type
		switch typ {
		case "string":
			typ = "text"
		case "float":
			typ = "number"
		case "bool":
			typ = "boolean"
		}
		switch typ {
		case "text", "int", "number", "boolean", "date", "uuid", "text[]", "int[]", "number[]", "boolean[]", "date[]", "uuid[]":
		default:
			return nil, fmt.Errorf("unsupported field type %q", typ)
		}
		if field.Indexed && typ != "text" && typ != "text[]" {
			return nil, fmt.Errorf("searchable indexing supports text fields only: %s", field.Name)
		}
		property := map[string]interface{}{"name": field.Name, "dataType": []string{typ}, "description": field.Description, "indexFilterable": field.Filterable}
		if typ == "text" || typ == "text[]" {
			property["indexSearchable"] = field.Indexed
		}
		properties = append(properties, property)
	}
	return map[string]interface{}{"class": s.CollectionName, "vectorizer": "none", "vectorIndexType": "hnsw", "vectorIndexConfig": map[string]string{"distance": metric}, "properties": properties}, nil
}

func applyWeaviateSuggestion(ctx context.Context, db *config.VectorDBConfig, s agents.SchemaConfig, input io.Reader, output io.Writer) error {
	payload, err := mapWeaviateSuggestion(s)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	timeout := 30 * time.Second
	if db.Timeout > 0 {
		timeout = time.Duration(db.Timeout) * time.Second
	}
	client := &http.Client{Timeout: timeout, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	request := func(method, path string, body []byte) (int, error) {
		req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(db.URL, "/")+path, bytes.NewReader(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")
		if db.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+db.APIKey)
		}
		response, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		defer func() { _ = response.Body.Close() }()
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
		return response.StatusCode, nil
	}
	status, err := request(http.MethodGet, "/v1/schema/"+url.PathEscape(s.CollectionName), nil)
	if err != nil {
		return err
	}
	if status != http.StatusNotFound {
		if status == http.StatusOK {
			return fmt.Errorf("collection %s already exists; application never overwrites", s.CollectionName)
		}
		return fmt.Errorf("collection preflight returned HTTP %d", status)
	}
	if _, err := fmt.Fprintf(output, "Create collection %s in configured database %s:\n%s\nVectorizer: none (supply your own %d-dimensional vectors; dimension is not enforced by this schema).\nType %s to confirm: ", s.CollectionName, db.Name, data, s.VectorDimensions, s.CollectionName); err != nil {
		return err
	}
	line, err := bufio.NewReader(input).ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	if strings.TrimSpace(line) != s.CollectionName {
		return fmt.Errorf("schema application canceled")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	status, err = request(http.MethodPost, "/v1/schema", data)
	if err != nil {
		return err
	}
	if status != http.StatusOK && status != http.StatusCreated {
		return fmt.Errorf("create collection returned HTTP %d; inspect destination before retrying", status)
	}
	_, err = fmt.Fprintf(output, "Created collection %s in %s\n", s.CollectionName, db.Name)
	return err
}
