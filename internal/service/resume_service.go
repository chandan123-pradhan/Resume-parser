package service

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"resume-parser-api/internal/integrations"
	"resume-parser-api/internal/parser"
)

func HandleResumeUpload(file *multipart.FileHeader) (map[string]interface{}, error) {

	tempDir := "./tmp"
	err := os.MkdirAll(tempDir, os.ModePerm)
	if err != nil {
		return nil, err
	}

	filePath := filepath.Join(tempDir, file.Filename)

	err = saveFile(file, filePath)
	if err != nil {
		return nil, err
	}

	// 🔥 Step 1: Extract text
	text, err := parser.ExtractTextFromPDF(filePath)
	if err != nil {
		return nil, err
	}

	fmt.Println("📄 Extracted text length:", len(text))

	// ⚠️ Limit text (important for cost & speed)
	if len(text) > 5000 {
		text = text[:5000]
	}

	// 🔥 Step 2: Call OpenAI
	fmt.Println("🔥 Calling OpenAI...")

	aiResponse, err := integrations.ExtractResumeData(text)
	if err != nil {
		return nil, err
	}

	fmt.Println("✅ OpenAI response received")

	// 🔥 Final response
	return map[string]interface{}{
		"parsed_data": aiResponse,
	}, nil
}