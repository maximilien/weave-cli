// SPDX-License-Identifier: MIT
package document

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/maximilien/weave-cli/src/pkg/contextwait"
	"github.com/maximilien/weave-cli/src/pkg/stack"
	"github.com/spf13/cobra"
)

// ingestionSnapshot describes persisted evidence, not process liveness.
type ingestionSnapshot struct {
	Source     string    `json:"source"`
	Collection string    `json:"collection,omitempty"`
	ObservedAt time.Time `json:"observed_at"`
	LastSaved  time.Time `json:"last_saved,omitempty"`
	Completed  int       `json:"completed"`
	Failed     int       `json:"failed"`
	Pending    *int      `json:"pending,omitempty"`
	Liveness   string    `json:"liveness"`
}

// NewStatusCommand creates a saved-ingestion status command for a CLI tree.
func NewStatusCommand() *cobra.Command {
	var checkpoint, directory string
	var watch, jsonOutput bool
	var interval time.Duration
	cmd := &cobra.Command{Use: "status", Short: "Inspect saved ingestion progress", Long: "Read a stack checkpoint or batch sidecars without connecting to a database. Saved state cannot establish whether a process is running. Batch pending counts are unavailable; directory mode reads immediate .processed files only. Watch emits one snapshot per interval (JSON lines with --json).", Args: cobra.NoArgs}
	cmd.Flags().StringVar(&checkpoint, "checkpoint-file", "", "Stack ingestion checkpoint path")
	cmd.Flags().StringVar(&directory, "directory", "", "Directory containing batch .processed sidecars")
	cmd.Flags().BoolVar(&watch, "watch", false, "Refresh saved progress until canceled")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output JSON (one object per watch refresh)")
	cmd.Flags().DurationVar(&interval, "interval", 2*time.Second, "Watch refresh interval (at least 100ms)")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		if (checkpoint == "") == (directory == "") {
			return fmt.Errorf("provide exactly one of --checkpoint-file or --directory")
		}
		if interval < 100*time.Millisecond {
			return fmt.Errorf("--interval must be at least 100ms")
		}
		parent := cmd.Context()
		if parent == nil {
			parent = context.Background()
		}
		ctx, cancel := signal.NotifyContext(parent, os.Interrupt)
		defer cancel()
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			snapshot, err := readIngestionSnapshot(ctx, checkpoint, directory)
			if err != nil {
				return err
			}
			if jsonOutput {
				err = json.NewEncoder(cmd.OutOrStdout()).Encode(snapshot)
			} else {
				pending := "unknown"
				if snapshot.Pending != nil {
					pending = fmt.Sprint(*snapshot.Pending)
				}
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "Saved progress: completed=%d failed=%d pending=%s; process state unknown; last saved=%s\n", snapshot.Completed, snapshot.Failed, pending, snapshot.LastSaved.Format(time.RFC3339))
			}
			if err != nil {
				return err
			}
			if !watch {
				return nil
			}
			if err := contextwait.Wait(ctx, interval); err != nil {
				return err
			}
		}
	}
	return cmd
}

func readStatusJSON(path string, target interface{}) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	const maxBytes = 8 << 20
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxBytes {
		return fmt.Errorf("state exceeds 8 MiB: %s", path)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("invalid ingestion state %s: %w", path, err)
	}
	return nil
}

func readIngestionSnapshot(ctx context.Context, checkpoint, directory string) (ingestionSnapshot, error) {
	result := ingestionSnapshot{ObservedAt: time.Now().UTC(), Liveness: "unknown"}
	if checkpoint != "" {
		var saved stack.IngestCheckpoint
		if err := readStatusJSON(checkpoint, &saved); err != nil {
			return result, err
		}
		if saved.Collection == "" {
			return result, fmt.Errorf("checkpoint has no collection")
		}
		pending := len(saved.PendingFiles)
		result.Pending = &pending
		result.Source = checkpoint
		result.Collection = saved.Collection
		result.Completed = len(saved.CompletedFiles)
		result.Failed = len(saved.FailedFiles)
		result.LastSaved = saved.LastUpdate
		return result, nil
	}
	result.Source = directory
	dir, err := os.Open(directory)
	if err != nil {
		return result, err
	}
	defer func() { _ = dir.Close() }()
	count := 0
	for {
		entries, readErr := dir.ReadDir(100)
		if readErr != nil && readErr != io.EOF {
			return result, readErr
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return result, err
			}
			count++
			if count > 10000 {
				return result, fmt.Errorf("directory exceeds 10000 entries; select a smaller directory")
			}
			if entry.IsDir() || filepath.Ext(entry.Name()) != ".processed" {
				continue
			}
			var saved ProcessedFileStatus
			if err := readStatusJSON(filepath.Join(directory, entry.Name()), &saved); err != nil {
				return result, err
			}
			if saved.FilePath == "" {
				return result, fmt.Errorf("sidecar %s has no source path", entry.Name())
			}
			if saved.Success {
				result.Completed++
			} else {
				result.Failed++
			}
			if saved.ProcessedAt.After(result.LastSaved) {
				result.LastSaved = saved.ProcessedAt
			}
		}
		if readErr == io.EOF {
			break
		}
	}
	return result, nil
}

func init() { DocumentCmd.AddCommand(NewStatusCommand()) }
