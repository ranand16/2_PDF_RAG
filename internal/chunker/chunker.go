package chunker

import "strings"

// TextChunker handles the breaking of text into smaller chunks
// for better processing and indexing in the RAG system.
type TextChunker struct {
	chunkSize int
}

// NewTextChunker creates a new TextChunker with the specified chunk size in words.
func NewTextChunker(chunkSize int) *TextChunker {
	if chunkSize <= 0 {
		chunkSize = 500 // default chunk size
	}
	return &TextChunker{
		chunkSize: chunkSize,
	}
}

// Chunk splits the provided text into smaller chunks based on word count.
func (tc *TextChunker) Chunk(text string) []string {
	words := strings.Fields(text)
	var chunks []string

	for i := 0; i < len(words); i += tc.chunkSize {
		end := min(i+tc.chunkSize, len(words))
		chunk := strings.Join(words[i:end], " ")

		if len(strings.TrimSpace(chunk)) > 0 {
			chunks = append(chunks, chunk)
		}
	}

	return chunks
}

// min returns the minimum of two integers.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
