// SPDX-License-Identifier: MIT
// Copyright (c) 2025 dr.max

package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/fatih/color"
	backupcmd "github.com/maximilien/weave-cli/src/cmd/backup"
	chunkingcmd "github.com/maximilien/weave-cli/src/cmd/chunking"
	configcmd "github.com/maximilien/weave-cli/src/cmd/config"
	mcpcmd "github.com/maximilien/weave-cli/src/cmd/mcp"
	pipelinecmd "github.com/maximilien/weave-cli/src/cmd/pipeline"
	schemacmd "github.com/maximilien/weave-cli/src/cmd/schema"
	servecmd "github.com/maximilien/weave-cli/src/cmd/serve"
	statscmd "github.com/maximilien/weave-cli/src/cmd/stats"
	vdbcmd "github.com/maximilien/weave-cli/src/cmd/vdb"
	"github.com/maximilien/weave-cli/src/pkg/config"
	"github.com/maximilien/weave-cli/src/pkg/health"
	"github.com/maximilien/weave-cli/src/pkg/logging"
	"github.com/maximilien/weave-cli/src/pkg/repl"
	"github.com/maximilien/weave-cli/src/pkg/server"
	"github.com/maximilien/weave-cli/src/pkg/version"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile        string
	envFile        string
	noColor        bool
	noTruncate     bool
	noTips         bool
	jsonOutput     bool
	quietConfig    bool
	vectorDBType   string
	weaviateAPIKey string
	weaviateURL    string
	timeout        string
	noConfirm      bool
	queryStrings   string
	logLevel       string
	logFormat      string
	logFile        string

	// Metrics server flags
	enableMetrics bool
	metricsPort   int

	// REPL MCP flags
	mcpServerURL string
	mcpTransport string
	mcpTimeout   int

	// Vector database type flags
	useWeaviate        bool
	useWeaviateLocal   bool
	useWeaviateCloud   bool
	useSupabase        bool
	useSupabaseLocal   bool
	useSupabaseCloud   bool
	useMongoDB         bool
	useMongoDBLocal    bool
	useMongoDBCloud    bool
	useMilvusLocal     bool
	useMilvusCloud     bool
	useChromaLocal     bool
	useChromaCloud     bool
	useQdrantLocal     bool
	useQdrantCloud     bool
	useNeo4jLocal      bool
	useNeo4jCloud      bool
	useOpenSearchLocal bool
	useOpenSearchCloud bool
	useMock            bool
	useAll             bool
)

// handleVersionFlag checks if version flag is set and handles JSON output
func handleVersionFlag(cmd *cobra.Command, args []string) error {
	// Check if version flag was explicitly set (check both local and persistent flags)
	versionFlag := cmd.Flags().Lookup("version")
	if versionFlag != nil && versionFlag.Changed {
		versionFlagSet, _ := cmd.Flags().GetBool("version")
		if versionFlagSet {
			// Check if --json flag is set (it's a persistent flag)
			jsonFlagSet := false
			if jsonFlag := cmd.Flags().Lookup("json"); jsonFlag != nil {
				jsonFlagSet, _ = cmd.Flags().GetBool("json")
			}
			fmt.Println(version.StringWithJSON(jsonFlagSet))
			os.Exit(0)
		}
	}
	return nil
}

// combinedPreRun runs both version check and initLogging
func combinedPreRun(cmd *cobra.Command, args []string) {
	// Handle version flag first
	if err := handleVersionFlag(cmd, args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// Then run initLogging
	initLogging(cmd, args)
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:                        "weave",
	Short:                      "Weave Vector Database Management Tool",
	SuggestionsMinimumDistance: 2,
	PersistentPreRun:           combinedPreRun,
	Run:                        runREPL,
	Long: `Weave is a command-line tool for managing vector databases.
Supports Weaviate (cloud/local), Milvus (local/cloud), MongoDB Atlas, Supabase PGVector, Chroma (local/cloud), Qdrant (local/cloud), Neo4j (local/cloud), and Mock databases.

📁 COLLECTION MANAGEMENT:
  weave cols ls                        # List all collections
  weave cols create COLLECTION         # Create a collection
  weave cols show COLLECTION           # Show collection details
  weave cols count                     # Count collections
  weave cols del COLLECTION            # Delete all documents in collection
  weave cols da                        # Delete all documents in all collections
  weave cols ds COLLECTION             # Delete collection schema (⚠️ destructive)

📄 DOCUMENT MANAGEMENT:
  weave docs ls COLLECTION             # List documents in collection
  weave docs show COLLECTION ID        # Show specific document
  weave docs show COLLECTION --name FILE # Show document by filename
  weave docs create COLLECTION FILE    # Create document from file
  weave docs count COLLECTION          # Count documents in collection
  weave docs del COLLECTION [ID...]    # Delete specific documents
  weave docs del COLLECTION --name FILE # Delete document by filename
  weave docs da COLLECTION             # Delete all documents in collection

⚙️ CONFIGURATION & HEALTH:
  weave config create --env            # Create new .env file interactively
  weave config update --env            # Update existing .env file
  weave config sync                    # Sync local config to ~/.weave-cli
  weave config update --weave-mcp      # Install weave-mcp binary for REPL
  weave config show                    # Show current configuration
  weave config list                    # List all configured databases
  weave health check                   # Check database health
  weave doctor                         # Full diagnostic scan
  weave doctor --fix                   # Diagnose + auto-fix suggestions

📊 EMBEDDINGS:
  weave embeddings list                # List all available embedding models
  weave emb ls                         # Same as above (alias)
  weave embeddings list COLLECTION     # Show embeddings for specific collection

🔧 FILE SUPPORT:
  - Text files (.txt, .md, .json) → chunked text content
  - Image files (.jpg, .png, .gif) → base64 image data
  - PDF files (.pdf) → extracted text + images

🗄️ DATABASE SELECTION:
  --weaviate                           # Use Weaviate databases only
  --weaviate-local                     # Use Weaviate local database only
  --weaviate-cloud                     # Use Weaviate cloud database only
  --supabase                           # Use Supabase database only
  --supabase-local                     # Use Supabase local database only
  --supabase-cloud                     # Use Supabase cloud database only
  --mongodb                            # Use MongoDB database only
  --mongodb-local                      # Use MongoDB local database only
  --mongodb-cloud                      # Use MongoDB cloud (Atlas) database only
  --milvus-local                       # Use Milvus local database only
  --milvus-cloud                       # Use Milvus cloud (Zilliz) database only
  --chroma-local                       # Use Chroma local database only
  --chroma-cloud                       # Use Chroma cloud database only
  --qdrant-local                       # Use Qdrant local database only
  --qdrant-cloud                       # Use Qdrant cloud database only
  --neo4j-local                        # Use Neo4j local database only
  --neo4j-cloud                        # Use Neo4j cloud (Aura) database only
  --opensearch-local                   # Use OpenSearch local database only
  --opensearch-cloud                   # Use OpenSearch cloud/AWS database only
  --mock                               # Use mock database only
  --all                                # Use all configured databases (default)

The tool uses ./config.yaml and ./.env files by default, or you can specify
custom locations with --config and --env flags.

Priority order: command flags > --env file > .env file > shell environment.`,
	// Note: Version field removed to enable custom --json handling
	// Version flag is handled in combinedPreRun()
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig, initColor)

	// Define command groups for better organization
	rootCmd.AddGroup(&cobra.Group{ID: "data", Title: "Data Management:"})
	rootCmd.AddGroup(&cobra.Group{ID: "config", Title: "Configuration & Health:"})
	rootCmd.AddGroup(&cobra.Group{ID: "ai", Title: "AI & Search:"})

	// Register command packages
	rootCmd.AddCommand(configcmd.Cmd)
	configcmd.Cmd.GroupID = "config"

	rootCmd.AddCommand(pipelinecmd.PipelineCmd)
	pipelinecmd.PipelineCmd.GroupID = "data"

	rootCmd.AddCommand(schemacmd.SchemaCmd)
	schemacmd.SchemaCmd.GroupID = "ai"

	rootCmd.AddCommand(chunkingcmd.Cmd)
	chunkingcmd.Cmd.GroupID = "ai"

	rootCmd.AddCommand(mcpcmd.MCPCmd)
	mcpcmd.MCPCmd.GroupID = "ai"

	rootCmd.AddCommand(statscmd.Cmd)
	statscmd.Cmd.GroupID = "data"

	rootCmd.AddCommand(vdbcmd.VDBCmd)
	vdbcmd.VDBCmd.GroupID = "config"

	rootCmd.AddCommand(backupcmd.BackupCmd)
	backupcmd.BackupCmd.GroupID = "data"

	rootCmd.AddCommand(servecmd.ServeCmd)
	servecmd.ServeCmd.GroupID = "config"

	rootCmd.AddCommand(doctorCmd)
	doctorCmd.GroupID = "config"

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ./config.yaml)")
	rootCmd.PersistentFlags().StringVar(&envFile, "env", "", "env file (default is ./.env)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolP("quiet", "q", false, "quiet output (minimal messages)")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable colored output")
	rootCmd.PersistentFlags().BoolVar(&noTruncate, "no-truncate", false, "show all data without truncation")
	rootCmd.PersistentFlags().BoolVar(&noTips, "no-tips", false, "suppress helpful tips and suggestions")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "output results in JSON format")
	rootCmd.PersistentFlags().BoolVar(&quietConfig, "quiet-config", false, "suppress config location information")
	rootCmd.PersistentFlags().BoolVar(&noConfirm, "no-confirm", false, "skip confirmation prompts for destructive operations")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "logging level (debug, info, warn, error)")
	rootCmd.PersistentFlags().StringVar(&logFormat, "log-format", "text", "logging format (text, json)")
	rootCmd.PersistentFlags().StringVar(&logFile, "log-file", "", "log file path (logs to stderr if not specified)")
	rootCmd.PersistentFlags().BoolVar(&enableMetrics, "metrics", false, "enable Prometheus metrics server")
	rootCmd.PersistentFlags().IntVar(&metricsPort, "metrics-port", 9090, "port for metrics and health endpoints")

	// REPL-specific flags
	rootCmd.Flags().StringVar(&queryStrings, "query-strings", "", "file with queries to execute (one per line, batch mode)")
	rootCmd.Flags().StringVar(&mcpServerURL, "mcp-server", "", "MCP server URL for direct client calls (e.g., http://localhost:8030)")
	rootCmd.Flags().StringVar(&mcpTransport, "mcp-transport", "http", "MCP transport type (http, stdio)")
	rootCmd.Flags().IntVar(&mcpTimeout, "mcp-timeout", 30, "MCP client timeout in seconds")

	// Register flag completions
	registerFlagCompletions(rootCmd)

	// Environment variable override flags (highest priority)
	rootCmd.PersistentFlags().StringVarP(&vectorDBType, "vector-db-type", "", "", "select vector database type\n"+
		"                              Options: weaviate-cloud, weaviate-local, supabase-cloud, supabase-local,\n"+
		"                              mongodb-cloud, mongodb-local, milvus-cloud, milvus-local, chroma-cloud,\n"+
		"                              chroma-local, qdrant-cloud, qdrant-local, neo4j-cloud, neo4j-local,\n"+
		"                              opensearch-cloud, opensearch-local, mock\n"+
		"                              (see 'weave -h' for individual --<vdb> flags)")
	rootCmd.PersistentFlags().StringVar(&vectorDBType, "vdb", "", "alias for --vector-db-type")
	rootCmd.PersistentFlags().StringVar(&weaviateAPIKey, "weaviate-api-key", "", "override WEAVIATE_API_KEY")
	rootCmd.PersistentFlags().StringVar(&weaviateURL, "weaviate-url", "", "override WEAVIATE_URL")
	rootCmd.PersistentFlags().StringVar(&timeout, "timeout", "", "timeout for vector DB operations (e.g., 5s, 10s, 30s; default: 10s)")

	// Vector database type selection flags (hidden - use --vector-db-type instead)
	rootCmd.PersistentFlags().BoolVar(&useWeaviate, "weaviate", false, "use Weaviate vector database (weaviate-cloud or weaviate-local)")
	rootCmd.PersistentFlags().BoolVar(&useWeaviateLocal, "weaviate-local", false, "use Weaviate local vector database")
	rootCmd.PersistentFlags().BoolVar(&useWeaviateCloud, "weaviate-cloud", false, "use Weaviate cloud vector database")
	rootCmd.PersistentFlags().BoolVar(&useSupabase, "supabase", false, "use Supabase PGVector database (supabase-cloud or supabase-local)")
	rootCmd.PersistentFlags().BoolVar(&useSupabaseLocal, "supabase-local", false, "use Supabase local vector database")
	rootCmd.PersistentFlags().BoolVar(&useSupabaseCloud, "supabase-cloud", false, "use Supabase cloud vector database")
	rootCmd.PersistentFlags().BoolVar(&useMongoDB, "mongodb", false, "use MongoDB Atlas Vector Search database (mongodb-cloud or mongodb-local)")
	rootCmd.PersistentFlags().BoolVar(&useMongoDBLocal, "mongodb-local", false, "use MongoDB local vector database")
	rootCmd.PersistentFlags().BoolVar(&useMongoDBCloud, "mongodb-cloud", false, "use MongoDB cloud (Atlas) vector database")
	rootCmd.PersistentFlags().BoolVar(&useMilvusLocal, "milvus-local", false, "use Milvus local vector database")
	rootCmd.PersistentFlags().BoolVar(&useMilvusCloud, "milvus-cloud", false, "use Milvus cloud (Zilliz) vector database")
	rootCmd.PersistentFlags().BoolVar(&useChromaLocal, "chroma-local", false, "use Chroma local vector database")
	rootCmd.PersistentFlags().BoolVar(&useChromaCloud, "chroma-cloud", false, "use Chroma cloud vector database")
	rootCmd.PersistentFlags().BoolVar(&useQdrantLocal, "qdrant-local", false, "use Qdrant local vector database")
	rootCmd.PersistentFlags().BoolVar(&useQdrantCloud, "qdrant-cloud", false, "use Qdrant cloud vector database")
	rootCmd.PersistentFlags().BoolVar(&useNeo4jLocal, "neo4j-local", false, "use Neo4j local vector database")
	rootCmd.PersistentFlags().BoolVar(&useNeo4jCloud, "neo4j-cloud", false, "use Neo4j cloud (Aura) vector database")
	rootCmd.PersistentFlags().BoolVar(&useOpenSearchLocal, "opensearch-local", false, "use OpenSearch local vector database")
	rootCmd.PersistentFlags().BoolVar(&useOpenSearchCloud, "opensearch-cloud", false, "use OpenSearch cloud/AWS vector database")
	rootCmd.PersistentFlags().BoolVar(&useMock, "mock", false, "use mock vector database")
	rootCmd.PersistentFlags().BoolVar(&useAll, "all", false, "operate on all configured vector databases")

	// Hide individual database flags from subcommand help (still available, just not cluttering help)
	// They're still documented in the main help: weave -h or weave --help
	hideFlags := []string{
		"weaviate", "weaviate-local", "weaviate-cloud",
		"supabase", "supabase-local", "supabase-cloud",
		"mongodb", "mongodb-local", "mongodb-cloud",
		"milvus-local", "milvus-cloud",
		"chroma-local", "chroma-cloud",
		"qdrant-local", "qdrant-cloud",
		"neo4j-local", "neo4j-cloud",
		"opensearch-local", "opensearch-cloud",
		"mock", "all",
	}
	for _, flagName := range hideFlags {
		rootCmd.PersistentFlags().MarkHidden(flagName)
	}

	// Set custom usage template with grouped flags
	rootCmd.SetUsageTemplate(getGroupedUsageTemplate())

	// Bind flags to viper
	_ = viper.BindPFlag("vector-db-type", rootCmd.PersistentFlags().Lookup("vector-db-type"))
	_ = viper.BindPFlag("vdb", rootCmd.PersistentFlags().Lookup("vdb"))
	_ = viper.BindPFlag("weaviate-api-key", rootCmd.PersistentFlags().Lookup("weaviate-api-key"))
	_ = viper.BindPFlag("weaviate-url", rootCmd.PersistentFlags().Lookup("weaviate-url"))
	_ = viper.BindPFlag("timeout", rootCmd.PersistentFlags().Lookup("timeout"))
	_ = viper.BindPFlag("config", rootCmd.PersistentFlags().Lookup("config"))
	_ = viper.BindPFlag("env", rootCmd.PersistentFlags().Lookup("env"))
	_ = viper.BindPFlag("no-tips", rootCmd.PersistentFlags().Lookup("no-tips"))
	_ = viper.BindPFlag("json", rootCmd.PersistentFlags().Lookup("json"))
	_ = viper.BindPFlag("quiet-config", rootCmd.PersistentFlags().Lookup("quiet-config"))
	_ = viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	_ = viper.BindPFlag("quiet", rootCmd.PersistentFlags().Lookup("quiet"))
	_ = viper.BindPFlag("no-color", rootCmd.PersistentFlags().Lookup("no-color"))
	_ = viper.BindPFlag("no-confirm", rootCmd.PersistentFlags().Lookup("no-confirm"))

	// Bind vector database type flags
	_ = viper.BindPFlag("weaviate", rootCmd.PersistentFlags().Lookup("weaviate"))
	_ = viper.BindPFlag("weaviate-local", rootCmd.PersistentFlags().Lookup("weaviate-local"))
	_ = viper.BindPFlag("weaviate-cloud", rootCmd.PersistentFlags().Lookup("weaviate-cloud"))
	_ = viper.BindPFlag("supabase", rootCmd.PersistentFlags().Lookup("supabase"))
	_ = viper.BindPFlag("supabase-local", rootCmd.PersistentFlags().Lookup("supabase-local"))
	_ = viper.BindPFlag("supabase-cloud", rootCmd.PersistentFlags().Lookup("supabase-cloud"))
	_ = viper.BindPFlag("mongodb", rootCmd.PersistentFlags().Lookup("mongodb"))
	_ = viper.BindPFlag("mongodb-local", rootCmd.PersistentFlags().Lookup("mongodb-local"))
	_ = viper.BindPFlag("mongodb-cloud", rootCmd.PersistentFlags().Lookup("mongodb-cloud"))
	_ = viper.BindPFlag("milvus-local", rootCmd.PersistentFlags().Lookup("milvus-local"))
	_ = viper.BindPFlag("milvus-cloud", rootCmd.PersistentFlags().Lookup("milvus-cloud"))
	_ = viper.BindPFlag("chroma-local", rootCmd.PersistentFlags().Lookup("chroma-local"))
	_ = viper.BindPFlag("chroma-cloud", rootCmd.PersistentFlags().Lookup("chroma-cloud"))
	_ = viper.BindPFlag("qdrant-local", rootCmd.PersistentFlags().Lookup("qdrant-local"))
	_ = viper.BindPFlag("qdrant-cloud", rootCmd.PersistentFlags().Lookup("qdrant-cloud"))
	_ = viper.BindPFlag("neo4j-local", rootCmd.PersistentFlags().Lookup("neo4j-local"))
	_ = viper.BindPFlag("neo4j-cloud", rootCmd.PersistentFlags().Lookup("neo4j-cloud"))
	_ = viper.BindPFlag("opensearch-local", rootCmd.PersistentFlags().Lookup("opensearch-local"))
	_ = viper.BindPFlag("opensearch-cloud", rootCmd.PersistentFlags().Lookup("opensearch-cloud"))
	_ = viper.BindPFlag("mock", rootCmd.PersistentFlags().Lookup("mock"))
	_ = viper.BindPFlag("all", rootCmd.PersistentFlags().Lookup("all"))

	// Add version flag with custom handler
	// Handled in combinedPreRun() to support --json output
	rootCmd.Flags().BoolP("version", "V", false, "show version information")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Look for config.yaml in current directory
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		if viper.GetBool("verbose") {
			fmt.Fprintf(os.Stderr, "Using config file: %s\n", viper.ConfigFileUsed())
		}
	} else {
		if viper.GetBool("verbose") {
			fmt.Fprintf(os.Stderr, "Warning: Could not read config file: %v\n", err)
		}
	}
}

// initLogging initializes the logging subsystem
func initLogging(cmd *cobra.Command, args []string) {
	// Priority order for log level:
	// 1. --verbose or --quiet flags (highest)
	// 2. --log-level flag
	// 3. config.yaml logging.level
	// 4. Default (info)

	finalLogLevel := logLevel
	finalLogFormat := logFormat
	finalLogFile := logFile

	// If flags aren't set, try to load from config
	if logLevel == "info" && logFile == "" {
		cfg, err := LoadConfigWithOverrides()
		if err == nil && cfg != nil {
			if cfg.Logging.Level != "" {
				finalLogLevel = cfg.Logging.Level
			}
			if cfg.Logging.File != "" {
				finalLogFile = cfg.Logging.File
			}
		}
	}

	// Parse log level
	level, err := logging.ParseLevel(finalLogLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: %v, using info level\n", err)
		level = logging.LevelInfo
	}

	// Parse log format
	var format logging.Format
	switch finalLogFormat {
	case "json":
		format = logging.FormatJSON
	case "text":
		format = logging.FormatText
	default:
		format = logging.FormatText
	}

	// Handle verbose flag override (for backward compatibility)
	verbose, _ := cmd.Flags().GetBool("verbose")
	if verbose {
		level = logging.LevelDebug
	}

	// Handle quiet flag override
	quiet, _ := cmd.Flags().GetBool("quiet")
	if quiet {
		level = logging.LevelError
	}

	// Initialize logger with format
	if err := logging.InitWithFormat(level, format, finalLogFile, noColor); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to initialize logging: %v\n", err)
	}

	// Log startup information at debug level
	if finalLogFile != "" {
		logging.Debug("Logging initialized: level=%s file=%s", level.String(), finalLogFile)
	} else {
		logging.Debug("Logging initialized: level=%s", level.String())
	}

	// Start metrics server if enabled
	if enableMetrics {
		startMetricsServer()
	}
}

// startMetricsServer starts the HTTP server for metrics and health endpoints
func startMetricsServer() {
	// Create server
	srv := server.New(&server.Config{
		Port:         metricsPort,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})

	// Create health checker
	healthChecker := health.NewHealthChecker(version.Get().Version, 5*time.Second)

	// Register health endpoints
	mux := srv.GetHandler()
	mux.HandleFunc("/healthz", healthChecker.HealthzHandler())
	mux.HandleFunc("/readyz", healthChecker.ReadyzHandler())

	// Start server
	if err := srv.Start(); err != nil {
		logging.Error("Failed to start metrics server: %v", err)
	}
}

// LoadConfigWithOverrides loads configuration with command-line overrides
func LoadConfigWithOverrides() (*config.Config, error) {
	return config.LoadConfigWithOptions(config.LoadConfigOptions{
		ConfigFile:     cfgFile,
		EnvFile:        envFile,
		VectorDBType:   vectorDBType,
		WeaviateAPIKey: weaviateAPIKey,
		WeaviateURL:    weaviateURL,
		Timeout:        timeout,
	})
}

// printHeader prints a colored header message
func printHeader(message string) {
	color.New(color.FgBlue, color.Bold).Fprintf(os.Stderr, "🔧 %s\n", message)
}

// printSuccess prints a colored success message
func printSuccess(message string) {
	color.New(color.FgGreen).Fprintf(os.Stderr, "✅ %s\n", message)
}

// printWarning prints a colored warning message
func printWarning(message string) {
	color.New(color.FgYellow).Fprintf(os.Stderr, "⚠️  %s\n", message)
}

// printError prints a colored error message
func printError(message string) {
	color.New(color.FgRed).Fprintf(os.Stderr, "❌ %s\n", message)
}

// initColor initializes color settings based on the no-color flag
func initColor() {
	if noColor {
		color.NoColor = true
	}
}

// ShouldShowTips returns true if tips should be displayed to the user
func ShouldShowTips() bool {
	return !noTips
}

// getGroupedUsageTemplate returns a custom usage template with logically grouped flags
func getGroupedUsageTemplate() string {
	return `Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

Available Commands:{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

Additional Commands:{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}{{if eq .Name "weave"}}

Flags:

  Database Selection:
      --weaviate                  use Weaviate vector database (weaviate-cloud or weaviate-local)
      --weaviate-local            use Weaviate local vector database
      --weaviate-cloud            use Weaviate cloud vector database
      --supabase                  use Supabase PGVector database (supabase-cloud or supabase-local)
      --supabase-local            use Supabase local vector database
      --supabase-cloud            use Supabase cloud vector database
      --mongodb                   use MongoDB Atlas Vector Search database (mongodb-cloud or mongodb-local)
      --mongodb-local             use MongoDB local vector database
      --mongodb-cloud             use MongoDB cloud (Atlas) vector database
      --milvus-local              use Milvus local vector database
      --milvus-cloud              use Milvus cloud (Zilliz) vector database
      --chroma-local              use Chroma local vector database
      --chroma-cloud              use Chroma cloud vector database
      --qdrant-local              use Qdrant local vector database
      --qdrant-cloud              use Qdrant cloud vector database
      --neo4j-local               use Neo4j local vector database
      --neo4j-cloud               use Neo4j cloud (Aura) vector database
      --opensearch-local          use OpenSearch local vector database
      --opensearch-cloud          use OpenSearch cloud/AWS vector database
      --mock                      use mock vector database
      --all                       operate on all configured vector databases

  Vector Database Configuration:
      --vector-db-type string     override VECTOR_DB_TYPE
      --vdb string                alias for --vector-db-type
      --weaviate-api-key string   override WEAVIATE_API_KEY
      --weaviate-url string       override WEAVIATE_URL
      --timeout string            timeout for vector DB operations (e.g., 5s, 10s, 30s; default: 10s)

  Configuration:
      --config string             config file (default is ./config.yaml)
      --env string                env file (default is ./.env)

  Output Control:
  -v, --verbose                   verbose output
  -q, --quiet                     quiet output (minimal messages)
      --json                      output results in JSON format
      --no-color                  disable colored output
      --no-truncate               show all data without truncation
      --no-tips                   suppress helpful tips and suggestions
      --quiet-config              suppress config location information

  Behavior:
      --no-confirm                skip confirmation prompts for destructive operations

  REPL:
      --query-strings string      file with queries to execute (one per line, batch mode)

  Other:
  -h, --help                      help for weave
  -V, --version                   show version information
{{else}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{if eq .Name "weave"}}
  Database Selection:
      --weaviate                  use Weaviate vector database (weaviate-cloud or weaviate-local)
      --weaviate-local            use Weaviate local vector database
      --weaviate-cloud            use Weaviate cloud vector database
      --supabase                  use Supabase PGVector database (supabase-cloud or supabase-local)
      --supabase-local            use Supabase local vector database
      --supabase-cloud            use Supabase cloud vector database
      --mongodb                   use MongoDB Atlas Vector Search database (mongodb-cloud or mongodb-local)
      --mongodb-local             use MongoDB local vector database
      --mongodb-cloud             use MongoDB cloud (Atlas) vector database
      --milvus-local              use Milvus local vector database
      --milvus-cloud              use Milvus cloud (Zilliz) vector database
      --chroma-local              use Chroma local vector database
      --chroma-cloud              use Chroma cloud vector database
      --qdrant-local              use Qdrant local vector database
      --qdrant-cloud              use Qdrant cloud vector database
      --neo4j-local               use Neo4j local vector database
      --neo4j-cloud               use Neo4j cloud (Aura) vector database
      --opensearch-local          use OpenSearch local vector database
      --opensearch-cloud          use OpenSearch cloud/AWS vector database
      --mock                      use mock vector database
      --all                       operate on all configured vector databases

  Vector Database Configuration:
      --vector-db-type string     override VECTOR_DB_TYPE
      --vdb string                alias for --vector-db-type{{else}}
  Database Selection:
      --vector-db-type string     select vector database type
                                  Options: weaviate-cloud, weaviate-local, supabase-cloud, supabase-local,
                                  mongodb-cloud, mongodb-local, milvus-cloud, milvus-local, chroma-cloud,
                                  chroma-local, qdrant-cloud, qdrant-local, neo4j-cloud, neo4j-local,
                                  opensearch-cloud, opensearch-local, mock
                                  (see 'weave -h' for individual --<vdb> flags)
      --vdb string                alias for --vector-db-type{{end}}

  Vector Database Options:
      --weaviate-api-key string   override WEAVIATE_API_KEY
      --weaviate-url string       override WEAVIATE_URL
      --timeout string            timeout for vector DB operations (e.g., 5s, 10s, 30s; default: 10s)

  Configuration:
      --config string             config file (default is ./config.yaml)
      --env string                env file (default is ./.env)

  Output Control:
  -v, --verbose                   verbose output
  -q, --quiet                     quiet output (minimal messages)
      --json                      output results in JSON format
      --no-color                  disable colored output
      --no-truncate               show all data without truncation
      --no-tips                   suppress helpful tips and suggestions
      --quiet-config              suppress config location information

  Behavior:
      --no-confirm                skip confirmation prompts for destructive operations
{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`
}

// IsJSONOutput returns true if JSON output is requested
func IsJSONOutput() bool {
	return jsonOutput
}

// runREPL starts the interactive REPL mode
func runREPL(cmd *cobra.Command, args []string) {
	// Create REPL with options
	opts := repl.Options{
		VectorDBType:     vectorDBType,
		ConfigFile:       cfgFile,
		EnvFile:          envFile,
		QueryStringsFile: queryStrings,
		NoConfirm:        noConfirm,
		MCPServerURL:     mcpServerURL,
		MCPTransport:     mcpTransport,
		MCPTimeout:       mcpTimeout,
	}

	r, err := repl.NewWithOptions(opts)
	if err != nil {
		// Check if this is a configuration error
		formattedErr := config.FormatConfigError(err)
		if formattedErr != err.Error() {
			// Error was enhanced with configuration tips
			printError(formattedErr)

			// Check if we can prompt for fix - use REPL-specific check
			configErr := config.CheckREPLRequiredEnvVars()
			if configErr != nil {
				// For WEAVE_MCP_STDIO_PATH, we can't fix it interactively (it's a path to a binary)
				// So only prompt if other vars are missing
				hasMCPPath := true
				for _, v := range configErr.MissingVars {
					if v == "WEAVE_MCP_STDIO_PATH" {
						hasMCPPath = false
						break
					}
				}

				// Only prompt for interactive fix if we're not just missing MCP path
				if len(configErr.MissingVars) > 0 && (len(configErr.MissingVars) > 1 || hasMCPPath) {
					shouldFix, promptErr := config.PromptToFixConfig(configErr)
					if promptErr == nil && shouldFix {
						if fixErr := config.InteractiveConfigFix(configErr.EnvFileExists); fixErr != nil {
							printError(fmt.Sprintf("Failed to fix configuration: %v", fixErr))
							os.Exit(1)
						}

						// If WEAVE_MCP_STDIO_PATH is still missing, inform user
						if !hasMCPPath {
							printWarning("\nNote: WEAVE_MCP_STDIO_PATH still needs to be set manually.")
							printWarning("Please install weave-mcp and set the path to the binary.")
							os.Exit(1)
						}

						// After fixing, try creating REPL again
						r, err = repl.NewWithOptions(opts)
						if err != nil {
							printError(fmt.Sprintf("Failed to start REPL after configuration fix: %v", err))
							os.Exit(1)
						}
						// Continue to Run() below
					} else {
						os.Exit(1)
					}
				} else {
					// Only WEAVE_MCP_STDIO_PATH is missing, can't fix interactively
					os.Exit(1)
				}
			} else {
				os.Exit(1)
			}
		} else {
			printError(fmt.Sprintf("Failed to start REPL: %v", err))
			os.Exit(1)
		}
	}

	if err := r.Run(); err != nil {
		printError(fmt.Sprintf("REPL error: %v", err))
		os.Exit(1)
	}
}
