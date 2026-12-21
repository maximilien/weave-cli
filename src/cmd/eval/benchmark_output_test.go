// SPDX-License-Identifier: MIT
package eval

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/maximilien/weave-cli/src/pkg/evaluation"
)

func TestBenchmarkEncodingFailureDoesNotReplaceReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(path, []byte("previous report"), 0600); err != nil {
		t.Fatal(err)
	}
	comparison := &BenchmarkComparison{Results: []BenchmarkResult{{Summary: evaluation.EvaluationSummary{AvgAccuracy: math.NaN()}}}}
	for _, format := range []string{"json", "yaml"} {
		if err := saveBenchmarkResults(comparison, path, format); err == nil {
			t.Fatal("invalid score accepted")
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != "previous report" {
			t.Fatalf("previous report changed: %q %v", data, err)
		}
	}
}
func TestBenchmarkRejectsUnsupportedFormatBeforeEvaluation(t *testing.T) {
	cmd := NewBenchmarkCommand()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--agents", "fixture", "--dataset", "missing", "--output-format", "invalid"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("unsupported format accepted")
	}
}
