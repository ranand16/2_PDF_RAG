package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/ledongthuc/pdf"
)

func main() {
	fmt.Println("Simple RAG AI Agent")
	fmt.Println("======================")

	rag, err := NewRAGSystem()
	if err != nil {
		log.Fatalf("Error initializing RAG System: %v", err)
		return
	}

	fmt.Println("RAG System initialized successfully!", rag)

	if len(os.Args) > 1 {

		// 1. Get file name from the command line argument
		pdfPath := os.Args[1]
		fmt.Println("Processing path and loading PDF file:", pdfPath)
		if err != nil {
			log.Fatalf("Error processing PDF file: %v", err)
		}
		// 2. Start loading the PDF file into the RAG System
		err = rag.LoadPDF(pdfPath)
		if err != nil {
			log.Fatalf("Error loading PDF file: %v", err)
			return
		}
		fmt.Printf("PDF file '%s' loaded successfully!\n", pdfPath)
		fmt.Printf("Total documents in RAG System: %d\n", len(rag.documents))
		fmt.Printf("Document Name: %s, Total Chunks: %d\n", rag.documents[0].Name, len(rag.documents[0].Chunks))
	}

}

type RAGSystem struct {
	documents []Document
}

type Document struct {
	Name    string
	Content string
	Chunks  []string
}

func NewRAGSystem() (*RAGSystem, error) {
	return &RAGSystem{
		documents: make([]Document, 0),
	}, nil
}

func (r *RAGSystem) LoadPDF(filePath string) error {

	// 1. Open the PDF file usin the pdf library
	file, reader, err := pdf.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open PDF file: %w", err)
	}

	defer file.Close() // Ensuring the file is closed after processing

	// 2. Starting to extract text from each page of the PDF file
	var content strings.Builder
	totalPages := reader.NumPage() // gives me the total number of pages in the PDF file
	for pageIndex := 1; pageIndex <= totalPages; pageIndex++ {
		page := reader.Page(pageIndex) // gets the page object for the current page index
		if page.V.IsNull() {           // checks if the page is null, which means it couldn't be read properly and continues to the next page if that's the case
			continue
		}
		text, err := page.GetPlainText(nil) // extracts the plain text content from the page
		if err != nil {
			log.Printf("Error extracting text from page %d: %v", pageIndex, err)
			continue
		}
		content.WriteString(text) // appends the extracted text to the content builder
		content.WriteString("\n") // adds a newline after each page's content for better separation
	}

	// 3. After extracting text from all pages, we chunk the content into smaller pieces for better processing and indexing in the RAG System
	chunks := r.chunkText(content.String())
	log.Printf("Loaded PDF file: %s, total pages: %d, total chunks: %d", filePath, totalPages, len(chunks))
	doc := Document{
		Name:    filePath,
		Content: content.String(),
		Chunks:  chunks,
	}
	// 4. Finally, we add the document to the RAG System's list of documents
	r.documents = append(r.documents, doc)
	return nil
}

func (r *RAGSystem) chunkText(text string) []string {
	// 1. chunking the text into smaller pieces of 500 words each for better processing and indexing in the RAG System
	const chunkSize = 500         // Define the chunk size in terms of number of words
	words := strings.Fields(text) // Split the text into individual words using whitespace as the delimiter
	var chunks []string
	for i := 0; i < len(words); i += chunkSize {
		end := min(i+chunkSize, len(words))      // Calculate the end index for the current chunk, ensuring it doesn't exceed the total number of words
		chunk := strings.Join(words[i:end], " ") // Join the words in the current chunk back into a single string with spaces in between
		if len(strings.TrimSpace(chunk)) > 0 {   // Check if the chunk is not empty after trimming whitespace
			chunks = append(chunks, chunk) // Add the chunk to the list of chunks
		}
	}
	return chunks
}
