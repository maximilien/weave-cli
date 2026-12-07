package backup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBackupCompressionDetectionAndCorruption(t *testing.T) {
	for _, compressed := range []bool{false, true} {
		t.Run(map[bool]string{false: "plain", true: "gzip without gzip suffix"}[compressed], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "fixture.weavebak")
			data := NewBackupFormat("Docs", "mock", "fixture", 3)
			data.Metadata.TotalDocuments = 1
			data.Documents = []BackupDocument{{ID: "doc-1", Content: "body", Embedding: []float64{.1, .2, .3}}}
			require.NoError(t, WriteBackup(data, path, compressed))
			result, err := ValidateBackup(path)
			require.NoError(t, err)
			require.True(t, result.Valid, "%v", result.Errors)
			original, err := os.ReadFile(path)
			require.NoError(t, err)
			for _, mode := range []string{"truncated", "trailing data", "corrupt trailer"} {
				t.Run(mode, func(t *testing.T) {
					bytes := append([]byte(nil), original...)
					switch mode {
					case "truncated":
						bytes = bytes[:len(bytes)-8]
					case "trailing data":
						bytes = append(bytes, []byte(` {"extra":true}`)...)
					case "corrupt trailer":
						if !compressed {
							bytes = []byte(`{"metadata":{"collection":"Docs"}}`)
						} else {
							bytes[len(bytes)-8] ^= 0xff
						}
					}
					broken := filepath.Join(t.TempDir(), "broken.weavebak")
					require.NoError(t, os.WriteFile(broken, bytes, 0600))
					result, err := ValidateBackup(broken)
					require.NoError(t, err)
					require.False(t, result.Valid)
				})
			}
		})
	}
}
