// SPDX-License-Identifier: MIT
package document

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maximilien/weave-cli/src/pkg/stack"
)

type statusWriter func([]byte) (int, error)

func (w statusWriter) Write(p []byte) (int, error) { return w(p) }

func TestStatusReadsSavedProgressAndWatchRefreshes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "checkpoint")
	checkpoint := &stack.IngestCheckpoint{Collection: "docs", PendingFiles: []string{"next"}}
	if err := stack.SaveCheckpoint(checkpoint, path); err != nil {
		t.Fatal(err)
	}
	cmd := newStatusCommand()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd.SetContext(ctx)
	var snapshots []ingestionSnapshot
	cmd.SetOut(statusWriter(func(p []byte) (int, error) {
		var snapshot ingestionSnapshot
		if err := json.Unmarshal(p, &snapshot); err != nil {
			return 0, err
		}
		snapshots = append(snapshots, snapshot)
		if len(snapshots) == 1 {
			checkpoint.MarkFileCompleted("next")
			if err := stack.SaveCheckpoint(checkpoint, path); err != nil {
				return 0, err
			}
		} else {
			cancel()
		}
		return len(p), nil
	}))
	cmd.SetArgs([]string{"--checkpoint-file", path, "--watch", "--json", "--interval", "100ms"})
	if err := cmd.Execute(); !errors.Is(err, context.Canceled) {
		t.Fatalf("watch error=%v", err)
	}
	if len(snapshots) != 2 || snapshots[0].Completed != 0 || snapshots[1].Completed != 1 || snapshots[1].Pending == nil || *snapshots[1].Pending != 0 || snapshots[1].Liveness != "unknown" {
		t.Fatalf("snapshots=%+v", snapshots)
	}
}

func TestStatusBatchCountsAndInvalidState(t *testing.T) {
	dir := t.TempDir()
	for _, saved := range []ProcessedFileStatus{{FilePath: "ok", Success: true, ProcessedAt: time.Now()}, {FilePath: "bad", Error: "rejected"}} {
		if err := saveProcessedStatus(filepath.Join(dir, saved.FilePath+".processed"), &saved); err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := readIngestionSnapshot(context.Background(), "", dir)
	if err != nil || snapshot.Completed != 1 || snapshot.Failed != 1 || snapshot.Pending != nil {
		t.Fatalf("snapshot=%+v error=%v", snapshot, err)
	}
	cmd := newStatusCommand()
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"--directory", dir})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(output.Bytes(), []byte("process state unknown")) {
		t.Fatal(output.String())
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.processed"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readIngestionSnapshot(context.Background(), "", dir); err == nil {
		t.Fatal("corrupt state accepted")
	}
	for _, args := range [][]string{{}, {"--directory", dir, "--checkpoint-file", "file"}, {"--directory", dir, "--interval", "0s"}, {"--checkpoint-file", filepath.Join(dir, "missing")}} {
		cmd := newStatusCommand()
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(args)
		if err := cmd.Execute(); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}

func TestStatusCommandRegistered(t *testing.T) {
	command, _, err := DocumentCmd.Find([]string{"status"})
	if err != nil || command == DocumentCmd || command.Name() != "status" || command.RunE == nil {
		t.Fatalf("status command=%v error=%v", command, err)
	}
}
