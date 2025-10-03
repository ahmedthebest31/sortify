package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var fileTypes = map[string][]string{
	"images":    {".jpg", ".jpeg", ".png", ".gif", ".bmp"},
	"videos":    {".mp4", ".mov", ".avi", ".mkv"},
	"documents": {".pdf", ".docx", ".txt", ".xlsx"},
	"audio":     {".mp3", ".wav", ".aac"},
	"archives":  {".zip", ".rar", ".tar", ".gz"},
}

func getCategory(ext string) string {
	for category, extensions := range fileTypes {
		for _, e := range extensions {
			if strings.EqualFold(ext, e) {
				return category
			}
		}
	}
	return "public"
}

func main() {
	workingDir := "./downloads" // Change this to your target folder
	files, err := os.ReadDir(workingDir)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		ext := filepath.Ext(file.Name())
		category := getCategory(ext)
		targetDir := filepath.Join(workingDir, category)

		os.MkdirAll(targetDir, os.ModePerm)
		oldPath := filepath.Join(workingDir, file.Name())
		newPath := filepath.Join(targetDir, file.Name())

		err := os.Rename(oldPath, newPath)
		if err != nil {
			fmt.Println("Error moving file:", err)
		} else {
			fmt.Printf("Moved %s to %s\n", file.Name(), category)
		}
	}
}