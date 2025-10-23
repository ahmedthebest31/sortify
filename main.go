package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go-file-organizer/setup"
	"go-file-organizer/types"
)



func loadOrCreateConfig(path string) (types.Config, error) {
	var config types.Config

	if _, err := os.Stat(path); err == nil {
		data, err := os.ReadFile(path)
		if err != nil {
			return config, err
		}
		err = json.Unmarshal(data, &config)
		return config, err
	} else if os.IsNotExist(err) {
		fmt.Print("Configuration file not found. Would you like to create a default one? (y/n): ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))

		if input == "y" || input == "yes" {
			fmt.Println("Creating default configuration file...")
			config = types.Config{
				WorkingDir:    "./downloads",
				PatchNumbers:  true,
				NumberWidth:   3,
				NumberPatchingMode: "all",
				DryRun:        true,
				LogLevel:      "info",
				SanitizeNames: false,
				SanitizeOptions: types.SanitizeOptions{
					RemoveEmojis:   true,
					CollapseSpaces: true,
					NormalizeCase:  "lower",
				},
				PrintSummary:  true,
				VerboseOutput: false,
				Ignore:        []string{".tmp", ".DS_Store", "thumbs.db"},
				Categories:    types.DefaultFileTypes,
			}
			data, err := json.MarshalIndent(config, "", "  ")
			if err != nil {
				return config, err
			}
			err = os.WriteFile(path, data, 0644)
			return config, err
		} else {
			if err := setup.RunConfigWizard(path); err != nil {
				return config, fmt.Errorf("error running configuration wizard: %w", err)
			}
			// Reload the config after the wizard creates it
			data, err := os.ReadFile(path)
			if err != nil {
				return config, err
			}
			err = json.Unmarshal(data, &config)
			return config, err
		}
	} else {
		// Some other error occurred
		return config, err
	}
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

func sanitizeFilename(name string, opts types.SanitizeOptions) string {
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



func patchFilename(name string, width int, mode string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)

	re := regexp.MustCompile(`-?\d+`)
	numbers := re.FindAllString(base, -1)

	if len(numbers) > 0 {
		switch mode {
		case "first":
			firstNum := numbers[0]
			num, _ := strconv.Atoi(firstNum)
			padded := fmt.Sprintf("%0*d", width, num)
			base = strings.Replace(base, firstNum, padded, 1)
		case "all":
			for _, numStr := range numbers {
				num, _ := strconv.Atoi(numStr)
				padded := fmt.Sprintf("%0*d", width, num)
				base = strings.Replace(base, numStr, padded, 1)
			}
		}
	}

	return base + ext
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

func printAndLogSummary(stats types.RunStats, config types.Config) {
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
	stats := types.RunStats{}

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
			finalName = patchFilename(finalName, config.NumberWidth, config.NumberPatchingMode)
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