package rag

import (
	"fmt"
	"log"

	"2_RAG/internal/chunker"
	"2_RAG/internal/document"
	"2_RAG/internal/loader"
)

// System represents the RAG (Retrieval-Augmented Generation) system.
// It manages documents, handles PDF loading, and text chunking for the RAG pipeline.
type System struct {
	documents   []document.Document
	pdfLoader   *loader.PDFLoader
	textChunker *chunker.TextChunker
}

// NewSystem creates a new RAG system with default configurations.
func NewSystem() (*System, error) {
	return &System{
		documents:   make([]document.Document, 0),
		pdfLoader:   loader.NewPDFLoader(),
		textChunker: chunker.NewTextChunker(500),
	}, nil
}

// LoadPDF loads a PDF file into the RAG system.
func (s *System) LoadPDF(filePath string) error {
	// Extract text from PDF
	content, pageCount, err := s.pdfLoader.LoadAndExtractText(filePath)
	if err != nil {
		return fmt.Errorf("failed to load PDF: %w", err)
	}

	// Chunk the content
	chunks := s.textChunker.Chunk(content)

	// Create document and add to system
	doc := document.Document{
		Name:    filePath,
		Content: content,
		Chunks:  chunks,
	}

	s.documents = append(s.documents, doc)

	log.Printf("Loaded PDF file: %s, total pages: %d, total chunks: %d", filePath, pageCount, len(chunks))

	return nil
}

// GetDocuments returns all documents currently stored in the RAG system.
func (s *System) GetDocuments() []document.Document {
	return s.documents
}

// GetDocumentCount returns the number of documents in the RAG system.
func (s *System) GetDocumentCount() int {
	return len(s.documents)
}
