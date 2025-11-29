package organizer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ahmedthebest31/sortify/types"
)

func TestOrganizer_OrganizeFile(t *testing.T) {
	// Setup temporary directory
	tmpDir, err := os.MkdirTemp("", "organizer_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a test file
	testFile := filepath.Join(tmpDir, "test.jpg")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	config := types.Config{
		WorkingDir: tmpDir,
		Categories: map[string][]string{
			"images": {".jpg"},
		},
		SanitizeNames: true,
		SanitizeOptions: types.SanitizeOptions{
			NormalizeCase: "lower",
		},
	}

	org := New(config)

	// Test organization
	if err := org.OrganizeFile(testFile); err != nil {
		t.Errorf("OrganizeFile() error = %v", err)
	}

	// Verify file moved
	expectedPath := filepath.Join(tmpDir, "images", "test.jpg")
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Errorf("File was not moved to expected path: %s", expectedPath)
	}
}

func TestOrganizer_HandleDuplicate(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "organizer_dup_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	config := types.Config{WorkingDir: tmpDir}
	org := New(config)

	// Create existing file
	existingFile := filepath.Join(tmpDir, "file.txt")
	if err := os.WriteFile(existingFile, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Test duplicate handling
	newName := org.handleDuplicate(tmpDir, "file.txt")
	if newName == "file.txt" {
		t.Error("handleDuplicate() should return a new name for existing file")
	}
	if newName != "file (1).txt" {
		t.Errorf("Expected 'file (1).txt', got '%s'", newName)
	}
}
