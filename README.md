# Weave CLI

A fast, AI-powered command-line (CLI) tool for managing your vector database (VDBs).

Built in Go for performance and ease of use (single binary).

## Quick Start

### Installation

```bash
# Homebrew (recommended on macOS/Linux)
brew install Maximilien-ai/weave-cli/weave-cli

# Or build from source with Go 1.26.6
git clone https://github.com/maximilien/weave-cli.git
cd weave-cli
./setup.sh
./build.sh
# Binary available at bin/weave
```

### Choose Your Vector Database

Weave CLI supports **11 vector databases**. Choose the one that
best fits your needs:

| VDB | Status | Local | Cloud | Best For |
|-----|--------|-------|-------|----------|
| **[Weaviate](docs/vdbs/weaviate/SETUP.md)** | ✅ Stable | ✅ | ✅ | Production, all features, easiest setup |
| **[Qdrant](docs/vdbs/qdrant/SETUP.md)** | ✅ Stable | ✅ | ✅ | Rust performance, HNSW index, filtering |
| **[Milvus](docs/vdbs/milvus/SETUP.md)** | ✅ Stable | ✅ | ✅ | High performance, horizontal scaling |
| **[Chroma](docs/vdbs/chroma/SETUP.md)** | ✅ Stable | ✅ | ✅ | macOS only, simple setup, embeddings |
| **[Supabase](docs/vdbs/supabase/SETUP.md)** | ✅ Stable | ✅ | ✅ | PostgreSQL + pgvector, cost-effective |
| **[Neo4j](docs/vdbs/neo4j/README.md)** | ✅ Stable | ✅ | ⚠️ Untested | Graph + vector search, Cypher queries |
| **[MongoDB](docs/vdbs/mongodb/SETUP.md)** | ✅ Stable | ❌ | ✅ | Atlas Vector Search, existing MongoDB users |
| **[Redis](docs/vdbs/redis/SETUP.md)** | 🧪 Experimental | ✅ | ✅ | Redis Stack, sub-ms latency, hybrid search |
| **[Pinecone](docs/vdbs/pinecone/SETUP.md)** | 🟢 Beta | ❌ | ✅ | Serverless, auto-scaling, managed only |
| **[OpenSearch](docs/vdbs/opensearch/README.md)** | ✅ Stable | ✅ | ✅ | AWS OpenSearch, k-NN + BM25 hybrid |
| **[Elasticsearch](docs/vdbs/elasticsearch/)** | 🟢 Beta | ✅ | ✅ | Elastic Cloud, HNSW vector + BM25 hybrid |

📖 **See [Vector Database Support Matrix](docs/VDB_SUPPORT_MATRIX.md)
for detailed feature comparison**

### Quick Setup (Weaviate - Recommended)

```bash
# Interactive configuration - fastest way to get started
weave config create --env

# Follow prompts to enter:
# - WEAVIATE_URL
# - WEAVIATE_API_KEY
# - OPENAI_API_KEY

# Verify setup — diagnose everything in one command
weave doctor

# Or check just database health
weave health check

# List configured databases
weave vdb list

# Show detailed database info
weave vdb info weaviate-cloud
```

For other databases, see their setup guides linked in the table above.

### Choose Your Embedding Provider

Weave CLI supports **3 embedding providers** - including 100% free, local options:

| Provider | Type | Cost | Dimensions | Setup Time | Best For |
|----------|------|------|------------|------------|----------|
| **OpenAI** | Cloud API | $0.02/1M tokens | 1536, 3072 | 2 min | Production, quality |
| **sentence-transformers** | Local Python | FREE | 384, 768 | 5 min | Cost savings, privacy |
| **Ollama** | Local HTTP | FREE | 768, 1024 | 10 min | Local LLMs, offline |

**Quick Start - OSS Embeddings:**

```bash
# Install sentence-transformers (one time)
pip install sentence-transformers

# Create collection with OSS embedding model
weave docs create MyDocs_OSS data/documents.pdf \
  --embedding sentence-transformers/all-mpnet-base-v2

# Re-embed existing collection (20x faster than re-ingestion!)
weave collection reembed MyCollection \
  --new-embedding sentence-transformers/all-mpnet-base-v2 \
  --output MyCollection_OSS

# Query automatically uses collection's embedding model
weave cols query MyDocs_OSS "search query" --top-k 5

# Compare OpenAI vs OSS embeddings
weave collection compare MyCollection MyCollection_OSS \
  --query "search query" \
  --report comparison.md
```

**Available Models:**

```bash
# List all available embedding models
weave embeddings list

# Output shows providers with dimensions and support status:
# OpenAI Models:
#   text-embedding-3-small     (1536 dims) ✅
#   text-embedding-3-large     (3072 dims) ✅
#   text-embedding-ada-002     (1536 dims) ✅
#
# sentence-transformers (OSS):
#   all-mpnet-base-v2          (768 dims)  ✅ Recommended
#   all-MiniLM-L6-v2           (384 dims)  ✅ Fast
#
# Ollama (Local):
#   nomic-embed-text           (768 dims)  ✅
#   mxbai-embed-large          (1024 dims) ✅
```

**Cost Savings:**

- **10M tokens/month**: Save **$240/year** using OSS vs OpenAI
- **Performance**: OSS models achieve 90%+ quality retention vs OpenAI
- **Privacy**: All processing happens locally - no data leaves your machine

**Works with ALL Vector Databases:**

OSS embeddings use pre-generated embeddings (via `doc.Embedding` field),
making them compatible with all 10 supported vector databases - no
VDB-specific configuration required!

📖 **See [OSS Embedding Testing Guide](docs/guides/OSS_EMBEDDING_TESTING_TIPS.md)
for setup, troubleshooting, and benchmarks**

### External Storage for Large Images (v0.10.0+)

Some vector databases have size limits for storing images directly.
For example, **Milvus has a 65KB VARCHAR limit**, which can only safely
store ~47KB images after base64 encoding.

Weave CLI automatically handles large images using **external storage**
(S3, MinIO, or local filesystem):

| Storage | Type | Cost | Use Case |
|---------|------|------|----------|
| **MinIO** | Self-hosted S3 | FREE | Local development, testing |
| **AWS S3** | Cloud object storage | Pay-as-you-go | Production, CDN integration |
| **Local** | Filesystem | FREE | Testing, single-machine |

**How It Works:**

1. Images **≤47KB**: Stored directly in vector database (fast)
2. Images **>47KB**: Thumbnail (<47KB) stored in VDB, full image in external storage
3. Automatic: No code changes required - just add flags!

**Quick Start with MinIO (Local):**

```bash
# Start MinIO (one time)
./scripts/start-minio.sh

# Ingest images with automatic external storage
weave docs create AuctionImages data/images/ \
  --image-storage minio \
  --minio-bucket weave-images \
  --milvus-local

# Bucket auto-created if it doesn't exist (v0.9.22+)
# Images >47KB automatically uploaded to MinIO
# Thumbnails stored in Milvus for fast preview
# Full-resolution URLs: http://localhost:9000/weave-images/...
```

**Production with AWS S3:**

```bash
# Set AWS credentials (or use --s3-access-key/--s3-secret-key)
export AWS_ACCESS_KEY_ID=your-key
export AWS_SECRET_ACCESS_KEY=your-secret

# Ingest with S3 storage
weave docs create ProductCatalog images/ \
  --image-storage s3 \
  --s3-bucket my-product-images \
  --s3-region us-west-2 \
  --milvus-cloud
```

**Supported Flags:**

```bash
--image-storage s3|minio|local  # Storage backend
--s3-bucket <name>              # S3 bucket name
--s3-region <region>            # AWS region (default: us-east-1)
--minio-bucket <name>           # MinIO bucket name
--minio-endpoint <host:port>    # MinIO endpoint (default: localhost:9000)
--local-storage-path <path>     # Local storage directory (default: ./storage)
--store-pdf                     # Also store PDFs in external storage
```

**What Gets Stored Where:**

| Field | Small Images (≤47KB) | Large Images (>47KB) |
|-------|---------------------|---------------------|
| `image_data` | Full base64 image | Empty (cleared) |
| `image_thumbnail` | Empty | Base64 thumbnail (<47KB) |
| `image_url` | Empty | S3/MinIO URL |
| `image_metadata` | Empty | Size, format, storage type |

**Benefits:**

- ✅ No VDB size limits - store unlimited image sizes
- ✅ Cost optimization - cheaper object storage for large files
- ✅ CDN integration - S3 URLs work with CloudFront
- ✅ Fast previews - thumbnails in VDB for instant display
- ✅ Full resolution - access original via URL when needed
- ✅ Auto-bucket creation - buckets created automatically (v0.9.22+)

**PDF Storage (Issue #33):**

Store PDF files in external storage alongside document chunks:

```bash
# Ingest PDF with external storage
weave docs create KnowledgeBase document.pdf \
  --image-storage minio \
  --minio-bucket my-docs \
  --store-pdf \
  --milvus-local

# Each chunk gets these metadata fields:
# - pdf_minio_key: Storage key (e.g., "pdfs/KnowledgeBase/document.pdf")
# - pdf_minio_url: Access URL (e.g., "http://localhost:9000/bucket/pdfs/...")
```

**Use Cases:**

- 📄 Citation & Source Linking - Frontend can link back to original PDFs
- 🔗 Document Preservation - Keep original PDFs alongside processed chunks
- 📚 Document Libraries - Build PDF collections with vector search
- 🔍 Audit Trail - Track source documents for compliance

📖 **See [MinIO Setup Guide](docker/docker-compose.minio.yml)
for detailed configuration**

### Remote Storage for Backups (v0.11.4+)

Store backups in AWS S3 or self-hosted MinIO for cloud-based disaster recovery
and automated backup workflows.

| Storage | Type | Cost | Use Case |
|---------|------|------|----------|
| **AWS S3** | Cloud object storage | Pay-as-you-go | Production, disaster recovery |
| **MinIO** | Self-hosted S3-compatible | FREE | Self-hosted, cost control |

**How It Works:**

1. Create backup locally → Upload to S3/MinIO automatically
2. Download backup from S3/MinIO → Restore to any VDB
3. Environment variable support → No credentials in commands
4. Path prefixes → Organize backups (e.g., `backups/2026-03-10/`)

**Quick Start - S3:**

```bash
# Set credentials (one time)
export AWS_ACCESS_KEY_ID="your-access-key"
export AWS_SECRET_ACCESS_KEY="your-secret-key"

# Create backup and upload to S3
weave backup create MyCollection --output backup.weavebak \
  --remote-storage s3 \
  --s3-bucket my-backups \
  --s3-region us-east-1

# Restore from S3
weave backup restore backup.weavebak.gz \
  --remote-storage s3 \
  --s3-bucket my-backups
```

**Quick Start - MinIO:**

```bash
# Start MinIO locally
docker run -d -p 9000:9000 -p 9001:9001 \
  --name minio \
  -e MINIO_ROOT_USER=minioadmin \
  -e MINIO_ROOT_PASSWORD=minioadmin \
  minio/minio server /data --console-address ":9001"

# Create backup and upload to MinIO
weave backup create MyCollection --output backup.weavebak \
  --remote-storage minio \
  --s3-bucket weave-backups \
  --s3-endpoint localhost:9000 \
  --s3-access-key minioadmin \
  --s3-secret-key minioadmin \
  --s3-no-ssl

# Restore from MinIO
weave backup restore backup.weavebak.gz \
  --remote-storage minio \
  --s3-bucket weave-backups \
  --s3-endpoint localhost:9000 \
  --s3-no-ssl
```

**Features:**

- ✅ Automatic upload during backup create
- ✅ Automatic download during backup restore
- ✅ Environment variable support (credentials never in commands)
- ✅ Path prefix organization (e.g., `backups/prod/`, `backups/dev/`)
- ✅ Remote-only mode (skip local file with `--remote-only`)
- ✅ Flexible cleanup (keep or delete downloaded files)
- ✅ Works with all 15+ VDBs

**Use Cases:**

- 🌐 Disaster Recovery - Off-site backups for business continuity
- ⏰ Automated Workflows - Cron jobs with S3 upload
- 🔄 Cross-Region Sync - Backup in one region, restore in another
- 💰 Cost Optimization - Use MinIO for self-hosted backups

📖 **See [Backup & Restore Guide](docs/guides/BACKUP_RESTORE.md)
for complete remote storage documentation, examples, and troubleshooting**

### Basic Usage

```bash
# List collections (all configured VDBs)
weave cols ls

# List collections from specific database types
weave cols ls --weaviate            # Weaviate only
weave cols ls --qdrant-local        # Qdrant local only
weave cols ls --qdrant-cloud        # Qdrant cloud only
weave cols ls --milvus-local        # Milvus local only
weave cols ls --milvus-cloud        # Milvus cloud (Zilliz) only
weave cols ls --chroma-local        # Chroma local only
weave cols ls --chroma-cloud        # Chroma cloud only
weave cols ls --supabase            # Supabase only
weave cols ls --neo4j-local         # Neo4j local only
weave cols ls --neo4j-cloud         # Neo4j cloud (Aura) only
weave cols ls --mongodb             # MongoDB Atlas only
weave cols ls --pinecone            # Pinecone only
weave cols ls --opensearch-local    # OpenSearch local only
weave cols ls --opensearch-cloud    # OpenSearch cloud (AWS) only
weave cols ls --elasticsearch-local # Elasticsearch local only
weave cols ls --elasticsearch-cloud # Elasticsearch cloud (Elastic) only
weave cols ls --mock                # Mock database only
weave cols ls --all                 # All configured databases

# Create a collection
weave cols create MyCollection --text

# Add documents
weave docs create MyCollection document.txt
weave docs create MyCollection document.pdf

# Search with natural language
weave cols q MyCollection "search query"

# AI-powered Read, Evaluate, Print, Loop (REPL) mode or agent mode
weave
> show me all my collections
> create TestDocs collection
> add README.md to TestDocs

# Or doing one query at a time
weave query "show me all my collections"

# List available embeddings
weave embeddings list
weave emb ls --verbose

# Create collection with specific embedding (used as default for all documents)
weave cols create MyCollection --embedding text-embedding-3-small
weave cols create MyCollection -e text-embedding-ada-002

# Get AI-powered schema suggestions for your documents
weave schema suggest ./docs --collection MyDocs --output schema.yaml

# Get AI-powered chunking recommendations
weave chunking suggest ./docs --collection MyDocs --output chunking.yaml
```

## Key Features

- 🤖 **AI-Powered** - AI Agent mode, natural language interface with GPT-4o
  multi-agent system, schema suggestions, and chunking recommendations
- ⚡ **Fast & Easy** - Written in Go with simple CLI and interactive REPL
  (AI Agent mode) with real-time progress feedback
- 💾 **Backup & Restore** - Portable `.weavebak` files with 65-95% compression.
  S3/MinIO remote storage for cloud-based disaster recovery. Cross-VDB migration,
  automated snapshots, environment variable support. Works with all 15+ VDBs.
  See [Backup Guide](docs/guides/BACKUP_RESTORE.md) (v0.11.0+, remote storage v0.11.4+)
- 🌐 **Flexible** - Weaviate Cloud, local instances, or built-in mock database
- 🔌 **Extensible** - Vector database abstraction layer supporting multiple
  backends (Weaviate, Milvus, Supabase PGVector, MongoDB Atlas, Chroma, Qdrant,
  Neo4j, OpenSearch)
- 📦 **Batch Processing** - Parallel workers (1-10) for chunk processing, glob
  patterns for file selection, real-time progress tracking with ETA
- 📄 **PDF Support** - Intelligent text extraction and image processing
- 🔍 **Semantic Search** - Vector-based similarity search with natural
  language, including multi-collection queries
- 🧠 **AI Schema & Chunking** - Analyze documents and get AI-powered schema and
  optimal chunk size recommendations
- 📊 **Embeddings** - Multiple providers (OpenAI, sentence-transformers, Ollama)
  with 100% free local options. Batch re-embedding 20x faster than re-ingestion
- ⏱️ **Configurable Timeouts** - Smart operation-specific defaults (Health: 10s,
  Bulk: 120s), adjustable per command (`--timeout 30s`) or in config.yaml. See
  [Timeout Configuration Guide](docs/TIMEOUT_CONFIGURATION.md)
- 🛡️ **Production Hardening** - Agent input validation with typo suggestions,
  structured logging with file output (`--log-level`, `--log-file`), and rich
  error context for debugging (v0.9.12+)
- 📊 **Observability** - Production-ready monitoring with Prometheus metrics,
  health endpoints, and structured JSON logging for Kubernetes deployments
  (v0.9.15+). See [Observability Guide](docs/OBSERVABILITY.md)

## Documentation

### Core Documentation

- **[📖 User Guide](docs/USER_GUIDE.md)** - Complete feature documentation
- **[📋 Changelog](CHANGELOG.md)** - Version history and updates
- **[🗂️ VDB Support Matrix](docs/VDB_SUPPORT_MATRIX.md)** - Database feature
  comparison
- **[🏗️ Architecture](docs/ARCHITECTURE.md)** - System architecture including
  embedding provider patterns (v0.9.19+)

### Guides

- **[💾 Backup & Restore](docs/guides/BACKUP_RESTORE.md)** - Complete backup/
  restore guide with disaster recovery, cross-VDB migration, and automation
  examples (v0.11.0+)
- **[🤖 AI Agents](docs/guides/WEAVE_CLI_AI.md)** - REPL mode with natural
  language query system
- **[⚙️ Agent Management](docs/AGENT_MANAGEMENT.md)** - Create, customize, and
  manage RAG agents
- **[🔌 MCP AI Tools API](docs/mcp/MCP_AI_TOOLS.md)** - Using AI tools via MCP server
- **[🧬 OSS Embedding Testing](docs/guides/OSS_EMBEDDING_TESTING_TIPS.md)** -
  Setup, troubleshooting, and benchmarks for open-source embeddings (v0.9.19+)
- **[📊 Observability](docs/OBSERVABILITY.md)** - Production monitoring with
  Prometheus metrics, health endpoints, and structured logging (v0.9.15+)
- **[⏱️ Timeout Configuration](docs/TIMEOUT_CONFIGURATION.md)** - Configure and
  troubleshoot operation timeouts
- **[📦 Batch Processing](docs/guides/BATCH_DOCS_CREATION.md)** - Directory
  processing guide
- **[📚 Vector DB Abstraction](docs/guides/VECTOR_DB_ABSTRACTION.md)** -
  Multi-database support architecture
- **[🎬 Demos](docs/guides/DEMO.md)** - Video demos and tutorials

### Database-Specific

- **[Chroma Documentation](docs/vdbs/chroma/)** - Chroma integration guide (Stable)
- **[Milvus Documentation](docs/vdbs/milvus/)** - Milvus integration guide (Beta)
- **[MongoDB Atlas Documentation](docs/vdbs/mongodb/)** -
  MongoDB Atlas setup guide (Stable)
- **[Neo4j Documentation](docs/vdbs/neo4j/)** -
  Neo4j integration guide (Experimental)
- **[OpenSearch Documentation](docs/vdbs/opensearch/)** -
  OpenSearch integration guide (Experimental)
- **[Pinecone Documentation](docs/vdbs/pinecone/)** -
  Pinecone integration guide (Beta)
- **[Qdrant Documentation](docs/vdbs/qdrant/)** -
  Qdrant integration guide (Stable)
- **[Supabase Documentation](docs/vdbs/supabase/)** -
  Supabase integration guide (Alpha)
- **[Weaviate Documentation](docs/vdbs/weaviate/)** -
  Weaviate integration status (Stable)

## Advanced Usage

### Vector Database Management

Manage your vector database configurations with dedicated commands:

```bash
# List all configured databases
weave vdb list                    # Show all databases
weave vdb ls                      # Alias for list
weave vdb list --cloud            # Show only cloud databases
weave vdb list --local            # Show only local databases

# Show detailed database information
weave vdb info weaviate-cloud     # Connection details, auth, collections
weave vdb info milvus-local       # Vector settings, endpoints

# Check database health
weave vdb health                  # Directs to 'weave health check'
weave vdb health weaviate-cloud   # Check specific database

# Aliases for discoverability
weave db list                     # Same as 'weave vdb list'
weave database info my-db         # Same as 'weave vdb info my-db'
```

**Features:**

- **List view** - Table showing name, type, endpoint, and default status
- **Info view** - Detailed configuration including auth status (masked
  secrets), vector dimensions, similarity metrics, and collections
- **Filtering** - `--cloud` and `--local` flags to filter by deployment
  type
- **Better UX** - More intuitive than `weave config list` for
  database-specific operations

### Timeout Configuration

Control operation timeouts for better performance and reliability:

```bash
# Quick timeout for fast connectivity test
weave health check --timeout 5s

# Longer timeout for cloud operations
weave cols query MyDocs "search" --timeout 30s

# Very long timeout for bulk imports
weave docs batch --dir ./data --collection Docs --timeout 600s

# Configure per-database in config.yaml
timeout: 30  # seconds
```

See **[Timeout Configuration Guide](docs/TIMEOUT_CONFIGURATION.md)** for
details on operation-specific defaults and troubleshooting.

### Parallel Document Processing (v0.9.27+)

Process documents faster with parallel workers and glob patterns:

```bash
# Single file with parallel chunk processing
weave docs create MyCol document.txt --workers 3

# Glob pattern with parallel processing (batch mode)
weave docs create MyCol "docs/*.pdf" --workers 5

# Multiple text files with progress tracking
weave docs create MyCol "/path/to/files/*.txt" --workers 4

# Complex glob patterns
weave docs create MyCol "**/*.md" --workers 3  # Recursive

# Traditional batch command (file-level parallelism)
weave docs batch --dir ./docs --collection MyCol --parallel 3
```

**Features:**

- **Progress tracking** - Real-time progress bar with ETA and throughput
- **Parallel chunk processing** - Split large files across multiple workers
- **Glob pattern support** - Process multiple files with wildcards
- **Smart worker capping** - Automatically limited to 1-10 workers
- **File-level stats** - Success/failure counts for batch processing

**Performance:**

```bash
# Sequential (workers=1, default)
weave docs create MyCol large.pdf --chunk-size 5000
# ⏱ 45 seconds for 10 chunks

# Parallel (workers=3)
weave docs create MyCol large.pdf --chunk-size 5000 --workers 3
# ⏱ 15 seconds for 10 chunks (3x faster)
🚀 Processing 10 chunks with 3 workers...
🔍 Processing 10 chunks in parallel
   [==>                 ]  10% (1/10, ETA: 23s)
   [====>               ]  20% (2/10, ETA: 13s)
   ...
   [====================] 100% (10/10)
✅ All 10 chunks processed successfully (15.2s)
```

**When to Use:**

- ✅ Large documents (>10 chunks) - Use `--workers 3-5`
- ✅ Bulk file processing - Use glob patterns: `"*.pdf"`
- ✅ Time-sensitive ingestion - Parallel workers speed up processing
- ⚠️ Small files (<5 chunks) - Workers=1 is fine, minimal overhead
- ⚠️ Rate-limited APIs - Workers respect provider rate limits

### Configuration Options

#### Auto-Configuration

Weave CLI automatically detects missing configuration:

```bash
# Try any command - you'll get prompted to configure interactively
weave cols ls

# MCP is built in; the REPL launches it automatically
weave

# Or run the MCP server directly for an external client
weave mcp serve
```

**Configuration Precedence** (highest to lowest):

1. Command-line flags - `weave query --model gpt-4`
2. Environment variables - `export OPENAI_MODEL=gpt-4`
3. config.yaml (optional) - For advanced customization
4. Built-in defaults

**Configuration Location** (precedence order):

1. Local directory (`.env`, `config.yaml`) - Project-specific
   configuration
2. Global directory (`~/.weave-cli/.env`, `~/.weave-cli/config.yaml`) -
   User-wide configuration

```bash
# Create configuration in global directory
weave config create --env --global

# Sync local configuration to global directory
weave config sync

# View which configuration location is being used
weave config show
```

See the [User Guide](docs/USER_GUIDE.md#configuration) for detailed
configuration options.

### Vector Database Selection

Control which vector database(s) to operate on with these flags:

**Important**: Database selection behavior depends on your configuration:

- **Single Database**: If only one DB is configured, it's used automatically
  (no flags needed!)
- **Multiple Databases**:
  - Read operations (ls, show, count) use all databases by default
  - Write/delete operations use smart selection:
    1. **Default Database**: Uses `VECTOR_DB_TYPE` from `.env` or config
    2. **Weaviate Collection Search**: For `--weaviate`, searches all
       Weaviate databases for the collection
    3. **Manual Selection**: Use `--vector-db-type` (or `--vdb`) to
       specify explicitly

```bash
# Single database setup - no flags needed!
weave docs create MyCollection doc.txt       # Uses your only configured DB

# Multiple databases with VECTOR_DB_TYPE set
export VECTOR_DB_TYPE=weaviate-cloud
weave docs create MyCollection doc.txt       # Uses weaviate-cloud (default)
weave docs delete MyCollection doc123        # Uses weaviate-cloud (default)

# Override default with --vdb (short) or --vector-db-type (long)
weave docs create MyCollection doc.txt --vdb weaviate-local
weave docs create MyCollection doc.txt --vector-db-type supabase

# --weaviate tries both weaviate-cloud and weaviate-local
weave docs ls MyCollection --weaviate        # Searches both for collection
weave cols delete MyCollection --weaviate    # Searches both for collection

# Read operations work with specific or all databases
weave cols ls --weaviate                     # All Weaviate databases
weave cols ls --supabase                     # Supabase only
weave cols ls --all                          # All configured databases (default)

# Query multiple databases at once
weave cols query MyCollection "search" --weaviate --supabase
```

**Database Selection Priority for Single-DB Operations**:

1. If only one database configured → use it
2. If `VECTOR_DB_TYPE` set → use as default
3. If `--weaviate` flag used → try all Weaviate databases for the collection
4. Otherwise → show error with available options

### Summary Views and Filtering (New in v0.7.2)

View database status and collections across multiple databases with summary
tables and progressive output:

```bash
# Collections summary across all databases (default for multiple VDBs)
weave cols ls                    # Shows summary table by default
weave cols ls -S                 # Explicit summary flag (shorthand)
weave cols ls --summary          # Explicit summary flag (long form)

# Health check with progressive output (new in v0.7.2)
weave health check               # Shows summary table, results appear
weave health check -S            # Same as above (shorthand)

# Filter databases by deployment type (new in v0.7.2)
weave config list --cloud        # Show only cloud databases
weave config list --local        # Show only local databases

weave health check --cloud       # Check only cloud databases
weave health check --local       # Check only local databases
weave health check --local -S    # Local databases summary

# Force detailed view for single database
weave cols ls --weaviate         # Detailed list (default for single VDB)
weave health check weaviate      # Detailed health check

# Collections summary also supports filtering
weave cols ls --cloud            # Collections from cloud databases only
weave cols ls --local -S         # Local collections summary
```

**Summary Table Features**:

- **Progressive Output**: Results appear immediately as they're
  retrieved/checked (no waiting!)
- **Status Indicators**: ✓ OK (green) or ✗ FAIL (red) with color
  coding
- **Footer Statistics**: Total count, collections/healthy count,
  failures
- **Auto-Selection**: Summary for multiple VDBs, detailed for single
  VDB
- **Cloud/Local Filtering**: Filter by deployment type with `--cloud`
  or `--local` flags
- **Consistent UX**: Same behavior across `cols ls`, `health check`,
  and `config list`

### Diagnostics with `weave doctor`

Run a comprehensive diagnostic scan of your entire weave setup in one
command. Checks system dependencies, config, env vars, VDB connectivity,
LLM access, embedding models, stack status, and Opik integration.

```bash
weave doctor                    # Full diagnostic scan
weave doctor --verbose          # Show all checks (including passing)
weave doctor --fix              # Scan + show auto-fix suggestions
weave doctor --section config   # Only check config section
weave doctor --json             # Machine-readable JSON output
```

**Sections checked** (in order): system, config, env, vdb, llm,
embeddings, stack, opik.

**Example output:**

```text
Config
  [OK]   Config file: config.yaml
  [OK]   Config parsing: valid YAML

VDB Connectivity
  [OK]   milvus-local (milvus-local): connected in 12ms, 6 collections
  [FAIL] weaviate-cloud (weaviate-cloud): connection refused
         Fix: Check connectivity to https://... or run: weave stack up

Summary: 3 passed, 0 warnings, 1 failed
```

### RAG Agents (All Vector Databases)

Enhance query results with AI-powered RAG (Retrieval-Augmented Generation)
agents. Now works with **all supported vector databases**, not just Weaviate!

```bash
# Use RAG agent with any vector database
weave cols query MyDocs "What is machine learning?" --agent rag-agent
weave cols query MyDocs "Summarize main topics" --agent summarize-agent --db qdrant
weave cols query MyDocs "Answer this question" --agent qa-agent --db milvus

# Combine with database selection
weave cols q MyDocs "AI overview" --agent rag-agent --qdrant-local
weave cols q MyDocs "Quick summary" --agent summarize-agent --chroma-local
weave cols q MyDocs "Detailed analysis" --agent rag-agent --mongodb

# Show progress during agent execution
weave cols q MyDocs "complex query" --agent rag-agent --progress

# JSON output with progress (JSON Lines format)
weave cols q MyDocs "query" --agent rag-agent --json --progress

# Multi-collection queries (query multiple collections at once)
weave cols query WeaveDocs WeaveImages "weave cli" --agent rag-agent --top_k 3
weave cols query AuctionsDocs AuctionsImages AuctionResults "vintage cars" --agent rag-agent
```

**Multi-Collection Queries:**

Query multiple collections simultaneously and aggregate results. The command
returns top K results from EACH collection, which are then combined and passed
to the agent for processing. Each result includes `_collection` metadata to
track its source.

```bash
# Query 2 collections (returns top 3 from EACH)
weave cols query Collection1 Collection2 "search query" --agent rag-agent --top_k 3

# Query 3+ collections (useful for multi-modal data)
weave cols query Docs Images Audio "query" --agent summarize-agent --top_k 5
```

**Cross-VDB Queries:**

Query collections from different vector databases in a single command. Use the
`Collection:vdb-key` syntax to specify which VDB each collection resides in.
Results include both collection name and VDB information in citations.

```bash
# Query collections from different VDBs
weave cols query WeaveDocs:weaviate-local WeaveImages:milvus-local "weave cli" --agent rag-agent

# AuctionsMax.ai example: Query across MongoDB, Weaviate, and Milvus
weave cols query \
  AuctionListings:mongodb-cloud \
  AuctionResults:weaviate-cloud \
  AuctionImages:milvus-cloud \
  "vintage Leica cameras" \
  --agent rag-agent --top_k 3

# Mixed: explicit VDB + default from flags
weave cols query WeaveDocs WeaveImages:milvus-local "query" --weaviate-local --agent rag-agent
```

Supported VDB keys: `weaviate-local`, `weaviate-cloud`, `milvus-local`,
`milvus-cloud`, `mongodb-cloud`, `qdrant-local`, `qdrant-cloud`,
`neo4j-local`, `neo4j-cloud`, `chroma-local`, `chroma-cloud`,
`supabase-cloud`, etc.

**Available Agents:**

- `rag-agent` - Comprehensive answers with source citations
- `summarize-agent` - Concise summaries of retrieved content
- `qa-agent` - Precise question answering

**Multi-Agent Orchestration (New in v0.9.11):**

Chain multiple agents in sequence for advanced query processing. Each agent
receives the output from the previous agent, enabling sophisticated workflows
like comprehensive analysis followed by summarization.

```bash
# Chain agents: RAG analysis → QA extraction
weave cols query MyDocs "machine learning algorithms" --agents rag-agent,qa-agent

# Triple chain: Search → Comprehensive RAG → Summarization
weave cols query LargeDocs "annual report" --agents search-agent,rag-agent,summarize-agent

# Multi-collection + multi-agent
weave cols query Docs Images "product features" --agents rag-agent,summarize-agent --top_k 10

# With progress tracking
weave cols query MyDocs "complex query" --agents rag-agent,qa-agent --progress
```

**Chain Behavior:**

- Sequential execution: Agent1 → Agent2 → Agent3
- Context passing: Each agent receives previous agent's output
- Error handling: Continues on failure, returns last successful output
- All query types supported: single collection, multi-collection, cross-VDB

See [Multi-Agent Examples](docs/examples/MULTI_AGENT_EXAMPLES.md) for detailed
use cases and patterns.

**Requirements:**

- `OPENAI_API_KEY` environment variable must be set
- Works with: Qdrant, Milvus, Chroma, MongoDB, Neo4j, Weaviate, Supabase,
  and more

See [User Guide](docs/USER_GUIDE.md#rag-agents) for custom agent configuration.

### Agent Evaluation (New in v0.9.10)

Systematically evaluate and improve your RAG agents using test datasets and
multiple evaluation metrics. Perfect for iterating on agent configurations,
prompts, and parameters.

```bash
# Run evaluation with baseline dataset
weave eval run --agent rag-agent --dataset baseline

# Create custom test dataset from template
weave eval datasets create my-tests --template baseline

# List all available datasets
weave eval datasets list

# Show evaluation results
weave eval show eval-20260126-143022

# Compare multiple agents on same dataset
weave eval benchmark --agents rag-agent,qa-agent --dataset baseline
```

**Evaluator Providers:**

Choose between local or Opik-based evaluation:

```bash
# Default: Local evaluators (uses OpenAI API key)
weave eval run --agent rag-agent --dataset baseline

# Opik: Cloud-based with dashboards & cost tracking
weave eval run --agent rag-agent --dataset baseline --use-opik
```

**Local Evaluators (Default):**

- ✅ Works offline
- ✅ Fast iteration during development
- ✅ Direct OpenAI/Claude API calls
- ✅ No additional setup required

**Opik Evaluators (`--use-opik`):**

- ✅ Rich dashboard visualization
- ✅ Automatic cost tracking
- ✅ Historical trend analysis
- ✅ Team collaboration features
- 🔑 Requires: `OPIK_API_KEY` environment variable

**Evaluation Metrics:**

Weave CLI evaluates agents on 5 key dimensions:

1. **Accuracy** - Semantic similarity to expected answer (LLM-as-judge)
2. **Citation** - Proper source attribution (rule-based)
3. **Hallucination** - Detects unsupported claims (LLM-as-judge)
4. **Context Relevance** - Quality of retrieved chunks (LLM-as-judge)
5. **Faithfulness** - Answer supported by context (LLM-as-judge)

**Custom Evaluators:**

Define domain-specific evaluation metrics without writing code using YAML
configuration:

```bash
# List available custom evaluators
weave eval list-evaluators

# Create a new evaluator from template
weave eval create-evaluator citation_check --type regex

# Validate evaluator definition
weave eval validate-evaluator evals/evaluators/citation_check.yaml
```

**Supported Evaluator Types:**

- **llm_judge** - LLM-based evaluation with custom prompts
- **regex** - Pattern matching for specific formats
- **exact_match** - Exact string comparison
- **contains** - Substring/keyword checking

**Example Custom Evaluator (regex):**

```yaml
name: citation_check
description: Checks if response includes proper citations
version: 1.0.0

scoring:
  type: regex
  pattern: '\[[0-9]+\]'  # Matches [1], [2], etc.
  threshold: 0.9

tags:
  - citation
  - compliance
```

**Using in Datasets:**

Reference custom evaluators in your test datasets:

```yaml
name: my-dataset
custom_evaluators:
  - citation_check
  - technical_accuracy

test_cases:
  - id: test-001
    query: "What is a vector database?"
    expected_answer: "A vector database stores data..."
```

See [evals/evaluators/README.md](evals/evaluators/README.md) for complete
documentation.

**Example Output:**

```text
=== Evaluation Summary ===
Provider:      local
Total Tests:   25
Passed:        22 (88.0%)
Failed:        3 (12.0%)

Average Scores:
  Accuracy:       0.87
  Citation:       0.85
  Hallucination:  0.92 (higher is better)
  Context Rel:    0.89
  Faithfulness:   0.91

Custom Evaluators:
  citation_check:      0.92
  technical_accuracy:  0.84

Performance:
  Total time:     45.3s
  Avg per test:   1.8s

✅ Results saved to: evals/results/eval-20260126-143022.json
View results: weave eval show eval-20260126-143022
```

**With Opik Dashboard:**

When using `--use-opik`, get additional insights:

```text
=== Evaluation Summary ===
Provider:      opik
...
Cost: $0.45 (tracked by Opik)

📊 View detailed results in Opik dashboard:
   https://www.comet.com/your-workspace/weave-cli-evals

   Dashboard includes:
   - Detailed trace of each evaluation
   - Cost breakdown
   - Historical trends
   - Export to CSV/JSON
```

**Creating Custom Datasets:**

```bash
# Interactive creation
weave eval datasets create medical-qa --interactive

# From template
weave eval datasets create my-tests --template baseline

# Copy existing dataset
weave eval datasets create my-copy --from baseline

# Minimal dataset
weave eval datasets create quick-test --minimal
```

**Dataset Format (YAML):**

```yaml
name: medical-qa
version: "1.0.0"
description: Medical question answering tests

test_cases:
  - id: test-001
    query: "What are the symptoms of diabetes?"
    expected_answer: "Common symptoms include increased thirst..."
    required_concepts: ["diabetes", "symptoms"]
    must_cite: true
    min_relevance_score: 0.8

  - id: test-002
    query: "How is hypertension treated?"
    expected_answer: "Treatment includes lifestyle changes..."
    retrieved_context:
      - "Hypertension is treated with medications..."
      - "Lifestyle modifications are important..."
```

**Requirements:**

- `OPENAI_API_KEY` for local evaluators
- `OPIK_API_KEY` + `OPIK_WORKSPACE` for Opik evaluators (optional)

See [Evaluation Guide](docs/EVALUATION.md) for advanced usage.

### OSS Embedding Workflows

Comprehensive examples using open-source embedding models:

```bash
# 1. Setup OSS Embeddings (one-time)
pip install sentence-transformers

# For Ollama (alternative OSS provider):
# brew install ollama && ollama pull nomic-embed-text

# 2. Create Collection with OSS Model
weave docs create TechDocs documentation.pdf \
  --embedding sentence-transformers/all-mpnet-base-v2 \
  --milvus-local

# 3. Re-embed Existing Collections (20x faster!)
# Re-embed from OpenAI to OSS (saves $240/year on 10M tokens)
weave collection reembed MyDocs \
  --new-embedding sentence-transformers/all-mpnet-base-v2 \
  --output MyDocs_OSS

# Re-embed to test different OSS models
weave collection reembed MyDocs_OSS \
  --new-embedding sentence-transformers/all-MiniLM-L6-v2 \
  --output MyDocs_Fast

# 4. Query (automatically uses collection's embedding model)
weave cols query MyDocs_OSS "machine learning algorithms" --top-k 5

# Query with RAG agent
weave cols query MyDocs_OSS "explain neural networks" \
  --agent rag-agent \
  --top-k 10

# 5. Compare Embedding Models
# Compare OpenAI vs OSS quality
weave collection compare MyDocs MyDocs_OSS \
  --query "test query" \
  --report openai-vs-oss.md

# Compare two OSS models
weave collection compare MyDocs_OSS MyDocs_Fast \
  --query "performance test" \
  --report mpnet-vs-minilm.md

# 6. Multi-Collection with Mixed Embeddings
# Query collections using different embedding models
weave cols query OpenAIDocs OSSDocsw "search across both" \
  --top-k 5 \
  --agent rag-agent

# 7. List Available Embeddings
weave embeddings list              # Show all providers
weave emb ls --verbose             # Detailed info with dimensions
```

**Typical OSS Workflow:**

```bash
# Phase 1: Initial ingestion with OpenAI (fast development)
weave docs create QuickTest data.pdf --embedding text-embedding-3-small

# Phase 2: Re-embed to OSS for production (cost optimization)
weave collection reembed QuickTest \
  --new-embedding sentence-transformers/all-mpnet-base-v2 \
  --output Production

# Phase 3: Test quality vs original
weave collection compare QuickTest Production \
  --query "quality test" \
  --report quality-comparison.md

# Phase 4: Deploy OSS collection
weave cols query Production "production queries" --agent rag-agent
```

**Performance Benchmarks:**

- **Re-embedding speed**: 200+ documents/minute (vs 10 docs/min for full re-ingestion)
- **Quality retention**: 90%+ vs OpenAI for most use cases
- **Cost savings**: $240/year for 10M tokens/month workload
- **Compatibility**: Works with ALL 10 vector databases

### More Examples

```bash
# Batch process documents with parallel workers
weave docs batch --directory ./docs --collection MyCollection --parallel 3

# Convert CMYK PDFs to RGB
weave docs pdf-convert document.pdf --rgb

# Text-only PDF extraction (faster, no images)
weave docs create MyCollection document.pdf --skip-all-images

# Natural language queries with AI agents
weave q "find all empty collections"
weave query "create TestDocs and add README.md" --dry-run

# Configure timeout for slow connections
weave cols ls --timeout 30s
weave health check --timeout 60s

# Create collections and documents with specific embeddings
weave cols create MyCollection --embedding text-embedding-3-small
weave docs create MyCollection document.txt --embedding text-embedding-3-small
weave docs create MyCollection report.pdf --embedding text-embedding-ada-002
```

## Database Support

Weave CLI features a **pluggable vector database abstraction layer** that
allows seamless switching between different vector database backends.

### Support Matrix

| Database | Type | Status | Maturity | Docs |
| -------- | ---- | ------ | -------- | ---- |
| **Weaviate Cloud** | `weaviate-cloud` | ✅ Production Ready | **Stable** | [Guide](docs/) |
| **Weaviate Local** | `weaviate-local` | ✅ Production Ready | **Stable** | [Guide](docs/) |
| **Milvus Local** | `milvus-local` | ✅ Functional | **Beta** - Feature complete, local testing ready | [Guide](docs/vdbs/milvus/) |
| **Milvus Cloud** | `milvus-cloud` | ✅ Functional | **Beta** - Zilliz cloud integration ready | [Guide](docs/vdbs/milvus/) |
| **Supabase** | `supabase` | ✅ Functional | **Alpha** - Feature complete, needs testing | [Guide](docs/vdbs/supabase/) |
| **MongoDB Atlas** | `mongodb` | ✅ Functional | **Experimental** - Vector search requires index setup | [Guide](docs/vdbs/mongodb/) |
| **Chroma Local** | `chroma-local` | ✅ Production Ready | **Stable** - Full CRUD, tested with v2 API ⚠️ **macOS only** | [Guide](docs/vdbs/chroma/) |
| **Chroma Cloud** | `chroma-cloud` | ✅ Functional | **Beta** - Cloud integration ⚠️ **macOS only** | [Guide](docs/vdbs/chroma/) |
| **Qdrant Local** | `qdrant-local` | ✅ Production Ready | **Stable** - HNSW vector search, full CRUD | [Guide](docs/vdbs/qdrant/) |
| **Neo4j Local** | `neo4j-local` | ✅ Functional | **Experimental** - Graph + vector search | [Guide](docs/vdbs/neo4j/) |
| **OpenSearch Local** | `opensearch-local` | ✅ Functional | **Experimental** - k-NN with HNSW algorithm | [Guide](docs/vdbs/opensearch/) |
| **OpenSearch Cloud** | `opensearch-cloud` | ✅ Functional | **Experimental** - AWS OpenSearch Service | [Guide](docs/vdbs/opensearch/) |
| **Mock** | `mock` | ✅ Testing Only | **Stable** | - |

### Maturity Levels

- **Stable**: Production-ready, well-tested, recommended for all use cases
- **Beta**: Feature complete, functional, ready for testing and feedback
- **Alpha**: Feature complete, functional, recommended for
  development/testing
- **Experimental**: Basic functionality working, may require manual setup,
  use with caution

### Platform Compatibility

⚠️ **Important Platform Limitations:**

- **Chroma**: macOS only (CGO dependency on `libtokenizers`)
  - Linux/Windows users: Use Weaviate, Milvus, Qdrant, or Supabase instead
  - CI/CD on Linux: Skip Chroma tests with `--skip chroma`
- **MongoDB**: Cloud (Atlas) only - no local/self-hosted support
  - Offline deployments: Use Weaviate, Milvus, Qdrant, or Neo4j instead
- **All other VDBs**: Cross-platform (Linux, macOS, Windows)

### Additional Resources

- **[Vector DB Integrations Planning](docs/planning/VECTOR_DB_INTEGRATIONS.md)**
  \- Roadmap for upcoming database support
- **[Vector DB Abstraction Guide](docs/VECTOR_DB_ABSTRACTION.md)** -
  Architecture details and how to add new databases

### Abstraction Benefits

- **Unified Interface** - Same commands work across all database types
- **Easy Migration** - Switch databases without changing workflows
- **Extensible** - Add new vector databases with minimal code changes
- **Type Safety** - Compile-time validation of database operations
- **Error Handling** - Structured error types with context and recovery

See **[📚 Vector DB Abstraction Guide](docs/VECTOR_DB_ABSTRACTION.md)** for
implementation details and adding new database support.

## Weave Stack - Kubernetes RAG Management

**NEW in v0.10.0**: Deploy and manage complete RAG systems with Kubernetes.

Weave Stack orchestrates full-stack RAG deployments including vector databases,
data ingestion pipelines, and web dashboards - all managed via Kubernetes
(Kind, Minikube, EKS, GKE) with Helm charts.

### Quick Start

```bash
# 1. Initialize stack configuration
weave stack init --template quickstart --runtime kind

# 2. Review and customize weave-stack.yaml
cat weave-stack.yaml

# 3. Deploy to local Kubernetes
weave stack up --runtime kind

# 4. Check status
weave stack status

# 5. Ingest data (NEW in v0.10.1)
weave stack ingest Documents data/pdfs/

# 6. View logs
weave stack logs milvus --follow

# 7. Access services
weave stack port-forward milvus 19530:19530

# 8. Stop stack
weave stack down
```

### Templates

Choose from pre-configured stack templates:

| Template | Description | Components |
|----------|-------------|------------|
| **quickstart** | Minimal RAG stack | Milvus, 1 collection, local K8s |
| **production** | Full production stack | Collections, evals, dashboard |
| **multimodal** | Text + image support | PDF text + image extraction |
| **oss** | 100% open source | Ollama + sentence-transformers |

```bash
# Production stack with evaluations and dashboard
weave stack init --template production --runtime kind

# Multimodal stack for images + text
weave stack init --template multimodal --runtime kind

# OSS stack (no API keys required)
weave stack init --template oss --runtime kind
```

### Stack Management Commands

```bash
# Initialize new stack
weave stack init [--template quickstart|production|multimodal|oss] [--runtime kind|minikube]

# Validate configuration
weave stack validate

# Deploy stack
weave stack up --runtime kind [--timeout 5m]

# Check stack health
weave stack status

# Ingest data into stack (NEW in v0.10.1)
weave stack ingest <collection> <data-path> [--embedding <model>] [--chunk-size N]

# View component logs
weave stack logs [service] [--follow] [--tail 100]

# Run kubectl commands with auto-context
weave stack kubectl -- get pods
weave stack kubectl -- describe svc weave-stack-milvus

# Forward ports to services
weave stack port-forward milvus 19530:19530
weave stack port-forward dashboard 3000:3000

# Dashboard management (PM2)
weave stack dashboard start
weave stack dashboard stop
weave stack dashboard restart
weave stack dashboard status
weave stack dashboard logs

# Stop and cleanup
weave stack down
```

### Data Ingestion (NEW in v0.10.1)

Ingest data directly into your deployed stack with automatic connection handling:

```bash
# Basic ingestion
weave stack ingest Documents data/pdfs/

# With custom embedding model
weave stack ingest Docs data/ \
  --embedding text-embedding-3-large \
  --chunk-size 1000

# Parallel ingestion
weave stack ingest Docs data/ \
  --parallel-workers 4 \
  --batch-size 20

# Image ingestion
weave stack ingest Images data/images/ --type image
```

**Features:**

- Auto-detects deployed stack
- Port-forwards to Milvus internally
- Uses existing ingestion pipeline
- Progress tracking
- Supports all embedding models
- Parallel processing

**Complete RAG Workflow:**

```bash
weave stack up --runtime kind         # Deploy
weave stack ingest Docs data/         # Ingest
weave stack port-forward milvus 19530:19530  # Access
weave cols query Docs "search query"  # Query
```

### Dashboard Runtime Options

Weave Stack supports **PM2** for production-grade dashboard lifecycle management:

```yaml
# weave-stack.yaml
dashboard:
  enabled: true
  runtime: pm2  # Process manager with monitoring

  pm2:
    app_name: my-dashboard
    script: dist/index.js
    cwd: /path/to/frontend
    instances: 1
    max_memory_restart: "1G"
    autorestart: true
    env:
      NODE_ENV: production
      FRONTEND_PORT: 8050
```

**PM2 Features:**

- Automatic restarts on crashes
- Memory-based restart policies
- Log rotation and management
- Process monitoring
- Zero-downtime reloads

```bash
# Start dashboard
weave stack dashboard start

# Check status
weave stack dashboard status

# View logs
weave stack dashboard logs --follow

# Restart
weave stack dashboard restart

# Stop
weave stack dashboard stop
```

### Kubernetes Runtime Support

| Runtime | Type | Status | Use Case |
|---------|------|--------|----------|
| **kind** | Local | ✅ Ready | Development, testing |
| **minikube** | Local | ✅ Ready | Development, testing |
| **EKS** | AWS Cloud | 🚧 Planned | Production (AWS) |
| **GKE** | GCP Cloud | 🚧 Planned | Production (GCP) |

```bash
# Local development with Kind
weave stack up --runtime kind

# Local with Minikube
weave stack up --runtime minikube

# Skip cluster creation (use existing)
weave stack up --skip-cluster-creation
```

### Requirements

For local Kubernetes deployments:

```bash
# macOS
brew install kubectl helm kind

# Optional: Minikube (for local testing)
brew install minikube

# Linux
# kubectl: https://kubernetes.io/docs/tasks/tools/
# helm: https://helm.sh/docs/intro/install/
# kind: https://kind.sigs.k8s.io/docs/user/quick-start/
# minikube: https://minikube.sigs.k8s.io/docs/start/
```

#### Minikube Troubleshooting

**Podman memory limits**:

```bash
# Check current memory
podman machine list

# Increase if needed (requires restart)
podman machine stop
podman machine set --memory 8192 podman-machine-default
podman machine start
```

**Docker version requirements**:

- Requires Docker Desktop >= 20.10.0
- If using podman-as-docker, use podman driver instead

**Recommended**: Use Kind for local development (more reliable, faster startup)

### Testing

Basic integration tests (no K8s required):

```bash
./test-stack-basic.sh
```

Full K8s deployment tests (requires kubectl, helm, kind):

```bash
./test-stack-phase1.sh
```

### Architecture

Weave Stack uses:

- **Kubernetes** for container orchestration
- **Helm** for package management
- **PM2** for dashboard process management
- **kind/minikube** for local development
- **Custom Helm charts** generated from weave-stack.yaml

Files:

- `weave-stack.yaml` - Stack configuration
- `kubernetes/` - Generated Helm charts
- `.weave-state/` - Cluster state and metadata
- `ecosystem.config.js` - Generated PM2 config (when using PM2)

## Development

```bash
# Setup development environment (installs linters, PDF tools, etc.)
./setup.sh

# Run the standard local gate
./lint.sh
./build.sh
./test.sh --coverage
```

See [User Guide](docs/USER_GUIDE.md) for detailed development instructions.

## Built-in MCP server

The same `weave` binary can now serve MCP tools:

```bash
weave --config config.yaml mcp serve
weave --config config.yaml mcp serve --transport http --listen 127.0.0.1:8030
```

The default is stdio; HTTP exposes Streamable HTTP at `/mcp`. Existing MCP client
commands remain available. See the [migration status and client configuration](docs/MCP_CONSOLIDATION.md).
The REPL launches the built-in server automatically. `WEAVE_MCP_STDIO_PATH`
remains an optional external-server override. MCP is included in
[v0.17.0 and later](https://github.com/maximilien/weave-cli/releases/tag/v0.17.0).
The former [weave-mcp repository](https://github.com/maximilien/weave-mcp) is
archived; new MCP features and fixes are maintained here.

## Use with coding agents

Start with the [CLI, skill, and MCP quickstart](docs/AGENT_QUICKSTART.md).
Install the [Weave CLI skill](docs/AGENT_SKILL.md) for Codex, Claude Code, or
another Agent Skills-compatible agent. It covers CLI workflows and built-in MCP
setup, with explicit database selection and operation scope. This checkout
includes discovery links for Codex and Claude Code; personal installation makes
it available in other projects.

[v0.18.0](https://github.com/maximilien/weave-cli/releases/tag/v0.18.0) includes
platform binaries and `weave-cli-skill.zip`, covered by `checksums.txt`. In a
new agent session, invoke `$weave-cli` in Codex or `/weave-cli` in Claude Code.
The skill guides CLI/MCP usage; connect the MCP server separately to expose tools.

## Testing & Quality

### Test Coverage

The current local baseline is **85.42% statement coverage**
(`24,331 / 28,485`) after additional MCP contract tests, above the 85% checkpoint
and the required 80% floor. The v0.18.0 Linux release CI measured **84.02%**.
The earlier v0.16.0 release checkpoint was **86.01% statement coverage**
(`23,700 / 27,555`) with **98.54% function coverage** (`2,089 / 2,120`).
The Codecov project target is capped at 100%; patch coverage remains 80%.
See the [release notes](docs/releases/RELEASE_v0.16.0.md).

Integration lanes separately exercise CRUD, collection, semantic, BM25,
hybrid, metadata, and end-to-end workflows against supported databases.
See the [coverage plan](docs/tests/COVERAGE_PLAN.md) for package measurements
and the path toward the long-term 80% target.

### Running Tests

```bash
# Unit tests only (default)
./test.sh

# Integration tests (requires Docker)
go test -tags=integration ./src/pkg/vectordb/...

# Coverage report (coverage.out, coverage.html, coverage.txt)
./test.sh --coverage

# Specific VDB tests
go test -tags=integration -run TestIntegration_Milvus ./src/pkg/vectordb/milvus/
```

See the [Test Guide](docs/TEST_GUIDE.md) for integration lanes and the
[Coverage Plan](docs/tests/COVERAGE_PLAN.md) for the current quality campaign.

## Contributing

Contributions welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Run `./test.sh` and `./lint.sh`
5. Submit a pull request

## Links

### Video Demos

- **[Full Demo (5 min)](https://asciinema.org/a/LrKzmThBfDbTPISZzr8biP4dt)** -
  Complete feature walkthrough
- **[Quick Demo (2 min)](https://asciinema.org/a/HiAU7h1iJvZ2QdJe70ae3Cc0b)** -
  Quick overview
- **[REPL Demo](https://asciinema.org/a/U504HN4FSeMsOA0qS0os0NWUE)** -
  AI-powered natural language interface

### Interactive Demos

Run these scripts locally for hands-on demonstrations:

- **[Configuration Demo](demos/config-demo.sh)** - Interactive setup and
  configuration management
- **[Supabase Demo](demos/supabase-demo.sh)** - Supabase (PostgreSQL +
  pgvector) integration

See [demos/README.md](demos/README.md) for details.

### Resources

- **[GitHub Repository](https://github.com/maximilien/weave-cli)**
- **[Documentation](docs/)**
- **[User Guide](docs/USER_GUIDE.md)**

## Presentations

Recent presentations about Weave CLI:

- **[AI by the Bay (Nov 2025)](presentations/vdbs-ai-by-the-bay-11-25.pptx)** -
  Vector database management with AI agents
  - Event: [AI by the Bay Conference](https://ai.bythebay.io/)

- **[SV AI Demo 2 (Nov 2025)](presentations/vdbs-svai-demo-11-25.pptx)** -
  Multi-database vector management demo
  - Event: [SV AI Demo Meetup](https://luma.com/bs4fkbjs?tk=bNbVMV)

## License

MIT License - see [LICENSE](LICENSE) file for details.
