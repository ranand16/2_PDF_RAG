package loader

import (
	"fmt"
	"log"
	"strings"

	"github.com/ledongthuc/pdf"
)

// PDFLoader handles loading and extracting text from PDF files.
type PDFLoader struct{}

// NewPDFLoader creates a new PDFLoader instance.
func NewPDFLoader() *PDFLoader {
	return &PDFLoader{}
}

// LoadAndExtractText opens a PDF file and extracts all text content from it.
func (pl *PDFLoader) LoadAndExtractText(filePath string) (text string, pageCount int, err error) {
	// Open the PDF file
	file, reader, err := pdf.Open(filePath)
	if err != nil {
		return "", 0, fmt.Errorf("failed to open PDF file: %w", err)
	}
	defer file.Close()

	// Extract text from each page
	var content strings.Builder
	pageCount = reader.NumPage()

	for pageIndex := 1; pageIndex <= pageCount; pageIndex++ {
		page := reader.Page(pageIndex)
		if page.V.IsNull() {
			continue
		}

		pageText, err := page.GetPlainText(nil)
		if err != nil {
			log.Printf("Error extracting text from page %d: %v", pageIndex, err)
			continue
		}

		content.WriteString(pageText)
		content.WriteString("\n")
	}

	return content.String(), pageCount, nil
}
