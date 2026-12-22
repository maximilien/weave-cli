// SPDX-License-Identifier: MIT
// Copyright (c) 2025 dr.max

package schema

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/maximilien/weave-cli/src/pkg/agents"
	"github.com/maximilien/weave-cli/src/pkg/config"
	"github.com/maximilien/weave-cli/src/pkg/llm"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

var (
	collectionName string
	outputFile     string
	requirements   string
	maxSamples     int
	vdbType        string
	interactive    bool
	apply          bool
	globPattern    string
)

var suggestCmd = &cobra.Command{
	Use:   "suggest SOURCE",
	Short: "Suggest collection schema by analyzing sample documents",
	Long: `Analyze sample documents and suggest an optimal collection schema using AI.

The AI agent examines document structure, field types, content patterns, and
metadata to recommend a schema configuration tailored to your data.

Examples:
  # Analyze samples and output suggested schema
  weave schema suggest ./samples --collection docs --output schema.yaml

  # Interactive mode with AI explanations
  weave schema suggest ./samples --collection products --interactive

  # Include custom requirements
  weave schema suggest ./samples --collection articles \
    --requirements "Support multi-language search, enable date filtering" \
    --output articles-schema.yaml

  # Analyze specific file types
  weave schema suggest ./samples --glob "**/*.{pdf,md}" \
    --collection documentation --output docs-schema.yaml`,
	Args: cobra.ExactArgs(1),
	RunE: runSchemaSuggest,
}

func init() {
	suggestCmd.Flags().StringVar(&collectionName, "collection", "", "Target collection name (required)")
	suggestCmd.MarkFlagRequired("collection")

	suggestCmd.Flags().StringVar(&outputFile, "output", "", "Output file for schema (YAML format)")
	suggestCmd.Flags().StringVar(&requirements, "requirements", "", "Custom requirements for schema")
	suggestCmd.Flags().IntVar(&maxSamples, "max-samples", 50, "Maximum number of files to analyze")
	suggestCmd.Flags().StringVar(&vdbType, "vdb", "weaviate", "Target vector database type")
	suggestCmd.Flags().BoolVar(&interactive, "interactive", false, "Interactive mode with refinement")
	suggestCmd.Flags().BoolVar(&apply, "apply", false, "Create a new Weaviate collection after preview and confirmation")
	suggestCmd.Flags().StringVar(&applyDatabase, "apply-database", "", "Exact configured Weaviate database name for --apply")
	suggestCmd.Flags().StringVar(&applyConfig, "apply-config", "", "Explicit database configuration YAML for --apply")
	suggestCmd.Flags().StringVar(&globPattern, "glob", "", "Glob pattern for file filtering")
}

func runSchemaSuggest(cmd *cobra.Command, args []string) error {
	var target *config.VectorDBConfig
	if apply {
		if applyDatabase == "" || applyConfig == "" {
			return fmt.Errorf("--apply is unavailable without explicit targeting: provide --apply-database and --apply-config")
		}
		var err error
		target, err = loadApplyDatabase()
		if err != nil {
			return err
		}
		if vdbType != "weaviate" && vdbType != string(target.Type) {
			return fmt.Errorf("--vdb does not match selected application backend")
		}
	}

	source := args[0]
	parent := context.Background()
	if cmd != nil && cmd.Context() != nil {
		parent = cmd.Context()
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Minute)
	defer cancel()

	// Validate source path
	if _, err := os.Stat(source); err != nil {
		return fmt.Errorf("source path does not exist: %s", source)
	}

	// Load .env file if it exists (this ensures viper can access env vars from .env)
	_ = godotenv.Load()

	// Create LLM client - try environment variable first, then viper config
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		// Fallback to viper config (which loads from .env and config.yaml)
		apiKey = viper.GetString("OPENAI_API_KEY")
	}
	if apiKey == "" {
		return fmt.Errorf("OPENAI_API_KEY required for AI schema suggestion - set in .env file or environment")
	}

	llmClient, err := llm.NewOpenAIClient(apiKey)
	if err != nil {
		return fmt.Errorf("failed to create LLM client: %w", err)
	}

	// Scan for sample files
	fmt.Printf("🔍 Scanning for sample files in: %s\n", source)
	files, err := scanFiles(source, globPattern)
	if err != nil {
		return fmt.Errorf("failed to scan files: %w", err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no files found in source directory")
	}

	fmt.Printf("📊 Found %d sample files\n", len(files))

	// Create schema agent
	agent := agents.NewSchemaAgent(llmClient)

	// Prepare input
	input := &agents.SchemaAnalysisInput{
		SampleFiles:    files,
		CollectionName: collectionName,
		Requirements:   requirements,
		VDBType:        vdbType,
		MaxSamples:     maxSamples,
	}

	// Execute analysis
	fmt.Printf("🤖 Analyzing documents with AI...\n")
	result, err := agent.Execute(ctx, input)
	if err != nil {
		return fmt.Errorf("schema analysis failed: %w", err)
	}

	output, ok := result.(*agents.SchemaAnalysisOutput)
	if !ok {
		return fmt.Errorf("invalid output from schema agent")
	}

	output.Schema.CollectionName = collectionName
	// Display results
	displaySchemaAnalysis(output)

	var workflowInput io.Reader = os.Stdin
	if cmd != nil {
		workflowInput = cmd.InOrStdin()
	}
	workflowReader := bufio.NewReader(workflowInput)
	// Interactive refinement keeps the explicit target and all accepted constraints.
	if interactive {
		var writer io.Writer = os.Stdout
		if cmd != nil {
			writer = cmd.OutOrStdout()
		}

		for round := 0; round < 5; round++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			if _, err := fmt.Fprintln(writer, "Refinement requirements (blank to accept; up to 5 rounds):"); err != nil {
				return err
			}
			line, readErr := workflowReader.ReadString('\n')
			if readErr != nil && readErr != io.EOF {
				return fmt.Errorf("read refinement: %w", readErr)
			}
			if len(line) > 64*1024 {
				return fmt.Errorf("refinement input exceeds 64 KiB")
			}
			feedback := strings.TrimSpace(line)
			if feedback == "" {
				break
			}
			current, err := json.Marshal(output.Schema)
			if err != nil {
				return err
			}
			input.Requirements += "\nAdditional requirements: " + feedback
			refinedInput := *input
			refinedInput.Requirements += "\nRefine this current schema, retaining previous requirements: " + string(current)
			refined, err := agent.Execute(ctx, &refinedInput)
			if err != nil {
				return fmt.Errorf("schema refinement failed: %w", err)
			}
			output, ok = refined.(*agents.SchemaAnalysisOutput)
			if !ok || output == nil {
				return fmt.Errorf("invalid refinement output")
			}
			output.Schema.CollectionName = collectionName
			displaySchemaAnalysis(output)
		}
	}

	// Save to file
	if outputFile != "" {
		if err := saveSchemaToYAML(output.Schema, outputFile); err != nil {
			return fmt.Errorf("failed to save schema: %w", err)
		}
		fmt.Printf("\n✅ Schema saved to: %s\n", outputFile)
	}

	if apply {
		var writer io.Writer = os.Stdout
		if cmd != nil {
			writer = cmd.OutOrStdout()
		}
		return applyWeaviateSuggestion(ctx, target, output.Schema, workflowReader, writer)
	}

	return nil
}

// scanFiles scans directory for files matching pattern
func scanFiles(root string, pattern string) ([]string, error) {
	var files []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Apply glob pattern if specified
		if pattern != "" {
			matched, err := filepath.Match(pattern, filepath.Base(path))
			if err != nil {
				return err
			}
			if !matched {
				return nil
			}
		}

		// Include common document types
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".pdf" || ext == ".txt" || ext == ".md" || ext == ".json" || ext == ".yaml" || ext == ".yml" {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

// displaySchemaAnalysis displays the analysis results
func displaySchemaAnalysis(output *agents.SchemaAnalysisOutput) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Printf("📋 Schema Analysis for '%s'\n", output.Schema.CollectionName)
	fmt.Println(strings.Repeat("=", 60))

	fmt.Printf("\n🎯 Confidence: %.1f%%\n", output.Confidence*100)

	fmt.Printf("\n📝 Reasoning:\n%s\n", output.Reasoning)

	fmt.Printf("\n🔧 Suggested Schema:\n")
	fmt.Printf("   Collection: %s\n", output.Schema.CollectionName)
	fmt.Printf("   Vector Dimensions: %d\n", output.Schema.VectorDimensions)
	fmt.Printf("   Similarity Metric: %s\n", output.Schema.SimilarityMetric)

	if len(output.Schema.Fields) > 0 {
		fmt.Printf("\n📊 Fields (%d):\n", len(output.Schema.Fields))
		for _, field := range output.Schema.Fields {
			indexed := ""
			if field.Indexed {
				indexed = " [indexed]"
			}
			filterable := ""
			if field.Filterable {
				filterable = " [filterable]"
			}
			required := ""
			if field.Required {
				required = " [required]"
			}
			fmt.Printf("   • %-20s %s%s%s%s\n",
				field.Name,
				field.Type,
				indexed,
				filterable,
				required,
			)
			if field.Description != "" {
				fmt.Printf("     %s\n", field.Description)
			}
		}
	}

	if len(output.Schema.Indexes) > 0 {
		fmt.Printf("\n🔍 Indexes (%d):\n", len(output.Schema.Indexes))
		for _, index := range output.Schema.Indexes {
			fmt.Printf("   • %s (%s): %v\n", index.Name, index.Type, index.Fields)
		}
	}

	if len(output.Warnings) > 0 {
		fmt.Printf("\n⚠️  Warnings:\n")
		for _, warning := range output.Warnings {
			fmt.Printf("   • %s\n", warning)
		}
	}

	if len(output.FieldAnalysis) > 0 {
		fmt.Printf("\n📈 Field Analysis:\n")
		for _, fa := range output.FieldAnalysis {
			fmt.Printf("   • %s (frequency: %.1f%%, cardinality: %d)\n",
				fa.Name,
				fa.Frequency*100,
				fa.Cardinality,
			)
			fmt.Printf("     %s\n", fa.Reasoning)
		}
	}

	if len(output.Alternatives) > 0 {
		fmt.Printf("\n🔄 Alternative Schemas Available: %d\n", len(output.Alternatives))
	}

	// Display chunking recommendations
	if output.ChunkingAdvice != nil {
		fmt.Printf("\n📏 Chunking Recommendations:\n")
		fmt.Printf("   Recommended Size: %d characters (~%d tokens)\n",
			output.ChunkingAdvice.RecommendedSize,
			output.ChunkingAdvice.RecommendedSize/4)
		fmt.Printf("   Size Range: %d - %d characters\n",
			output.ChunkingAdvice.MinSize,
			output.ChunkingAdvice.MaxSize)
		fmt.Printf("   Overlap Size: %d characters (~%.0f%%)\n",
			output.ChunkingAdvice.OverlapSize,
			float64(output.ChunkingAdvice.OverlapSize)/float64(output.ChunkingAdvice.RecommendedSize)*100)
		fmt.Printf("   Document Type: %s\n", output.ChunkingAdvice.DocumentType)
		fmt.Printf("\n   💡 Reasoning:\n   %s\n", output.ChunkingAdvice.Reasoning)

		if len(output.ChunkingAdvice.Considerations) > 0 {
			fmt.Printf("\n   📝 Considerations:\n")
			for _, consideration := range output.ChunkingAdvice.Considerations {
				fmt.Printf("      • %s\n", consideration)
			}
		}
	}

	fmt.Println(strings.Repeat("=", 60))
}

// saveSchemaToYAML saves schema configuration to YAML file
func saveSchemaToYAML(schema agents.SchemaConfig, filename string) error {
	data, err := yaml.Marshal(schema)
	if err != nil {
		return fmt.Errorf("failed to marshal schema to YAML: %w", err)
	}

	// Add comment header
	header := fmt.Sprintf(`# Vector Database Schema Configuration
# Generated by Weave CLI at %s
# Collection: %s

`, time.Now().Format(time.RFC3339), schema.CollectionName)

	content := header + string(data)

	if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
