// SPDX-License-Identifier: MIT
package document

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/maximilien/weave-cli/src/pkg/config"
)

type batchIdentitySettings struct {
	Database        *config.VectorDBConfig
	Collection      string
	ChunkSize       int
	ImageCollection string
	SkipSmallImages bool
	MinImageSize    int
}

// batchFileIdentity stores only a digest, never connection credentials.
func batchFileIdentity(path string, settings batchIdentitySettings) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	if err := json.NewEncoder(h).Encode(struct {
		Version  int
		Path     string
		Settings batchIdentitySettings
	}{1, absolute, settings}); err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	_, readErr := io.Copy(h, f)
	closeErr := f.Close()
	if readErr != nil {
		return "", readErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// filterProcessedFiles fails closed on ambiguous state to avoid duplicate writes.
func filterProcessedFiles(files []string, settings batchIdentitySettings) ([]string, error) {
	var pending []string
	for _, file := range files {
		status, err := loadProcessedStatus(file + ".processed")
		if os.IsNotExist(err) {
			pending = append(pending, file)
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("cannot verify sidecar for %s: %w; reconcile existing documents before --force-reprocess", file, err)
		}
		identity, err := batchFileIdentity(file, settings)
		if err != nil {
			return nil, err
		}
		if status.Identity == "" || status.Identity != identity {
			return nil, fmt.Errorf("sidecar identity mismatch or legacy state for %s; reconcile existing documents before --force-reprocess", file)
		}
		if !status.Success && (status.TextChunks > 0 || status.Images > 0) {
			return nil, fmt.Errorf("partial writes recorded for %s; reconcile existing documents before --force-reprocess", file)
		}
		if !status.Success {
			pending = append(pending, file)
		}
	}
	return pending, nil
}
