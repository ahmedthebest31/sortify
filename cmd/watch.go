package cmd

import (
	"fmt"
	"log"
	"os"
	"time"

	"go-file-organizer/organizer"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch the directory for new files and organize them immediately",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Watching directory: %s\n", config.WorkingDir)

		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			log.Fatal(err)
		}
		defer watcher.Close()

		done := make(chan bool)
		org := organizer.New(config)

		go func() {
			for {
				select {
				case event, ok := <-watcher.Events:
					if !ok {
						return
					}
					if event.Op&fsnotify.Create == fsnotify.Create {
						// Small delay to ensure file is fully written/moved
						time.Sleep(500 * time.Millisecond)

						// Check if it's a file and not a directory
						info, err := os.Stat(event.Name)
						if err == nil && !info.IsDir() {
							fmt.Printf("New file detected: %s\n", event.Name)
							if err := org.OrganizeFile(event.Name); err != nil {
								fmt.Printf("Error organizing %s: %v\n", event.Name, err)
							}
						}
					}
				case err, ok := <-watcher.Errors:
					if !ok {
						return
					}
					log.Println("error:", err)
				}
			}
		}()

		err = watcher.Add(config.WorkingDir)
		if err != nil {
			log.Fatal(err)
		}
		<-done
	},
}

func init() {
	rootCmd.AddCommand(watchCmd)
}
