package main

import (
	"os"
	"strings"
	"testing"
)

func TestValidateCaption_InvalidExtension(t *testing.T) {
	results := ValidateCaption("file.xyz")

	if len(results) == 0 {
		t.Fatalf("expected an error for invalid extension, got none")
	}
}

func TestValidateCaption_EmptyFile(t *testing.T) {
	tmp := "empty.srt"
	os.WriteFile(tmp, []byte(""), 0644)
	defer os.Remove(tmp)

	results := ValidateCaption(tmp)

	found := false
	for _, r := range results {
		if strings.Contains(r, "Caption file is empty") {
			found = true
		}
	}

	if !found {
		t.Fatalf("expected empty file error, got: %v", results)
	}
}

func TestValidateCaption_MissingTimestamps(t *testing.T) {
	tmp := "notimestamps.srt"
	os.WriteFile(tmp, []byte("This has no timestamps"), 0644)
	defer os.Remove(tmp)

	results := ValidateCaption(tmp)

	found := false
	for _, r := range results {
		if strings.Contains(r, "Missing timestamp markers") {
			found = true
		}
	}

	if !found {
		t.Fatalf("expected timestamp error, got: %v", results)
	}
}

func TestValidateCaption_IncorrectLanguage(t *testing.T) {
	tmp := "spanish.srt"
	os.WriteFile(tmp, []byte("hola amigo"), 0644)
	defer os.Remove(tmp)

	results := ValidateCaption(tmp)

	found := false
	for _, r := range results {
		if strings.Contains(r, "incorrect_language") {
			found = true
		}
	}

	if !found {
		t.Fatalf("expected incorrect_language error, got: %v", results)
	}
}
func TestValidateCaption_ValidFile(t *testing.T) {
	tmp := "valid.srt"
	content := `1
00:00:01,000 --> 00:00:04,000
Hello world

2
00:00:05,000 --> 00:00:08,000
This is a valid caption file.
`
	err := os.WriteFile(tmp, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmp)

	results := ValidateCaption(tmp)

	if len(results) != 0 {
		t.Fatalf("expected no validation errors for valid file, got: %v", results)
	}
}

