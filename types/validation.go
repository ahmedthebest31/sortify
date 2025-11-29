package types

import (
	"fmt"
	"os"
)

// Validate validates the configuration.
func (c *Config) Validate() error {
	if _, err := os.Stat(c.WorkingDir); os.IsNotExist(err) {
		return fmt.Errorf("working directory '%s' does not exist", c.WorkingDir)
	}

	switch c.LogLevel {
	case "silent", "info", "debug":
		// valid
	default:
		return fmt.Errorf("invalid log level: '%s'", c.LogLevel)
	}

	switch c.NumberPatchingMode {
	case "first", "all", "none":
		// valid
	default:
		return fmt.Errorf("invalid number patching mode: '%s'", c.NumberPatchingMode)
	}

	if c.NumberWidth <= 0 {
		return fmt.Errorf("number width must be a positive integer")
	}

	return nil
}
