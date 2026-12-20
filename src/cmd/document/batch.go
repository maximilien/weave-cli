// SPDX-License-Identifier: MIT
// Copyright (c) 2025 dr.max

package document

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/maximilien/weave-cli/src/cmd/utils"
	"github.com/maximilien/weave-cli/src/pkg/atomicfile"
	"github.com/maximilien/weave-cli/src/pkg/config"
	"github.com/maximilien/weave-cli/src/pkg/contextwait"
	"github.com/spf13/cobra"
)

// Exit codes for CI/CD integration
const (
	ExitSuccess         = 0 // All documents ingested successfully
	ExitPartialFailure  = 1 // Some errors, but majority succeeded
	ExitCompleteFailure = 2 // Critical error, no documents ingested or majority failed
)

// ProcessedFileStatus represents the status of a processed file
type ProcessedFileStatus struct {
	Identity         string    `json:"identity,omitempty"`
	FilePath         string    `json:"file_path"`
	ProcessedAt      time.Time `json:"processed_at"`
	Success          bool      `json:"success"`
	Error            string    `json:"error,omitempty"`
	TextChunks       int       `json:"text_chunks"`
	Images           int       `json:"images"`
	ProcessingTimeMs int64     `json:"processing_time_ms"`
	FileSize         int64     `json:"file_size"`
	RetryCount       int       `json:"retry_count"`
	ChunksFailed     int       `json:"chunks_failed,omitempty"`
	ImagesFailed     int       `json:"images_failed,omitempty"`
}

// BatchProgress tracks overall batch processing progress
type BatchProgress struct {
	TotalFiles         int
	ProcessedFiles     int
	SuccessFiles       int
	FailedFiles        int
	SkippedFiles       int
	TotalChunks        int
	TotalImages        int
	FailedChunks       int // Failed document chunks across all files
	FailedImages       int // Failed image documents across all files
	StartTime          time.Time
	EstimatedRemaining time.Duration
	CurrentFile        string
}

// BatchReport represents the full batch processing report for JSON output
type BatchReport struct {
	Status        string                `json:"status"` // success, partial, failure
	StartTime     string                `json:"start_time"`
	EndTime       string                `json:"end_time"`
	DurationSecs  float64               `json:"duration_seconds"`
	Files         BatchFileStats        `json:"files"`
	Documents     BatchDocStats         `json:"documents"`
	Performance   BatchPerformanceStats `json:"performance"`
	Configuration BatchConfigInfo       `json:"configuration"`
	Errors        []BatchErrorInfo      `json:"errors"`
	ExitCode      int                   `json:"exit_code"`
}

// BatchFileStats contains file processing statistics
type BatchFileStats struct {
	Scanned   int `json:"scanned"`
	Processed int `json:"processed"`
	Skipped   int `json:"skipped"`
	Failed    int `json:"failed"`
}

// BatchDocStats contains document processing statistics
type BatchDocStats struct {
	Created int `json:"created"`
	Failed  int `json:"failed"`
}

// BatchPerformanceStats contains performance metrics
type BatchPerformanceStats struct {
	ThroughputFilesPerSec float64 `json:"throughput_files_per_sec"`
	ThroughputDocsPerSec  float64 `json:"throughput_docs_per_sec"`
}

// BatchConfigInfo contains batch configuration
type BatchConfigInfo struct {
	Collection string `json:"collection"`
	VDBType    string `json:"vdb_type"`
	BatchSize  int    `json:"batch_size"`
	Workers    int    `json:"workers"`
}

// BatchErrorInfo contains error details
type BatchErrorInfo struct {
	File      string `json:"file"`
	Error     string `json:"error"`
	Timestamp string `json:"timestamp"`
}

// BatchCmd represents the batch command
var BatchCmd = &cobra.Command{
	Use:     "batch",
	Aliases: []string{"b"},
	Short:   "Batch create documents from a directory",
	Long: `Batch create documents from all files in a directory.

Supported file types:
- Text files (.txt, .md, .json, etc.)
- Image files (.jpg, .jpeg, .png, .gif, etc.)
- PDF files (.pdf) with text and image extraction

Features:
- Parallel processing with --parallel flag
- Automatic retry on failure with --retry flag
- Skip already processed files (tracks in .processed files)
- Visual progress indicators with emojis and colors
- Time estimation and progress tracking
- Optional CSV report generation with --create-report

Examples:
  weave docs batch --directory ./docs --collection MyCollection
  weave docs batch --dir ./docs --collection MyCollection --parallel 3
  weave docs batch --dir ./docs --collection MyCollection --create-report
  weave docs batch --dir ./docs --collection MyCollection --retry 3 --parallel 5`,
	Run: runBatchCreate,
}

func init() {
	// BatchCmd is registered in document.go, not here
	// This allows it to be a direct subcommand of 'docs'

	// Required flags
	BatchCmd.Flags().StringP("directory", "d", "", "Directory containing documents to process (required)")
	BatchCmd.Flags().StringP("collection", "c", "", "Collection name for documents (required)")
	if err := BatchCmd.MarkFlagRequired("directory"); err != nil {
		panic(fmt.Sprintf("failed to mark 'directory' flag as required: %v", err))
	}
	if err := BatchCmd.MarkFlagRequired("collection"); err != nil {
		panic(fmt.Sprintf("failed to mark 'collection' flag as required: %v", err))
	}

	// Processing options
	BatchCmd.Flags().IntP("parallel", "p", 1, "Number of parallel workers (default: 1)")
	BatchCmd.Flags().Int("retry", 2, "Number of retry attempts for failed documents (default: 2)")
	BatchCmd.Flags().IntP("chunk-size", "s", 5000, "Chunk size for text content (default: 5000 characters)")

	// PDF-specific options
	BatchCmd.Flags().String("image-collection", "", "Collection name for extracted PDF images (default: same as main collection)")
	BatchCmd.Flags().Bool("skip-small-images", true, "Skip small images when extracting from PDFs (default: true)")
	BatchCmd.Flags().Int("min-image-size", 5120, "Minimum image size in bytes (default: 5120 = 5KB)")
	BatchCmd.Flags().Int("batch-size", 10, "Number of images to process before pausing for memory cleanup (default: 10)")

	// Reporting options
	BatchCmd.Flags().String("create-report", "", "Create a new CSV report of processing results (default: batch-report.csv)")
	BatchCmd.Flags().Bool("force-reprocess", false, "Force reprocess all files, ignore .processed files (default: false)")
	BatchCmd.Flags().Bool("json", false, "Output in JSON format")

	// Incremental ingestion options (CI/CD)
	BatchCmd.Flags().String("since", "", "Only process files modified since duration (e.g., '24h', '7d', '1w')")
	BatchCmd.Flags().Bool("skip-existing", false, "Skip files that already exist in VDB based on metadata.source_file")
}

func runBatchCreate(cmd *cobra.Command, args []string) {
	// Get flags
	directory, _ := cmd.Flags().GetString("directory")
	collectionName, _ := cmd.Flags().GetString("collection")
	parallel, _ := cmd.Flags().GetInt("parallel")
	retryCount, _ := cmd.Flags().GetInt("retry")
	chunkSize, _ := cmd.Flags().GetInt("chunk-size")
	imageCollection, _ := cmd.Flags().GetString("image-collection")
	skipSmallImages, _ := cmd.Flags().GetBool("skip-small-images")
	minImageSize, _ := cmd.Flags().GetInt("min-image-size")
	batchSize, _ := cmd.Flags().GetInt("batch-size")
	createReport, _ := cmd.Flags().GetString("create-report")
	forceReprocess, _ := cmd.Flags().GetBool("force-reprocess")
	jsonOutput, _ := cmd.Flags().GetBool("json")
	since, _ := cmd.Flags().GetString("since")
	skipExisting, _ := cmd.Flags().GetBool("skip-existing")

	// Validate directory
	if _, err := os.Stat(directory); os.IsNotExist(err) {
		utils.PrintError(fmt.Sprintf("Directory not found: %s", directory))
		os.Exit(1)
	}

	// Load configuration
	cfg, err := utils.LoadConfigWithInteractiveHelp()
	if err != nil {
		// Error already formatted and displayed by LoadConfigWithInteractiveHelp
		os.Exit(1)
	}

	// Get selected databases
	selection, err := utils.GetSelectedVectorDBs(cmd, cfg)
	if err != nil {
		utils.PrintError(fmt.Sprintf("Failed to get database selection: %v", err))
		os.Exit(1)
	}

	parent := context.Background()
	if cmd != nil && cmd.Context() != nil {
		parent = cmd.Context()
	}
	ctx, cancel := signal.NotifyContext(parent, os.Interrupt)
	defer cancel()

	// Smart database selection for single-database operations
	dbConfig := utils.HandleSingleDatabaseSelection(ctx, selection, cfg, collectionName, fmt.Sprintf("weave docs batch --directory %s --collection %s", directory, collectionName))

	// Default report path
	if createReport == "" && cmd.Flags().Lookup("create-report").Changed {
		createReport = "batch-report.csv"
	}

	// Print batch configuration
	printBatchConfiguration(directory, collectionName, parallel, retryCount, chunkSize, imageCollection, skipSmallImages, minImageSize, batchSize, createReport)

	// Scan directory for files
	files, err := scanDirectory(directory)
	if err != nil {
		utils.PrintError(fmt.Sprintf("Failed to scan directory: %v", err))
		os.Exit(1)
	}

	if len(files) == 0 {
		utils.PrintWarning("No supported files found in directory")
		return
	}

	utils.PrintInfo(fmt.Sprintf("Found %d file(s) to process", len(files)))
	fmt.Println()

	// Apply --since filter if specified
	if since != "" {
		duration, err := parseSinceDuration(since)
		if err != nil {
			utils.PrintError(fmt.Sprintf("Invalid --since duration: %v", err))
			os.Exit(ExitCompleteFailure)
		}
		filesBeforeFilter := len(files)
		files = filterFilesBySince(files, duration)
		filteredCount := filesBeforeFilter - len(files)
		if filteredCount > 0 {
			utils.PrintInfo(fmt.Sprintf("Filtered %d file(s) by --since %s", filteredCount, since))
		}

		if len(files) == 0 {
			utils.PrintWarning(fmt.Sprintf("No files modified within %s", since))
			return
		}
	}

	// Filter out already processed files unless force-reprocess is enabled
	var filesToProcess []string
	if forceReprocess {
		filesToProcess = files
		utils.PrintInfo("Force reprocess enabled - processing all files")
	} else {
		filesToProcess, err = filterProcessedFiles(files, batchIdentitySettings{dbConfig, collectionName, chunkSize, imageCollection, skipSmallImages, minImageSize})
		if err != nil {
			utils.PrintError(err.Error())
			os.Exit(ExitCompleteFailure)
			return
		}
		skippedCount := len(files) - len(filesToProcess)
		if skippedCount > 0 {
			utils.PrintInfo(fmt.Sprintf("Skipping %d already processed file(s)", skippedCount))
		}
	}

	// Note: --skip-existing would require VDB query to check for existing documents
	// This is a more complex feature that requires collection document listing
	// For now, we rely on .processed files for duplicate detection
	if skipExisting {
		utils.PrintWarning("--skip-existing flag noted (currently relies on .processed files)")
	}

	if len(filesToProcess) == 0 {
		utils.PrintSuccess("All files already processed! Use --force-reprocess to reprocess.")
		return
	}

	fmt.Println()
	utils.PrintInfo(fmt.Sprintf("Processing %d file(s)...", len(filesToProcess)))
	fmt.Println()

	// Track total files scanned and skipped
	totalScanned := len(files)
	skippedFiles := len(files) - len(filesToProcess)

	// Initialize batch progress
	progress := &BatchProgress{
		TotalFiles:     len(filesToProcess),
		ProcessedFiles: 0,
		SuccessFiles:   0,
		FailedFiles:    0,
		SkippedFiles:   skippedFiles,
		TotalChunks:    0,
		TotalImages:    0,
		StartTime:      time.Now(),
	}

	// Process files
	processedStatuses := processBatchFiles(ctx, dbConfig, filesToProcess, collectionName, parallel, retryCount, chunkSize, imageCollection, skipSmallImages, minImageSize, batchSize, progress)

	// Get VDB type for report
	vdbType := string(dbConfig.Type)

	// Build batch report
	report := BuildBatchReport(progress, processedStatuses, totalScanned, collectionName, vdbType, batchSize, parallel)

	if ctx.Err() != nil {
		report.ExitCode = ExitPartialFailure
		report.Status = "canceled"
		report.Errors = append(report.Errors, BatchErrorInfo{Error: ctx.Err().Error(), Timestamp: time.Now().Format(time.RFC3339)})
	}

	// Output results
	if jsonOutput {
		// Output JSON report
		jsonData, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			utils.PrintError(fmt.Sprintf("Failed to marshal JSON report: %v", err))
			os.Exit(ExitCompleteFailure)
		}
		fmt.Println(string(jsonData))
	} else {
		// Print traditional summary
		fmt.Println()
		printBatchSummary(progress, processedStatuses)

		// Write CSV report if requested
		if createReport != "" {
			if err := writeBatchReport(createReport, processedStatuses); err != nil {
				utils.PrintWarning(fmt.Sprintf("Failed to write batch report: %v", err))
			} else {
				utils.PrintSuccess(fmt.Sprintf("Batch report written to: %s", createReport))
			}
		}
	}

	// Exit with appropriate code for CI/CD integration
	os.Exit(report.ExitCode)
}

// scanDirectory scans directory for supported files
func scanDirectory(directory string) ([]string, error) {
	var files []string
	supportedExts := map[string]bool{
		".txt": true, ".md": true, ".json": true, ".yaml": true, ".yml": true,
		".pdf": true,
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".bmp": true, ".webp": true,
	}

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if supportedExts[ext] {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}

// parseSinceDuration parses duration strings like "24h", "7d", "1w"
func parseSinceDuration(since string) (time.Duration, error) {
	if since == "" {
		return 0, nil
	}

	// Handle common suffixes
	if strings.HasSuffix(since, "d") {
		// Days
		days := strings.TrimSuffix(since, "d")
		d, err := time.ParseDuration(days + "h")
		if err != nil {
			return 0, fmt.Errorf("invalid duration format: %s", since)
		}
		return d * 24, nil
	} else if strings.HasSuffix(since, "w") {
		// Weeks
		weeks := strings.TrimSuffix(since, "w")
		w, err := time.ParseDuration(weeks + "h")
		if err != nil {
			return 0, fmt.Errorf("invalid duration format: %s", since)
		}
		return w * 24 * 7, nil
	}

	// Try standard Go duration parsing (handles "h", "m", "s")
	return time.ParseDuration(since)
}

// filterFilesBySince filters files modified within the given duration
func filterFilesBySince(files []string, duration time.Duration) []string {
	if duration == 0 {
		return files
	}

	cutoffTime := time.Now().Add(-duration)
	var filtered []string

	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			continue
		}

		if info.ModTime().After(cutoffTime) {
			filtered = append(filtered, file)
		}
	}

	return filtered
}

// processBatchFiles processes files in parallel
func processBatchFiles(ctx context.Context, dbConfig *config.VectorDBConfig, files []string, collectionName string, parallel int, retryCount int, chunkSize int, imageCollection string, skipSmallImages bool, minImageSize int, batchSize int, progress *BatchProgress) []ProcessedFileStatus {
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([]ProcessedFileStatus, 0, len(files))

	// Create worker pool
	fileChan := make(chan string, len(files))
	for _, file := range files {
		fileChan <- file
	}
	close(fileChan)

	// Start workers
	for i := 0; i < parallel; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for file := range fileChan {
				if ctx.Err() != nil {
					return
				}
				status := processFileWithRetry(ctx, dbConfig, file, collectionName, retryCount, chunkSize, imageCollection, skipSmallImages, minImageSize, batchSize, progress, &mu)
				mu.Lock()
				results = append(results, status)
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()
	return results
}

// processFileWithRetry processes a single file with retry logic
func processFileWithRetry(ctx context.Context, dbConfig *config.VectorDBConfig, filePath string, collectionName string, maxRetries int, chunkSize int, imageCollection string, skipSmallImages bool, minImageSize int, batchSize int, progress *BatchProgress, mu *sync.Mutex) ProcessedFileStatus {
	if err := ctx.Err(); err != nil {
		return ProcessedFileStatus{FilePath: filePath, Error: err.Error()}
	}
	startTime := time.Now()
	fileInfo, _ := os.Stat(filePath)
	var fileSize int64
	if fileInfo != nil {
		fileSize = fileInfo.Size()
	}

	status := ProcessedFileStatus{
		FilePath:   filePath,
		FileSize:   fileSize,
		RetryCount: 0,
	}

	identity, identityErr := batchFileIdentity(filePath, batchIdentitySettings{dbConfig, collectionName, chunkSize, imageCollection, skipSmallImages, minImageSize})
	if identityErr != nil {
		status.Error = fmt.Sprintf("cannot fingerprint source: %v", identityErr)
		updateProgress(progress, &status, mu)
		return status
	}
	status.Identity = identity

	// Update current file in progress (thread-safe)
	mu.Lock()
	progress.CurrentFile = filepath.Base(filePath)
	mu.Unlock()

	// Try processing with retries
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			lastErr = err
			break
		}
		status.RetryCount = attempt

		// Create temporary report for this file
		tempReport := &utils.ProcessingReport{
			FilePath:   filePath,
			Collection: collectionName,
			Timestamp:  time.Now(),
			TextChunks: []utils.ChunkReport{},
			Images:     []utils.ImageReport{},
			ReportPath: "",
			ReportMode: "",
		}

		err := utils.CreateDocument(ctx, dbConfig, collectionName, filePath, chunkSize, imageCollection, skipSmallImages, minImageSize, batchSize, 2000, "", "", "", 1, false, tempReport)
		status.TextChunks, status.Images, status.ChunksFailed, status.ImagesFailed = 0, 0, 0, 0
		for _, chunk := range tempReport.TextChunks {
			if chunk.Success {
				status.TextChunks++
			} else {
				status.ChunksFailed++
			}
		}
		for _, image := range tempReport.Images {
			if image.Success {
				status.Images++
			} else {
				status.ImagesFailed++
			}
		}

		if ctx.Err() != nil {
			err = ctx.Err()
		}
		if err == nil {
			// Success
			status.Success = true
			status.ProcessedAt = time.Now()
			status.ProcessingTimeMs = time.Since(startTime).Milliseconds()

			persistBatchStatus(filePath, &status)
			updateProgress(progress, &status, mu)
			if status.Success {
				printFileSuccess(filePath, &status, progress)
			} else {
				printFileFailure(filePath, &status, progress)
			}

			return status
		}

		lastErr = err
		if status.TextChunks > 0 || status.Images > 0 {
			break
		} // Retrying partial writes could duplicate documents.
		if attempt < maxRetries {
			if waitErr := contextwait.Wait(ctx, time.Duration(attempt+1)*time.Second); waitErr != nil {
				lastErr = waitErr
				break
			}
		}
	}

	// All attempts failed
	status.Success = false
	status.Error = lastErr.Error()
	status.ProcessedAt = time.Now()
	status.ProcessingTimeMs = time.Since(startTime).Milliseconds()

	persistBatchStatus(filePath, &status)
	updateProgress(progress, &status, mu)
	printFileFailure(filePath, &status, progress)

	return status
}

// persistBatchStatus makes persistence failure part of the file outcome before aggregation.
func persistBatchStatus(path string, status *ProcessedFileStatus) {
	if err := saveProcessedStatus(path+".processed", status); err != nil {
		status.Success = false
		if status.Error != "" {
			status.Error += "; "
		}
		status.Error += fmt.Sprintf("failed to save ingestion state: %v; database writes may already exist; reconcile before retrying", err)
	}
}

// updateProgress updates the batch progress (thread-safe)
func updateProgress(progress *BatchProgress, status *ProcessedFileStatus, mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()

	progress.ProcessedFiles++
	if status.Success {
		progress.SuccessFiles++
		progress.TotalChunks += status.TextChunks
		progress.TotalImages += status.Images
	} else {
		progress.FailedFiles++
	}

	// Track failed documents (even for partially successful files)
	progress.FailedChunks += status.ChunksFailed
	progress.FailedImages += status.ImagesFailed

	// Update time estimation
	if progress.ProcessedFiles > 0 {
		elapsed := time.Since(progress.StartTime)
		avgTimePerFile := elapsed / time.Duration(progress.ProcessedFiles)
		remainingFiles := progress.TotalFiles - progress.ProcessedFiles
		progress.EstimatedRemaining = avgTimePerFile * time.Duration(remainingFiles)
	}
}

// printFileSuccess prints a success message for a processed file
func printFileSuccess(filePath string, status *ProcessedFileStatus, progress *BatchProgress) {
	fileName := filepath.Base(filePath)
	fileType := getFileType(filePath)

	green := color.New(color.FgGreen).SprintFunc()
	cyan := color.New(color.FgCyan).SprintFunc()

	var emoji string
	switch fileType {
	case "pdf":
		emoji = "📄"
	case "image":
		emoji = "🖼️"
	default:
		emoji = "📝"
	}

	msg := fmt.Sprintf("%s %s [%d/%d] %s", emoji, green("✓"), progress.ProcessedFiles, progress.TotalFiles, fileName)

	// Add details
	details := []string{}
	if status.TextChunks > 0 {
		details = append(details, fmt.Sprintf("%d chunks", status.TextChunks))
	}
	if status.Images > 0 {
		details = append(details, fmt.Sprintf("%d images", status.Images))
	}
	if len(details) > 0 {
		msg += fmt.Sprintf(" (%s)", strings.Join(details, ", "))
	}

	// Add timing
	msg += cyan(fmt.Sprintf(" - %.2fs", float64(status.ProcessingTimeMs)/1000))

	// Add ETA if available
	if progress.EstimatedRemaining > 0 {
		msg += cyan(fmt.Sprintf(" - ETA: %s", formatDuration(progress.EstimatedRemaining)))
	}

	fmt.Println(msg)
}

// printFileFailure prints a failure message for a processed file
func printFileFailure(filePath string, status *ProcessedFileStatus, progress *BatchProgress) {
	fileName := filepath.Base(filePath)
	red := color.New(color.FgRed).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()

	msg := fmt.Sprintf("❌ %s [%d/%d] %s", red("✗"), progress.ProcessedFiles, progress.TotalFiles, fileName)
	msg += yellow(fmt.Sprintf(" - %s", status.Error))

	if status.RetryCount > 0 {
		msg += yellow(fmt.Sprintf(" (after %d retries)", status.RetryCount))
	}

	fmt.Println(msg)
}

// getFileType determines file type from extension
func getFileType(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".pdf":
		return "pdf"
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp":
		return "image"
	default:
		return "text"
	}
}

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	} else if d < time.Hour {
		return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
}

// printBatchConfiguration prints the batch processing configuration
func printBatchConfiguration(directory, collection string, parallel, retry, chunkSize int, imageCollection string, skipSmallImages bool, minImageSize, batchSize int, reportPath string) {
	blue := color.New(color.FgBlue, color.Bold).SprintFunc()
	cyan := color.New(color.FgCyan).SprintFunc()

	fmt.Println(blue("Batch Processing Configuration:"))
	fmt.Printf("  Directory:        %s\n", cyan(directory))
	fmt.Printf("  Collection:       %s\n", cyan(collection))
	fmt.Printf("  Parallel workers: %s\n", cyan(fmt.Sprintf("%d", parallel)))
	fmt.Printf("  Retry attempts:   %s\n", cyan(fmt.Sprintf("%d", retry)))
	fmt.Printf("  Chunk size:       %s\n", cyan(fmt.Sprintf("%d chars", chunkSize)))

	if imageCollection != "" {
		fmt.Printf("  Image collection: %s\n", cyan(imageCollection))
	}

	fmt.Printf("  PDF options:\n")
	fmt.Printf("    Skip small images: %s\n", cyan(fmt.Sprintf("%v", skipSmallImages)))
	fmt.Printf("    Min image size:    %s\n", cyan(fmt.Sprintf("%d bytes", minImageSize)))
	fmt.Printf("    Batch size:        %s\n", cyan(fmt.Sprintf("%d", batchSize)))

	if reportPath != "" {
		fmt.Printf("  Report path:      %s\n", cyan(reportPath))
	}

	fmt.Println()
}

// printBatchSummary prints the final batch processing summary
func printBatchSummary(progress *BatchProgress, statuses []ProcessedFileStatus) {
	blue := color.New(color.FgBlue, color.Bold).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()

	elapsed := time.Since(progress.StartTime)

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println(blue("Batch Processing Summary"))
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Total files:      %d\n", progress.TotalFiles)
	fmt.Printf("Successful:       %s\n", green(fmt.Sprintf("%d", progress.SuccessFiles)))
	fmt.Printf("Failed:           %s\n", red(fmt.Sprintf("%d", progress.FailedFiles)))
	fmt.Printf("Text chunks:      %d\n", progress.TotalChunks)
	fmt.Printf("Images extracted: %d\n", progress.TotalImages)
	fmt.Printf("Total time:       %s\n", formatDuration(elapsed))

	if progress.ProcessedFiles > 0 {
		avgTime := elapsed / time.Duration(progress.ProcessedFiles)
		fmt.Printf("Avg time/file:    %s\n", formatDuration(avgTime))
	}

	// List failed files if any
	if progress.FailedFiles > 0 {
		fmt.Println()
		fmt.Println(yellow("Failed files:"))
		for _, status := range statuses {
			if !status.Success {
				fmt.Printf("  - %s: %s\n", filepath.Base(status.FilePath), status.Error)
			}
		}
	}

	fmt.Println(strings.Repeat("=", 60))
}

// saveProcessedStatus saves the processed status to a .processed file
func saveProcessedStatus(filePath string, status *ProcessedFileStatus) error {
	data, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(filePath, data, 0644)
}

// DetermineExitCode determines the exit code based on batch results
func DetermineExitCode(progress *BatchProgress, totalScanned int) int {
	// No files processed
	if progress.ProcessedFiles == 0 {
		return ExitCompleteFailure
	}

	// All succeeded
	if progress.FailedFiles == 0 {
		return ExitSuccess
	}

	// Calculate failure rate
	totalFiles := progress.ProcessedFiles
	failureRate := float64(progress.FailedFiles) / float64(totalFiles)

	// More than 50% failed
	if failureRate > 0.5 {
		return ExitCompleteFailure
	}

	// Some failures but majority succeeded
	return ExitPartialFailure
}

// BuildBatchReport builds a comprehensive batch report for JSON output
func BuildBatchReport(progress *BatchProgress, statuses []ProcessedFileStatus, totalScanned int, collectionName string, vdbType string, batchSize int, workers int) *BatchReport {
	endTime := time.Now()
	duration := endTime.Sub(progress.StartTime)
	exitCode := DetermineExitCode(progress, totalScanned)

	// Determine status
	status := "success"
	if exitCode == ExitPartialFailure {
		status = "partial"
	} else if exitCode == ExitCompleteFailure {
		status = "failure"
	}

	// Calculate performance metrics
	throughputFilesPerSec := 0.0
	throughputDocsPerSec := 0.0
	if duration.Seconds() > 0 {
		throughputFilesPerSec = float64(progress.ProcessedFiles) / duration.Seconds()
		throughputDocsPerSec = float64(progress.TotalChunks) / duration.Seconds()
	}

	// Collect errors
	errors := []BatchErrorInfo{}
	for _, s := range statuses {
		if !s.Success {
			errors = append(errors, BatchErrorInfo{
				File:      filepath.Base(s.FilePath),
				Error:     s.Error,
				Timestamp: s.ProcessedAt.Format(time.RFC3339),
			})
		}
	}

	report := &BatchReport{
		Status:       status,
		StartTime:    progress.StartTime.Format(time.RFC3339),
		EndTime:      endTime.Format(time.RFC3339),
		DurationSecs: duration.Seconds(),
		Files: BatchFileStats{
			Scanned:   totalScanned,
			Processed: progress.ProcessedFiles,
			Skipped:   progress.SkippedFiles,
			Failed:    progress.FailedFiles,
		},
		Documents: BatchDocStats{
			Created: progress.TotalChunks + progress.TotalImages,
			Failed:  progress.FailedChunks + progress.FailedImages,
		},
		Performance: BatchPerformanceStats{
			ThroughputFilesPerSec: throughputFilesPerSec,
			ThroughputDocsPerSec:  throughputDocsPerSec,
		},
		Configuration: BatchConfigInfo{
			Collection: collectionName,
			VDBType:    vdbType,
			BatchSize:  batchSize,
			Workers:    workers,
		},
		Errors:   errors,
		ExitCode: exitCode,
	}

	return report
}

// loadProcessedStatus loads the processed status from a .processed file
func loadProcessedStatus(filePath string) (*ProcessedFileStatus, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	var status ProcessedFileStatus
	err = json.Unmarshal(data, &status)
	return &status, err
}

// writeBatchReport writes a CSV report of all processed files
func writeBatchReport(reportPath string, statuses []ProcessedFileStatus) error {
	// Use existing CSV writing infrastructure from utils
	file, err := os.Create(reportPath)
	if err != nil {
		return fmt.Errorf("failed to create report file: %w", err)
	}
	defer file.Close()

	// Write header
	header := "Timestamp,File,Status,TextChunks,Images,ProcessingTimeMs,FileSize,RetryCount,ChunksFailed,ImagesFailed,Error\n"
	if _, err := file.WriteString(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Write each status
	for _, status := range statuses {
		statusStr := "success"
		if !status.Success {
			statusStr = "failed"
		}

		line := fmt.Sprintf("%s,%s,%s,%d,%d,%d,%d,%d,%d,%d,%s\n",
			status.ProcessedAt.Format("2006-01-02 15:04:05"),
			filepath.Base(status.FilePath),
			statusStr,
			status.TextChunks,
			status.Images,
			status.ProcessingTimeMs,
			status.FileSize,
			status.RetryCount,
			status.ChunksFailed,
			status.ImagesFailed,
			status.Error,
		)

		if _, err := file.WriteString(line); err != nil {
			return fmt.Errorf("failed to write status line: %w", err)
		}
	}

	return nil
}
