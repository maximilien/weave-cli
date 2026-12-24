// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max

package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestRootDocumentStatusReadsSavedState(t *testing.T) {
	for _, alias := range []string{"document", "doc", "docs"} {
		command, rest, err := rootCmd.Find([]string{alias, "status"})
		if err != nil || len(rest) != 0 || command.Name() != "status" || command.RunE == nil {
			t.Fatalf("%s status unavailable: command=%v rest=%v error=%v", alias, command, rest, err)
		}
		var output bytes.Buffer
		command.SetOut(&output)
		command.SetContext(context.Background())
		t.Cleanup(func() { command.SetOut(nil); command.SetContext(context.Background()) })
		for name, value := range map[string]string{"directory": t.TempDir(), "json": "true"} {
			flag := command.Flags().Lookup(name)
			previous, changed := flag.Value.String(), flag.Changed
			t.Cleanup(func() { _ = flag.Value.Set(previous); flag.Changed = changed })
			if err := command.Flags().Set(name, value); err != nil {
				t.Fatal(err)
			}
		}
		if err := command.RunE(command, nil); err != nil {
			t.Fatal(err)
		}
		var snapshot struct {
			Completed int    `json:"completed"`
			Failed    int    `json:"failed"`
			Liveness  string `json:"liveness"`
		}
		if err := json.Unmarshal(output.Bytes(), &snapshot); err != nil {
			t.Fatal(err)
		}
		if snapshot.Completed != 0 || snapshot.Failed != 0 || snapshot.Liveness != "unknown" {
			t.Fatalf("unexpected saved state: %+v", snapshot)
		}
	}
}
