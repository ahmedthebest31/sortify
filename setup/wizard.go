package setup

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ahmedthebest31/sortify/types"
)

func Prompt(message string, defaultValue string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s [%s]: ", message, defaultValue)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultValue
	}
	return input
}

func RunConfigWizard(path string) error {
	fmt.Println("🧙 Welcome to the Config Wizard!")
	fmt.Println("Answer the following questions to customize your config.")

	config := types.Config{
		WorkingDir:         Prompt("Working directory", "./downloads"),
		PatchNumbers:       strings.ToLower(Prompt("Enable number patching (y/n)", "y")) == "y",
		NumberPatchingMode: Prompt("Number patching mode (first/all/none)", "all"),
		DryRun:             strings.ToLower(Prompt("Enable dry run mode (y/n)", "y")) == "y",
		LogLevel:           Prompt("Log level (silent/info/debug)", "info"),
		SanitizeNames:      strings.ToLower(Prompt("Enable filename sanitization (y/n)", "n")) == "y",
		PrintSummary:       strings.ToLower(Prompt("Print summary report (y/n)", "y")) == "y",
		VerboseOutput:      strings.ToLower(Prompt("Enable verbose output (y/n)", "n")) == "y",
		Ignore:             []string{".tmp", ".DS_Store", "thumbs.db"},
	}

	numWidthStr := Prompt("Number width", "3")
	numWidth, err := strconv.Atoi(numWidthStr)
	if err != nil {
		fmt.Printf("Invalid number width provided. Using default value (3).\n")
		numWidth = 3
	}
	config.NumberWidth = numWidth

	if config.SanitizeNames {
		config.SanitizeOptions = types.SanitizeOptions{
			RemoveEmojis:   strings.ToLower(Prompt("Remove emojis (y/n)", "y")) == "y",
			CollapseSpaces: strings.ToLower(Prompt("Collapse spaces (y/n)", "y")) == "y",
			NormalizeCase:  Prompt("Normalize case (lower/upper/none)", "lower"),
		}
	}

	// Ask user if they want to customize categories
	customizeCategories := strings.ToLower(Prompt("Do you want to customize file categories? (y/n)", "n"))
	if customizeCategories == "y" {
		fmt.Println("Enter custom file categories. Type 'done' when finished.")
		customCategories := make(map[string][]string)
		for {
			category := Prompt("Category name (e.g., 'code', 'music')", "")
			if category == "done" {
				break
			}
			if category == "" {
				continue
			}
			extensions := Prompt("File extensions (comma-separated, e.g., '.go,.js,.py')", "")
			if extensions != "" {
				extList := strings.Split(extensions, ",")
				for i, ext := range extList {
					extList[i] = strings.TrimSpace(ext)
				}
				customCategories[category] = extList
			}
		}
		config.Categories = customCategories
	} else {
		config.Categories = types.DefaultFileTypes
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return err
	}

	fmt.Println("\n✅ Config file created successfully!")
	return nil
}
