package document

// Document represents a loaded document in the RAG system.
// It stores the document's metadata and chunk information.
type Document struct {
	Name    string   // Name is the identifier/path of the document
	Content string   // Content is the full text content of the document
	Chunks  []string // Chunks contains the document split into smaller pieces
}
