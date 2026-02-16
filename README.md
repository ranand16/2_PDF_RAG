# RAG AI Agent

A production-grade Retrieval-Augmented Generation (RAG) system written in Go.

## Project Structure

```
2_RAG/
├── cmd/
│   └── rag-agent/
│       └── main.go              # CLI entry point
├── internal/
│   ├── rag/
│   │   └── system.go            # Core RAG system logic
│   ├── document/
│   │   └── types.go             # Document types and structures
│   ├── loader/
│   │   └── pdf.go               # PDF loading and text extraction
│   └── chunker/
│       └── chunker.go           # Text chunking logic
├── main.go                       # Root entry point documentation
├── go.mod                        # Go module definition
└── README.md                     # This file
```

## Package Organization

### `cmd/rag-agent`

Contains the command-line interface and entry point for the application. This is where users interact with the RAG system.

### `internal/rag`

**The core RAG system package.** Manages the overall system, coordinates document loading, and text processing. Depends on other internal packages.

- `System`: Main struct that orchestrates the RAG pipeline
- `NewSystem()`: Factory function to initialize a new RAG system
- `LoadPDF()`: Method to load and process PDF files
- `GetDocuments()`: Retrieves loaded documents
- `GetDocumentCount()`: Returns the number of documents

### `internal/document`

**Data structures and types for documents.** Defines the Document type used throughout the system.

- `Document`: Represents a loaded document with name, content, and chunks

### `internal/loader`

**PDF loading and text extraction.** Handles all PDF file operations.

- `PDFLoader`: Loads PDF files and extracts text
- `LoadAndExtractText()`: Extracts text from PDF pages

### `internal/chunker`

**Text chunking and processing.** Splits large text into manageable pieces for the RAG pipeline.

- `TextChunker`: Chunks text by word count
- `Chunk()`: Splits text into smaller chunks
- Default chunk size: 500 words

## Building and Running

### Run directly:

```bash
go run ./cmd/rag-agent <path-to-pdf-file>
```

### Build executable:

```bash
go build -o rag ./cmd/rag-agent
./rag <path-to-pdf-file>
```

### With version flag:

```bash
go run ./cmd/rag-agent -version
```

## Dependencies

- `github.com/ledongthuc/pdf` - PDF parsing library

## Design Principles

- **Separation of Concerns**: Each package has a single responsibility
- **Internal Packages**: `internal/` packages are not meant to be imported by external projects
- **CLI Package**: `cmd/` contains the CLI implementation and main entry points
- **Testability**: Clean interfaces make the code easy to test
- **Modularity**: Easy to extend with new loaders (DOCX, TXT) or chunking strategies

## Future Enhancements

- Add more document loaders (DOCX, TXT, Markdown)
- Implement semantic search and retrieval
- Add embedding generation
- Support for different chunking strategies
- Configuration management
- Logging framework integration
