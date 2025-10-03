package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	WorkingDir   string              `json:"workingDir"`
	PatchNumbers bool                `json:"patchNumbers"`
	NumberWidth  int                 `json:"numberWidth"`
	DryRun       bool                `json:"dryRun"`
	Ignore       []string            `json:"ignore"`
	Categories   map[string][]string `json:"categories"`
}

var defaultFileTypes = map[string][]string{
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
		WorkingDir:   "./downloads",
		PatchNumbers: true,
		NumberWidth:  3,
		DryRun:       true,
		Ignore:       []string{"thumbs.db", ".DS_Store", ".tmp"},
		Categories:   defaultFileTypes,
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

func patchFilenameSmart(name string, width int) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)

	segments := strings.Split(base, " ")
	for i, segment := range segments {
		trimmed := strings.TrimSpace(segment)
		if isNumeric(trimmed) {
			num := toInt(trimmed)
			padded := fmt.Sprintf("%0*d", width, num)
			segments[i] = strings.Replace(segment, trimmed, padded, 1)
		}
	}

	return strings.Join(segments, " ") + ext
}

func isNumeric(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

func shouldIgnore(name string, ignoreList []string) bool {
	lower := strings.ToLower(name)
	for _, item := range ignoreList {
		if strings.Contains(lower, strings.ToLower(item)) {
			return true
		}
	}
	return false
}

func main() {
	config, err := loadOrCreateConfig("config.json")
	if err != nil {
		fmt.Println("Error loading config:", err)
		return
	}

	workingDir := config.WorkingDir
	categories := config.Categories
	ignoreList := config.Ignore

	files, err := os.ReadDir(workingDir)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		originalName := file.Name()
		if shouldIgnore(originalName, ignoreList) {
			fmt.Printf("Ignored: %s\n", originalName)
			continue
		}

		ext := filepath.Ext(originalName)
		category := getCategory(ext, categories)
		targetDir := filepath.Join(workingDir, category)

		finalName := originalName
		if config.PatchNumbers {
			finalName = patchFilenameSmart(originalName, config.NumberWidth)
		}

		oldPath := filepath.Join(workingDir, originalName)
		newPath := filepath.Join(targetDir, finalName)

		if config.DryRun {
			fmt.Printf("[Dry Run] Would move '%s' → '%s'\n", originalName, filepath.Join(category, finalName))
		} else {
			err := os.MkdirAll(targetDir, os.ModePerm)
			if err != nil {
				fmt.Println("Error creating folder:", err)
				continue
			}
			err = os.Rename(oldPath, newPath)
			if err != nil {
				fmt.Println("Error moving file:", err)
			} else {
				fmt.Printf("Moved %s → %s\n", originalName, finalName)
			}
		}
	}
}