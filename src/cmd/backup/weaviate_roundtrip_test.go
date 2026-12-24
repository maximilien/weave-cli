package backup

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	backuppkg "github.com/maximilien/weave-cli/src/pkg/backup"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestWeaviateBackupCreateValidateRestorePreservesData(t *testing.T) {
	for _, mode := range []string{"plain", "gzip", "missing vector", "empty content"} {
		compressed := mode == "gzip"
		t.Run(mode, func(t *testing.T) {
			root := setupMockBackupConfig(t)
			expectedContent := "full content beyond listing preview"
			if mode == "empty content" {
				expectedContent = ""
			}
			const id = "00000000-0000-0000-0000-000000000001"
			var mu sync.Mutex
			var restored map[string]interface{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/v1/schema":
					fmt.Fprint(w, `{"classes":[{"class":"OpikDemo"}]}`)
				case r.Method == http.MethodGet && r.URL.Path == "/v1/schema/OpikDemo":
					fmt.Fprint(w, `{"class":"OpikDemo","vectorizer":"text2vec-openai","properties":[{"name":"text","dataType":["text"]},{"name":"content","dataType":["text"]},{"name":"image_data","dataType":["text"]}]}`)
				case r.Method == http.MethodPost && r.URL.Path == "/v1/graphql":
					var req struct {
						Query string `json:"query"`
					}
					json.NewDecoder(r.Body).Decode(&req)
					if strings.Contains(req.Query, "Aggregate") {
						fmt.Fprint(w, `{"data":{"Aggregate":{"OpikDemo":[{"meta":{"count":1}}]}}}`)
					} else {
						fmt.Fprintf(w, `{"data":{"Get":{"OpikDemo":[{"_additional":{"id":%q,"vector":[0.1,0.2,0.3]},"text":"listing preview"}]}}}`, id)
					}
				case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/objects/OpikDemo/"):
					vector := []float64(nil)
					if r.URL.Query().Get("include") == "vector" && mode != "missing vector" {
						vector = []float64{.1, .2, .3}
					}
					json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "class": "OpikDemo", "vector": vector, "properties": map[string]interface{}{"text": "original text", "content": expectedContent, "image_data": "aW1hZ2U=", "metadata": `{"source":"fixture"}`, "filename": "sample.pdf", "chunk_sizes": []int{3, 5}, "custom": map[string]interface{}{"enabled": true, "labels": []string{"a", "b"}}}})
				case r.Method == http.MethodPost && r.URL.Path == "/v1/schema":
					w.WriteHeader(http.StatusOK)
					fmt.Fprint(w, `{"class":"RestoredDocs"}`)
				case r.Method == http.MethodPost && r.URL.Path == "/v1/objects":
					var object map[string]interface{}
					json.NewDecoder(r.Body).Decode(&object)
					mu.Lock()
					restored = object
					mu.Unlock()
					w.WriteHeader(http.StatusOK)
					fmt.Fprintf(w, `{"id":%q}`, id)
				default:
					http.Error(w, "unexpected route "+r.Method+" "+r.URL.Path, 404)
				}
			}))
			t.Cleanup(server.Close)
			cfg := filepath.Join(root, "config.yaml")
			require.NoError(t, os.WriteFile(cfg, []byte(fmt.Sprintf("databases:\n  default: fixture\n  vector_databases:\n    - name: fixture\n      type: weaviate-local\n      enabled: true\n      url: %s\n      api_key: fixture\n      openai_api_key: fixture\n", server.URL)), 0600))
			t.Setenv("VECTOR_DB_TYPE", "weaviate-local")
			t.Setenv("WEAVIATE_URL", server.URL)
			viper.Set("config", cfg)
			createOpts.OutputFile = filepath.Join(root, "demo.weavebak")
			createOpts.Compress = compressed
			createOpts.Quiet = true
			_, err := captureBackupStdout(t, func() error { return runBackupCreate(CreateCmd, []string{"OpikDemo"}) })
			if mode == "missing vector" {
				require.ErrorContains(t, err, "no embedding")
				_, statErr := os.Stat(createOpts.OutputFile)
				require.True(t, os.IsNotExist(statErr))
				return
			}
			require.NoError(t, err)
			result, err := backuppkg.ValidateBackup(createOpts.OutputFile)
			require.NoError(t, err)
			require.True(t, result.Valid, "%v", result.Errors)
			data, err := backuppkg.ReadBackup(createOpts.OutputFile)
			require.NoError(t, err)
			require.Len(t, data.Documents, 1)
			require.Equal(t, expectedContent, data.Documents[0].Content)
			require.Equal(t, "original text", data.Documents[0].Text)
			require.Equal(t, "aW1hZ2U=", data.Documents[0].ImageData)
			require.Equal(t, []float64{.1, .2, .3}, data.Documents[0].Embedding)
			require.Equal(t, 3, data.Metadata.VectorDimensions)
			require.Equal(t, "sample.pdf", data.Documents[0].WeaviateProperties["filename"])
			restoreOpts.Collection = "RestoredDocs"
			restoreOpts.Quiet = true
			_, err = captureBackupStdout(t, func() error { return runBackupRestore(RestoreCmd, []string{createOpts.OutputFile}) })
			require.NoError(t, err)
			mu.Lock()
			defer mu.Unlock()
			require.Equal(t, id, restored["id"])
			require.Equal(t, []interface{}{.1, .2, .3}, restored["vector"])
			properties := restored["properties"].(map[string]interface{})
			require.Equal(t, "original text", properties["text"])
			require.Equal(t, expectedContent, properties["content"])
			require.Equal(t, "aW1hZ2U=", properties["image_data"])
			require.Equal(t, data.Documents[0].WeaviateProperties, properties)
			var metadata map[string]interface{}
			require.NoError(t, json.Unmarshal([]byte(properties["metadata"].(string)), &metadata))
			require.Equal(t, "fixture", metadata["source"])
		})
	}
}

func TestRestoreRejectsInvalidBackupBeforeAccessingDatabase(t *testing.T) {
	root := setupMockBackupConfig(t)
	path := filepath.Join(root, "invalid.weavebak")
	data := backuppkg.NewBackupFormat("Existing", "mock", "fixture", 3)
	data.Documents = []backuppkg.BackupDocument{{ID: "doc-1", Content: "body"}}
	require.NoError(t, backuppkg.WriteBackup(data, path, false))
	restoreOpts.Overwrite = true
	// No valid config: validation must happen before loading a client or deleting
	// an existing collection, even when overwrite was explicitly selected.
	require.NoError(t, os.Remove(filepath.Join(root, "config.yaml")))
	_, err := captureBackupStdout(t, func() error { return runBackupRestore(RestoreCmd, []string{path}) })
	require.ErrorContains(t, err, "invalid backup")
	require.ErrorContains(t, err, "missing embedding")
}

func TestBackupCompressionFlagSemantics(t *testing.T) {
	for _, tc := range []struct {
		name, flag, value string
		compressed        bool
	}{
		{"default", "", "", true}, {"explicit false", "compress", "false", false}, {"no compression", "no-compress", "true", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := setupMockBackupConfig(t)
			if tc.flag != "" {
				flag := CreateCmd.Flags().Lookup(tc.flag)
				old, changed := flag.Value.String(), flag.Changed
				require.NoError(t, CreateCmd.Flags().Set(tc.flag, tc.value))
				t.Cleanup(func() { require.NoError(t, flag.Value.Set(old)); flag.Changed = changed })
			}
			createOpts.OutputFile = filepath.Join(root, "flag.weavebak")
			_, err := captureBackupStdout(t, func() error { return runBackupCreate(CreateCmd, []string{"Docs"}) })
			require.NoError(t, err)
			data, err := os.ReadFile(createOpts.OutputFile)
			require.NoError(t, err)
			require.Equal(t, tc.compressed, len(data) > 1 && data[0] == 0x1f && data[1] == 0x8b)
		})
	}
}

func TestRestoreRejectsNativePropertiesForOtherBackends(t *testing.T) {
	root := setupMockBackupConfig(t)
	path := filepath.Join(root, "native.weavebak")
	data := backuppkg.NewBackupFormat("Existing", "weaviate-local", "none", 3)
	data.Documents = []backuppkg.BackupDocument{{ID: "doc-1", Content: "body", Embedding: []float64{1, 2, 3}, WeaviateProperties: map[string]interface{}{"custom": true}}}
	require.NoError(t, backuppkg.WriteBackup(data, path, false))
	restoreOpts.Overwrite = true
	_, err := captureBackupStdout(t, func() error { return runBackupRestore(RestoreCmd, []string{path}) })
	require.ErrorContains(t, err, "native Weaviate properties")
}
