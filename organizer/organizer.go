package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ahmedthebest31/sortify/types"
)

type Organizer struct {
	Config types.Config
	Stats  *types.RunStats
}

func New(config types.Config) *Organizer {
	return &Organizer{
		Config: config,
		Stats:  &types.RunStats{},
	}
}

func (o *Organizer) Run() error {
	o.LogHeader()

	files, err := os.ReadDir(o.Config.WorkingDir)
	if err != nil {
		o.LogAction("Error reading directory: " + err.Error())
		return fmt.Errorf("error reading directory: %w", err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		o.Stats.Scanned++

		if err := o.OrganizeFile(filepath.Join(o.Config.WorkingDir, file.Name())); err != nil {
			o.Stats.Errors++
			o.LogAction(fmt.Sprintf("Error processing %s: %v", file.Name(), err))
		}
	}

	o.PrintAndLogSummary()
	return nil
}

func (o *Organizer) OrganizeFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	originalName := info.Name()

	if o.shouldIgnore(originalName) {
		o.Stats.Ignored++
		if o.Config.VerboseOutput {
			fmt.Printf("Ignored: %s\n", originalName)
		}
		o.LogAction("Ignored: " + originalName)
		return nil
	}

	finalName := originalName
	if o.Config.SanitizeNames {
		finalName = sanitizeFilename(finalName, o.Config.SanitizeOptions)
	}
	if o.Config.PatchNumbers {
		finalName = patchFilename(finalName, o.Config.NumberWidth, o.Config.NumberPatchingMode)
	}

	ext := filepath.Ext(originalName)
	category := getCategory(ext, o.Config.Categories)
	targetDir := filepath.Join(o.Config.WorkingDir, category)

	// Ensure unique filename
	finalName = o.handleDuplicate(targetDir, finalName)
	newPath := filepath.Join(targetDir, finalName)

	if o.Config.DryRun {
		msg := fmt.Sprintf("[Dry Run] Would move '%s' -> '%s'", originalName, filepath.Join(category, finalName))
		if o.Config.VerboseOutput {
			fmt.Println(msg)
		}
		if o.Config.LogLevel == "debug" {
			o.LogAction(msg)
		}
		return nil
	}

	if err := os.MkdirAll(targetDir, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.Rename(path, newPath); err != nil {
		return fmt.Errorf("failed to move file: %w", err)
	}

	o.Stats.Moved++
	msg := fmt.Sprintf("Moved %s -> %s", originalName, finalName)
	if o.Config.VerboseOutput {
		fmt.Println(msg)
	}
	o.LogAction(msg)

	return nil
}

func (o *Organizer) shouldIgnore(name string) bool {
	lower := strings.ToLower(name)
	for _, item := range o.Config.Ignore {
		if strings.Contains(lower, strings.ToLower(item)) {
			return true
		}
	}
	return false
}

func (o *Organizer) handleDuplicate(dir, name string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)

	// If file doesn't exist, return original name
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return name
	}

	// Try to find a unique name
	for i := 1; i < 1000; i++ {
		newName := fmt.Sprintf("%s (%d)%s", base, i, ext)
		newPath := filepath.Join(dir, newName)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newName
		}
	}

	// Fallback to timestamp if 1000 attempts fail
	return fmt.Sprintf("%s_%d%s", base, time.Now().Unix(), ext)
}
