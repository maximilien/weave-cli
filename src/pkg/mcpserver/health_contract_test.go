package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maximilien/weave-cli/src/pkg/vectordb"
	"github.com/stretchr/testify/require"
)

func TestMCPHealthReportsBackendState(t *testing.T) {
	for _, unhealthy := range []bool{false, true} {
		t.Run(map[bool]string{false: "healthy", true: "degraded"}[unhealthy], func(t *testing.T) {
			c := &mockVectorDBClient{collections: []vectordb.CollectionInfo{{Name: "Docs"}}}
			if unhealthy {
				c.healthError = errors.New("database offline")
			}
			s := createTestServer(c)
			s.corsConfig = DefaultCORSConfig()
			s.config.Databases.VectorDatabases[0].Timeout = 12
			h := s.HTTPHandler("fixture-token")
			req := httptest.NewRequest(http.MethodGet, "http://localhost/health", nil)
			req.Header.Set("Authorization", "Bearer fixture-token")
			response := httptest.NewRecorder()
			h.ServeHTTP(response, req)
			expectedStatus, expectedCode := "healthy", http.StatusOK
			if unhealthy {
				expectedStatus, expectedCode = "degraded", http.StatusServiceUnavailable
			}
			require.Equal(t, expectedCode, response.Code)
			require.Equal(t, "application/json", response.Header().Get("Content-Type"))
			var body map[string]interface{}
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
			require.Equal(t, expectedStatus, body["status"])
			database := body["database"].(map[string]interface{})
			require.Equal(t, "mock", database["type"])
			if unhealthy {
				require.Equal(t, "database offline", database["error"])
			}
			result, err := s.handleCheckHealth(context.Background(), map[string]interface{}{"detailed": true})
			require.NoError(t, err)
			detailed := result.(map[string]interface{})
			require.Equal(t, expectedStatus, detailed["status"])
			db := detailed["database"].(map[string]interface{})
			require.Equal(t, 12, db["timeout_seconds"])
			require.Equal(t, "http://localhost:8080", db["url"])
			if unhealthy {
				require.Equal(t, "database offline", db["error"])
				require.NotContains(t, db, "collections_count")
			} else {
				require.Equal(t, 1, db["collections_count"])
			}
			c.listCollError = errors.New("collections inaccessible")
			result, err = s.handleCheckHealth(context.Background(), map[string]interface{}{"detailed": true})
			require.NoError(t, err)
			require.NotContains(t, result.(map[string]interface{})["database"], "collections_count")
			s.config.Databases.VectorDatabases = nil
			_, err = s.handleCheckHealth(context.Background(), nil)
			require.ErrorContains(t, err, "database config")
		})
	}
}

func TestMCPLegacyHTTPToolRoutes(t *testing.T) {
	s := createTestServer(&mockVectorDBClient{})
	s.corsConfig = DefaultCORSConfig()
	s.registerTools()
	s.Tools["fixture_failure"] = Tool{Name: "fixture_failure", Handler: func(context.Context, map[string]interface{}) (interface{}, error) {
		return nil, errors.New("fixture backend failure")
	}}
	h := s.HTTPHandler("fixture-token")
	for _, tc := range []struct {
		name, method, path, body string
		status                   int
	}{
		{"catalog", http.MethodGet, "/mcp/tools/list", "", 200},
		{"catalog method", http.MethodPost, "/mcp/tools/list", "", 405},
		{"health method", http.MethodPost, "/health", "", 405},
		{"call method", http.MethodGet, "/mcp/tools/call", "", 405},
		{"malformed", http.MethodPost, "/mcp/tools/call", "{", 400},
		{"unknown tool", http.MethodPost, "/mcp/tools/call", `{"name":"missing"}`, 404},
		{"backend failure", http.MethodPost, "/mcp/tools/call", `{"name":"fixture_failure"}`, 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "http://localhost"+tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer fixture-token")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code)
			if tc.name == "catalog" {
				var result struct {
					Tools []struct {
						Name string `json:"name"`
					} `json:"tools"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
				require.Len(t, result.Tools, len(s.Tools))
				names := make([]string, 0, len(result.Tools))
				for _, tool := range result.Tools {
					names = append(names, tool.Name)
				}
				require.Contains(t, names, "create_document")
			}
			if tc.status == 500 {
				var result map[string]string
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
				require.Equal(t, "fixture backend failure", result["error"])
			}
		})
	}
}

func TestMCPMetricsDiscoveryAndHealth(t *testing.T) {
	s := createTestServer(&mockVectorDBClient{})
	for _, format := range []string{"", "json", "prometheus"} {
		result, err := s.handleGetMetrics(context.Background(), map[string]interface{}{"format": format})
		require.NoError(t, err)
		response := result.(map[string]interface{})
		if format == "prometheus" {
			require.Equal(t, "/metrics", response["url"])
		} else {
			require.Equal(t, "/metrics", response["metrics_endpoint"])
			require.Contains(t, response["available_metrics"], "weave_errors_total")
		}
	}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		w := httptest.NewRecorder()
		s.MetricsHandler().ServeHTTP(w, httptest.NewRequest(method, "/healthz", nil))
		if method == http.MethodPost {
			require.Equal(t, 405, w.Code)
		} else {
			require.Equal(t, 200, w.Code)
			var result map[string]interface{}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
			require.Equal(t, "healthy", result["status"])
		}
	}
}
