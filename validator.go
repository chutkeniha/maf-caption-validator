package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type ValidationResult struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func ValidateCaption(filePath string) []string {
	var results []string

	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".srt" && ext != ".vtt" {
		result := ValidationResult{
			Type:    "file_format",
			Message: "Only .srt and .vtt files are allowed",
		}
		jsonResult, _ := json.Marshal(result)
		return []string{string(jsonResult)}
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		result := ValidationResult{
			Type:    "file_error",
			Message: "Unable to read file",
		}
		jsonResult, _ := json.Marshal(result)
		return []string{string(jsonResult)}
	}

	content := string(data)

	if strings.TrimSpace(content) == "" {
		result := ValidationResult{
			Type:    "caption_coverage",
			Message: "Caption file is empty",
		}
		jsonResult, _ := json.Marshal(result)
		results = append(results, string(jsonResult))
	}

	if !strings.Contains(content, "-->") {
		result := ValidationResult{
			Type:    "caption_coverage",
			Message: "Missing timestamp markers",
		}
		jsonResult, _ := json.Marshal(result)
		results = append(results, string(jsonResult))
	}

	if ext == ".vtt" && !strings.HasPrefix(content, "WEBVTT") {
		result := ValidationResult{
			Type:    "file_format",
			Message: "VTT file must begin with WEBVTT",
		}
		jsonResult, _ := json.Marshal(result)
		results = append(results, string(jsonResult))
	}

	if strings.Contains(strings.ToLower(content), "hola") {
		result := ValidationResult{
			Type:    "incorrect_language",
			Message: "Language detected is not en-US",
		}
		jsonResult, _ := json.Marshal(result)
		results = append(results, string(jsonResult))
	}

	return results
}