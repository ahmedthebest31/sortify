package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	WorkingDir string              `json:"workingDir"`
	Categories map[string][]string `json:"categories"`
}

var fileTypes = map[string][]string{
	"images":    {".jpg", ".jpeg", ".png", ".gif", ".bmp"},
	"videos":    {".mp4", ".mov", ".avi", ".mkv"},
	"documents": {".pdf", ".docx", ".txt", ".xlsx"},
	"audio":     {".mp3", ".wav", ".aac"},
	"archives":  {".zip", ".rar", ".tar", ".gz"},
}

func loadOrCreateConfig(path string) (Config, error) {
	var config Config

	if _, err := os.Stat(path); err == nil {
		data, err := os.ReadFile(path)
		if err != nil {
			return config, err
		}
		err = json.Unmarshal(data, &config)
		return config, err
	}

	config = Config{
		WorkingDir: "./downloads",
		Categories: fileTypes,
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return config, err
	}
	err = os.WriteFile(path, data, 0644)
	return config, err
}

func getCategory(ext string, categories map[string][]string) string {
	for category, extensions := range categories {
		for _, e := range extensions {
			if strings.EqualFold(ext, e) {
				return category
			}
		}
	}
	return "public"
}

func main() {
	config, err := loadOrCreateConfig("config.json")
	if err != nil {
		fmt.Println("Error loading config:", err)
		return
	}

	workingDir := config.WorkingDir
	categories := config.Categories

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
		category := getCategory(ext, categories)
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