package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/ahmedthebest31/sortify/organizer"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch a directory and organize files as they arrive",
	Long: `Monitor a directory for new files in real time. 
When a new file is created, it is automatically organized into the appropriate 
category folder. Supports recursive watching of subdirectories.`,
	Run: func(cmd *cobra.Command, args []string) {
		dir := config.WorkingDir
		if dir == "" {
			dir = GetCWD()
		}

		if isSensitive, reason := IsSensitiveDir(dir); isSensitive {
			fmt.Printf("Warning: %s is a sensitive path (%s).\n", dir, reason)
			if !AskForConfirmation("Are you sure?") {
				os.Exit(0)
			}
		}

		fmt.Printf("Watching: %s\n", dir)

		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			log.Fatal(err)
		}
		defer watcher.Close()

		org := organizer.New(config)

		if err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return watcher.Add(path)
			}
			return nil
		}); err != nil {
			log.Fatal("Error adding directories to watcher:", err)
		}

		go func() {
			for {
				select {
				case event, ok := <-watcher.Events:
					if !ok {
						return
					}
					if event.Op&fsnotify.Create == fsnotify.Create {
						time.Sleep(200 * time.Millisecond)
						info, err := os.Stat(event.Name)
						if err == nil && info.IsDir() {
							watcher.Add(event.Name)
							return
						}
						if err == nil {
							fmt.Printf("New file: %s\n", event.Name)
							if err := org.OrganizeFile(event.Name); err != nil {
								fmt.Printf("Error organizing %s: %v\n", event.Name, err)
							}
						}
					}
				case err, ok := <-watcher.Errors:
					if !ok {
						return
					}
					log.Println("watch error:", err)
				}
			}
		}()

		fmt.Println("Press Ctrl+C to stop.")
		select {}
	},
}

func init() {
	rootCmd.AddCommand(watchCmd)
}
