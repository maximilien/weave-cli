// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max

package eval

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/fatih/color"
	"github.com/maximilien/weave-cli/src/pkg/evaluation"
	"github.com/maximilien/weave-cli/src/pkg/llm"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// NewBenchmarkCommand creates the benchmark command
func NewBenchmarkCommand() *cobra.Command {
	var agentsStr string
	var datasetPath string
	var collection string
	var outputFormat string
	var outputFile string
	var useOpik bool

	cmd := &cobra.Command{
		Use:   "benchmark",
		Short: "Benchmark multiple agents on the same dataset",
		Long: `Compare performance of multiple agents on the same evaluation dataset.

This command runs the same dataset against multiple agents and generates
a comparison report showing accuracy, citation quality, and other metrics
side-by-side.

Examples:
  # Compare three agents
  weave eval benchmark \
    --agents rag-agent,qa-agent,summarize-agent \
    --dataset baseline

  # Benchmark with specific collection
  weave eval benchmark \
    --agents rag-agent,qa-agent \
    --dataset medical-qa \
    --collection MedicalDocs

  # Save results to file
  weave eval benchmark \
    --agents rag-agent,qa-agent \
    --dataset baseline \
    --output benchmark-results.json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBenchmarkWithWriters(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), agentsStr, datasetPath, collection, outputFormat, outputFile, useOpik)
		},
	}

	cmd.Flags().StringVar(&agentsStr, "agents", "", "Comma-separated list of agent names (required)")
	cmd.Flags().StringVar(&datasetPath, "dataset", "", "Dataset name or path (required)")
	cmd.Flags().StringVar(&collection, "collection", "", "Override collection name")
	cmd.Flags().StringVarP(&outputFormat, "output-format", "f", "table", "Output format: table, json, yaml, csv")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "Save results to file")
	cmd.Flags().BoolVar(&useOpik, "use-opik", false, "Sync datasets and experiments to Opik")

	cmd.MarkFlagRequired("agents")
	cmd.MarkFlagRequired("dataset")

	return cmd
}

// BenchmarkResult stores results for one agent
type BenchmarkResult struct {
	AgentName string                            `json:"agent_name" yaml:"agent_name"`
	RunID     string                            `json:"run_id" yaml:"run_id"`
	Summary   evaluation.EvaluationSummary      `json:"summary" yaml:"summary"`
	Opik      *evaluation.OpikExperimentSummary `json:"opik,omitempty" yaml:"opik,omitempty"`
}

// BenchmarkComparison stores comparison across multiple agents
type BenchmarkComparison struct {
	DatasetName string            `json:"dataset_name" yaml:"dataset_name"`
	Collection  string            `json:"collection" yaml:"collection"`
	Results     []BenchmarkResult `json:"results" yaml:"results"`
}

func runBenchmark(agentsStr, datasetPath, collection, outputFormat, outputFile string, useOpik bool) error {
	return runBenchmarkWithWriters(context.Background(), os.Stdout, os.Stderr, agentsStr, datasetPath, collection, outputFormat, outputFile, useOpik)
}

func runBenchmarkWithWriters(ctx context.Context, out, progress io.Writer, agentsStr, datasetPath, collection, outputFormat, outputFile string, useOpik bool) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if outputFormat != "table" && outputFormat != "json" && outputFormat != "yaml" && outputFormat != "csv" {
		return fmt.Errorf("unsupported benchmark format %q", outputFormat)
	}

	// Parse agent names
	agentNames := strings.Split(agentsStr, ",")
	for i := range agentNames {
		agentNames[i] = strings.TrimSpace(agentNames[i])
	}

	if len(agentNames) == 0 || strings.TrimSpace(agentsStr) == "" {
		fmt.Fprintf(progress, "Error: No agents specified\n")
		return fmt.Errorf("benchmark setup failed")
	}

	fmt.Fprintf(progress, "=== Agent Benchmark ===\n\n")
	fmt.Fprintf(progress, "Dataset: %s\n", datasetPath)
	fmt.Fprintf(progress, "Agents: %s\n", strings.Join(agentNames, ", "))
	if collection != "" {
		fmt.Fprintf(progress, "Collection: %s\n", collection)
	}
	fmt.Fprintln(progress)

	// Load dataset
	dataset, loadErr := loadDataset(datasetPath)
	if loadErr != nil {
		return loadErr
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Fprintf(progress, "Error: OPENAI_API_KEY environment variable is required\n")
		return fmt.Errorf("benchmark setup failed")
	}

	llmClient, err := llm.NewOpenAIClient(apiKey)
	if err != nil {
		fmt.Fprintf(progress, "Error creating LLM client: %v\n", err)
		return fmt.Errorf("benchmark setup failed")
	}

	// Run evaluation for each agent
	comparison := &BenchmarkComparison{
		DatasetName: dataset.Name,
		Collection:  collection,
		Results:     []BenchmarkResult{},
	}

	for _, agentName := range agentNames {
		fmt.Fprintf(progress, "Evaluating agent: %s\n", agentName)

		var provider evaluation.EvaluatorProvider
		if useOpik {
			provider, err = evaluation.CreateProvider(ctx, evaluation.ProviderTypeOpik, llmClient)
			if err != nil {
				fmt.Fprintf(progress, "  Warning: failed to create Opik provider: %v\n", err)
				fmt.Fprintf(progress, "  Falling back to local evaluators\n")
				provider = evaluation.NewLocalProvider(llmClient)
			}
		} else {
			provider = evaluation.NewLocalProvider(llmClient)
		}

		runner := evaluation.NewRunner(llmClient)
		runner.ProgressWriter = progress
		run, runErr := runner.RunEvaluationWithProvider(ctx, dataset, agentName, collection, provider)
		if opikProvider, ok := provider.(*evaluation.OpikProvider); ok {
			defer opikProvider.Shutdown(ctx)
		}
		if runErr != nil {
			fmt.Fprintf(progress, "  Error: %v\n", runErr)
			continue
		}

		if _, err := evaluation.SaveResults(run, "json"); err != nil {
			fmt.Fprintf(progress, "  Warning: failed to save results: %v\n", err)
		}

		result := BenchmarkResult{
			AgentName: agentName,
			RunID:     run.ID,
			Summary:   run.Summary,
		}
		if useOpik && provider.Name() == "opik" {
			sync, syncErr := evaluation.SyncEvaluationRunToOpik(ctx, dataset, run)
			if syncErr != nil {
				fmt.Fprintf(progress, "  Warning: failed to sync benchmark run to Opik: %v\n", syncErr)
			} else {
				result.Opik = &sync.Experiment
			}
		}

		comparison.Results = append(comparison.Results, result)
		fmt.Fprintln(progress)
	}

	// Display comparison
	if outputFormat == "json" || outputFormat == "yaml" {
		data, err := encodeBenchmark(comparison, outputFormat)
		if err != nil {
			return err
		}
		if _, err = out.Write(data); err != nil {
			return err
		}
	} else {
		displayBenchmarkResults(comparison, outputFormat)
	}

	// Save to file if requested
	if outputFile != "" {
		if err := saveBenchmarkResults(comparison, outputFile, outputFormat); err != nil {
			return err
		}
		fmt.Fprintf(progress, "Results saved to %s\n", outputFile)
	}
	return nil
}

func loadDatasetForBenchmark(datasetPath string) *evaluation.Dataset {
	// Try to load as named dataset first
	dataset, err := loadDataset(datasetPath)
	if err != nil {
		color.Red("Error loading dataset: %v\n", err)
		os.Exit(1)
	}
	return dataset
}

func displayBenchmarkResults(comparison *BenchmarkComparison, format string) {
	switch format {
	case "json":
		displayBenchmarkJSON(comparison)
	case "yaml":
		displayBenchmarkYAML(comparison)
	case "csv":
		displayBenchmarkCSV(comparison)
	default:
		displayBenchmarkTable(comparison)
	}
}

func displayBenchmarkTable(comparison *BenchmarkComparison) {
	color.Cyan("\n=== Benchmark Results ===\n\n")

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	// Header
	fmt.Fprintln(w, "AGENT\tPASS RATE\tACCURACY\tCITATION\tHALLUC.\tCONTEXT\tFAITHFUL\tAVG TIME")
	fmt.Fprintln(w, "-----\t---------\t--------\t--------\t-------\t-------\t--------\t--------")

	// Rows
	for _, result := range comparison.Results {
		s := result.Summary
		fmt.Fprintf(w, "%s\t%.1f%%\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\t%.0fms\n",
			result.AgentName,
			s.PassRate,
			s.AvgAccuracy,
			s.AvgCitation,
			s.AvgHallucination,
			s.AvgContextRelevance,
			s.AvgFaithfulness,
			s.AvgTime)
	}

	w.Flush()
	fmt.Println()

	// Find best performer
	if len(comparison.Results) > 1 {
		bestAgent := findBestAgent(comparison.Results)
		color.Green("Best overall: %s\n", bestAgent)
	}
}

func displayBenchmarkJSON(comparison *BenchmarkComparison) {
	data, err := encodeBenchmark(comparison, "json")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	_, _ = os.Stdout.Write(data)
}

func displayBenchmarkYAML(comparison *BenchmarkComparison) {
	data, err := encodeBenchmark(comparison, "yaml")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	_, _ = os.Stdout.Write(data)
}

func displayBenchmarkCSV(comparison *BenchmarkComparison) {
	// Header
	fmt.Println("Agent,Pass Rate,Accuracy,Citation,Hallucination,Context Relevance,Faithfulness,Avg Time (ms)")

	// Rows
	for _, result := range comparison.Results {
		s := result.Summary
		fmt.Printf("%s,%.1f,%.2f,%.2f,%.2f,%.2f,%.2f,%.0f\n",
			result.AgentName,
			s.PassRate,
			s.AvgAccuracy,
			s.AvgCitation,
			s.AvgHallucination,
			s.AvgContextRelevance,
			s.AvgFaithfulness,
			s.AvgTime)
	}
}

func encodeBenchmark(comparison *BenchmarkComparison, format string) ([]byte, error) {
	data, err := json.MarshalIndent(comparison, "", "  ")
	if err != nil {
		return nil, err
	}
	if format == "yaml" {
		var value interface{}
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return yaml.Marshal(value)
	}
	return append(data, '\n'), nil
}

func saveBenchmarkResults(comparison *BenchmarkComparison, path, format string) error {
	data, err := encodeBenchmark(comparison, format)
	if err != nil {
		return fmt.Errorf("encode benchmark: %w", err)
	}
	if err := os.MkdirAll(filepathDir(path), 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("save benchmark: %w", err)
	}
	return nil
}

func findBestAgent(results []BenchmarkResult) string {
	if len(results) == 0 {
		return ""
	}

	bestIdx := 0
	bestScore := calculateOverallScore(results[0].Summary)

	for i := 1; i < len(results); i++ {
		score := calculateOverallScore(results[i].Summary)
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}

	return results[bestIdx].AgentName
}

func calculateOverallScore(summary evaluation.EvaluationSummary) float64 {
	// Weighted average of key metrics
	return (summary.PassRate * 0.4) +
		(summary.AvgAccuracy * 100 * 0.25) +
		(summary.AvgFaithfulness * 100 * 0.20) +
		(summary.AvgContextRelevance * 100 * 0.15)
}

func filepathDir(path string) string {
	dir := filepath.Dir(path)
	if dir == "." {
		return "."
	}
	return dir
}
