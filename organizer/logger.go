package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (o *Organizer) logPath() string {
	if o.Config.LogPath != "" {
		if filepath.IsAbs(o.Config.LogPath) {
			return o.Config.LogPath
		}
		return filepath.Join(o.Config.WorkingDir, o.Config.LogPath)
	}
	return filepath.Join(o.Config.WorkingDir, "organizer.log")
}

func (o *Organizer) writeLog(message string) {
	if o.Config.LogLevel == "silent" {
		return
	}
	path := o.logPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Println("Error creating log directory:", err)
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error writing to log:", err)
		return
	}
	defer f.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("[%s] %s\n", timestamp, message)
	if _, err := f.WriteString(entry); err != nil {
		fmt.Println("Error writing log entry:", err)
	}
}

func (o *Organizer) LogAction(message string) {
	o.writeLog(message)
}

func (o *Organizer) LogHeader() {
	header := fmt.Sprintf("\n--- Organizer Run: %s ---\n", time.Now().Format("2006-01-02 15:04:05"))
	o.writeLog(header)
}

func (o *Organizer) PrintAndLogSummary() {
	if !o.Config.PrintSummary {
		return
	}

	summary := fmt.Sprintf(
		"\nSummary:\nScanned: %d\nMoved: %d\nIgnored: %d\nErrors: %d\n",
		o.Stats.Scanned, o.Stats.Moved, o.Stats.Ignored, o.Stats.Errors,
	)

	fmt.Println(summary)
	o.writeLog(strings.ReplaceAll(summary, "\n", " | "))
}
