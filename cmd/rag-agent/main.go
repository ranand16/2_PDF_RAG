package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"2_RAG/internal/rag"
)

const version = "0.1.0"

func main() {
	// Define CLI flags
	versionFlag := flag.Bool("version", false, "Print version information")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("RAG Agent v%s\n", version)
		os.Exit(0)
	}

	fmt.Println("Simple RAG AI Agent")
	fmt.Println("======================")

	// Initialize RAG system
	ragSystem, err := rag.NewSystem()
	if err != nil {
		log.Fatalf("Error initializing RAG System: %v", err)
	}

	fmt.Println("RAG System initialized successfully!")

	// Check if a PDF file path was provided
	args := flag.Args()
	if len(args) > 0 {
		pdfPath := args[0]

		// Load PDF into RAG system
		fmt.Printf("Processing and loading PDF file: %s\n", pdfPath)
		err = ragSystem.LoadPDF(pdfPath)
		if err != nil {
			log.Fatalf("Error loading PDF file: %v", err)
		}

		// Print statistics
		fmt.Printf("PDF file '%s' loaded successfully!\n", pdfPath)
		documents := ragSystem.GetDocuments()
		if len(documents) > 0 {
			fmt.Printf("Total documents in RAG System: %d\n", ragSystem.GetDocumentCount())
			fmt.Printf("Document Name: %s, Total Chunks: %d\n", documents[0].Name, len(documents[0].Chunks))
		}
	} else {
		fmt.Println("Usage: rag-agent [flags] <pdf-file>")
		fmt.Println("Flags:")
		flag.PrintDefaults()
	}
}
