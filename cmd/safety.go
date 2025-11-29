package cmd

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

// IsSensitiveDir checks if the directory is a sensitive system directory
func IsSensitiveDir(path string) (bool, string) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false, ""
	}

	// Check for Home Directory
	currentUser, err := user.Current()
	if err == nil {
		if strings.EqualFold(absPath, currentUser.HomeDir) {
			return true, "User Home Directory"
		}
	}

	// Check for Root Directory (Windows)
	volume := filepath.VolumeName(absPath)
	if absPath == volume+string(os.PathSeparator) {
		return true, "Root Directory"
	}

	// Check for Windows System Directories
	sysRoot := os.Getenv("SystemRoot")
	if sysRoot != "" && strings.HasPrefix(strings.ToLower(absPath), strings.ToLower(sysRoot)) {
		return true, "System Directory"
	}

	return false, ""
}

// GetCWD returns the current working directory
func GetCWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return cwd
}

// AskForConfirmation prompts the user for confirmation
func AskForConfirmation(message string) bool {
	var response string
	fmt.Printf("%s (y/n): ", message)
	_, err := fmt.Scanln(&response)
	if err != nil {
		return false
	}
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}
