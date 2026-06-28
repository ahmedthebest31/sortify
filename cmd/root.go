package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/ahmedthebest31/sortify/organizer"
	"github.com/ahmedthebest31/sortify/types"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	config  types.Config
)

func defaultConfig() types.Config {
	return types.Config{
		LogLevel:           "info",
		LogPath:            "organizer.log",
		PrintSummary:       true,
		NumberWidth:        3,
		NumberPatchingMode: "none",
		SanitizeNames:      true,
		SanitizeOptions: types.SanitizeOptions{
			RemoveEmojis:   true,
			CollapseSpaces: true,
			NormalizeCase:  "lower",
		},
		Ignore: []string{".tmp", ".DS_Store", "thumbs.db"},
		Categories: map[string][]string{
			"images":    {".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg"},
			"videos":    {".mp4", ".mov", ".avi", ".mkv", ".webm"},
			"documents": {".pdf", ".docx", ".txt", ".xlsx", ".pptx", ".csv", ".md"},
			"audio":     {".mp3", ".wav", ".aac", ".flac", ".ogg"},
			"archives":  {".zip", ".rar", ".tar", ".gz", ".7z"},
			"code":      {".go", ".py", ".js", ".ts", ".html", ".css", ".java", ".rs", ".cpp", ".h"},
		},
	}
}

var rootCmd = &cobra.Command{
	Use:     "sortify",
	Short:   "High-performance file organizer CLI (zero-config, safety-first)",
	Version: Version,
	Long: `Sortify is a fast CLI tool that automatically organizes files in a directory 
into categorized folders based on file type. It supports interactive mode, 
dry-run previews, filename sanitization, number patching, and real-time 
watch mode. Built with safety guards to protect system directories.`,
	Run: func(cmd *cobra.Command, args []string) {
		dirFlagSet := cmd.Flags().Changed("dir")

		if !dirFlagSet {
			cwd := GetCWD()

			if isSensitive, reason := IsSensitiveDir(cwd); isSensitive {
				fmt.Printf("Error: refusing to run in sensitive directory: %s (%s)\n", cwd, reason)
				fmt.Println("Use --dir to specify a safe target directory.")
				os.Exit(1)
			}

			fmt.Printf("No --dir specified. Defaulting to current directory: %s\n", cwd)
			if !AskForConfirmation("Proceed with this directory?") {
				fmt.Println("Cancelled.")
				os.Exit(0)
			}

			prompt := &survey.Input{
				Message: "Directory to organize (leave empty for current):",
				Default: cwd,
			}
			var selectedDir string
			if err := survey.AskOne(prompt, &selectedDir); err != nil {
				fmt.Println("Error reading input:", err)
				os.Exit(1)
			}
			if selectedDir != "" {
				config.WorkingDir = selectedDir
			} else {
				config.WorkingDir = cwd
			}
		} else {
			if isSensitive, reason := IsSensitiveDir(config.WorkingDir); isSensitive {
				fmt.Printf("Warning: %s is a sensitive path (%s).\n", config.WorkingDir, reason)
				if !AskForConfirmation("Are you sure?") {
					os.Exit(0)
				}
			}
		}

		if err := config.Validate(); err != nil {
			fmt.Println("Configuration error:", err)
			os.Exit(1)
		}

		org := organizer.New(config)
		if err := org.Run(); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "path to config.json")
	rootCmd.PersistentFlags().StringVar(&config.WorkingDir, "dir", "", "directory to organize")
	rootCmd.PersistentFlags().BoolVar(&config.DryRun, "dry-run", false, "preview changes without moving files")
	rootCmd.PersistentFlags().BoolVar(&config.VerboseOutput, "verbose", false, "enable detailed logging")
}

func initConfig() {
	config = defaultConfig()

	path := cfgFile
	if path == "" {
		path = "config.json"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if cfgFile != "" {
			fmt.Println("Warning: could not read config file:", err)
		}
		return
	}

	var fileConfig types.Config
	if err := json.Unmarshal(data, &fileConfig); err != nil {
		fmt.Println("Warning: invalid config file:", err)
		return
	}

	if fileConfig.WorkingDir != "" {
		config.WorkingDir = fileConfig.WorkingDir
	}
	if fileConfig.LogLevel != "" {
		config.LogLevel = fileConfig.LogLevel
	}
	if fileConfig.LogPath != "" {
		config.LogPath = fileConfig.LogPath
	}
	if fileConfig.NumberPatchingMode != "" {
		config.NumberPatchingMode = fileConfig.NumberPatchingMode
	}
	if fileConfig.NumberWidth > 0 {
		config.NumberWidth = fileConfig.NumberWidth
	}
	if fileConfig.Ignore != nil {
		config.Ignore = fileConfig.Ignore
	}
	if fileConfig.Categories != nil {
		config.Categories = fileConfig.Categories
	}
	config.PatchNumbers = fileConfig.PatchNumbers
	config.DryRun = fileConfig.DryRun
	config.SanitizeNames = fileConfig.SanitizeNames
	config.SanitizeOptions = fileConfig.SanitizeOptions
	config.PrintSummary = fileConfig.PrintSummary
	config.VerboseOutput = fileConfig.VerboseOutput
}
