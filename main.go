package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type SanitizeOptions struct {
	RemoveEmojis   bool   `json:"removeEmojis"`
	CollapseSpaces bool   `json:"collapseSpaces"`
	NormalizeCase  string `json:"normalizeCase"` // "lower", "upper", "none"
}

type Config struct {
	WorkingDir      string              `json:"workingDir"`
	PatchNumbers    bool                `json:"patchNumbers"`
	NumberWidth     int                 `json:"numberWidth"`
	DryRun          bool                `json:"dryRun"`
	LogLevel        string              `json:"logLevel"`
	SanitizeNames   bool                `json:"sanitizeNames"`
	SanitizeOptions SanitizeOptions     `json:"sanitizeOptions"`
	PrintSummary    bool                `json:"printSummary"`
	VerboseOutput   bool                `json:"verboseOutput"`
	Ignore          []string            `json:"ignore"`
	Categories      map[string][]string `json:"categories"`
}

type RunStats struct {
	Scanned int
	Moved   int
	Ignored int
	Errors  int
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
		WorkingDir:    "./downloads",
		PatchNumbers:  true,
		NumberWidth:   3,
		DryRun:        true,
		LogLevel:      "info",
		SanitizeNames: false,
		SanitizeOptions: SanitizeOptions{
			RemoveEmojis:   true,
			CollapseSpaces: true,
			NormalizeCase:  "lower",
		},
		PrintSummary:  true,
		VerboseOutput: false,
		Ignore:        []string{".tmp", ".DS_Store", "thumbs.db"},
		Categories:    defaultFileTypes,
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

func sanitizeFilename(name string, opts SanitizeOptions) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)

	if opts.RemoveEmojis {
		base = strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsSpace(r) {
				return r
			}
			return -1
		}, base)
	}

	if opts.CollapseSpaces {
		base = strings.Join(strings.Fields(base), " ")
	}

	switch opts.NormalizeCase {
	case "lower":
		base = strings.ToLower(base)
	case "upper":
		base = strings.ToUpper(base)
	}

	return base + ext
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

func logAction(logLevel string, message string) {
	if logLevel == "silent" {
		return
	}
	f, err := os.OpenFile("organizer.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error writing to log:", err)
		return
	}
	defer f.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("[%s] %s\n", timestamp, message)
	f.WriteString(entry)
}

func logHeader(logLevel string) {
	if logLevel == "silent" {
		return
	}
	f, err := os.OpenFile("organizer.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error writing log header:", err)
		return
	}
	defer f.Close()

	header := fmt.Sprintf("\n--- Organizer Run: %s ---\n", time.Now().Format("2006-01-02 15:04:05"))
	f.WriteString(header)
}

func printAndLogSummary(stats RunStats, config Config) {
	if !config.PrintSummary {
		return
	}

	summary := fmt.Sprintf(
		"\nSummary:\nScanned: %d\nMoved: %d\nIgnored: %d\nErrors: %d\n",
		stats.Scanned, stats.Moved, stats.Ignored, stats.Errors,
	)

	fmt.Println(summary)
	logAction(config.LogLevel, strings.ReplaceAll(summary, "\n", " | "))
}

func main() {
	config, err := loadOrCreateConfig("config.json")
	if err != nil {
		fmt.Println("Error loading config:", err)
		return
	}

	logHeader(config.LogLevel)

	workingDir := config.WorkingDir
	categories := config.Categories
	ignoreList := config.Ignore
	stats := RunStats{}

	files, err := os.ReadDir(workingDir)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		logAction(config.LogLevel, "Error reading directory: "+err.Error())
		return
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		stats.Scanned++

		originalName := file.Name()
		if shouldIgnore(originalName, ignoreList) {
			stats.Ignored++
			if config.VerboseOutput {
				fmt.Printf("Ignored: %s\n", originalName)
			}
			logAction(config.LogLevel, "Ignored: "+originalName)
			continue
		}

		finalName := originalName
		if config.SanitizeNames {
			finalName = sanitizeFilename(finalName, config.SanitizeOptions)
		}
		if config.PatchNumbers {
			finalName = patchFilenameSmart(finalName, config.NumberWidth)
		}

		ext := filepath.Ext(originalName)
		category := getCategory(ext, categories)
		targetDir := filepath.Join(workingDir, category)

		oldPath := filepath.Join(workingDir, originalName)
		newPath := filepath.Join(targetDir, finalName)

		if config.DryRun {
			msg := fmt.Sprintf("[Dry Run] Would move '%s' → '%s'", originalName, filepath.Join(category, finalName))
			if config.VerboseOutput {
				fmt.Println(msg)
			}
			if config.LogLevel == "debug" {
				logAction(config.LogLevel, msg)
			}
		} else {
			err := os.MkdirAll(targetDir, os.ModePerm)
			if err != nil {
				stats.Errors++
				fmt.Println("Error creating folder:", err)
				logAction(config.LogLevel, "Error creating folder: "+err.Error())
				continue
			}
			err = os.Rename(oldPath, newPath)
			if err != nil {
				stats.Errors++
				fmt.Println("Error moving file:", err)
				logAction(config.LogLevel, "Error moving file: "+err.Error())
			} else {
				stats.Moved++
				msg := fmt.Sprintf("Moved %s → %s", originalName, finalName)
				if config.VerboseOutput {
					fmt.Println(msg)
				}
				logAction(config.LogLevel, msg)
			}
		}
	}

	printAndLogSummary(stats, config)
}