package organizer

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func (o *Organizer) LogAction(message string) {
	if o.Config.LogLevel == "silent" {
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

func (o *Organizer) LogHeader() {
	if o.Config.LogLevel == "silent" {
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

func (o *Organizer) PrintAndLogSummary() {
	if !o.Config.PrintSummary {
		return
	}

	summary := fmt.Sprintf(
		"\nSummary:\nScanned: %d\nMoved: %d\nIgnored: %d\nErrors: %d\n",
		o.Stats.Scanned, o.Stats.Moved, o.Stats.Ignored, o.Stats.Errors,
	)

	fmt.Println(summary)
	o.LogAction(strings.ReplaceAll(summary, "\n", " | "))
}
