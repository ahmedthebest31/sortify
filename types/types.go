package types

type SanitizeOptions struct {
	RemoveEmojis   bool   `json:"removeEmojis"`
	CollapseSpaces bool   `json:"collapseSpaces"`
	NormalizeCase  string `json:"normalizeCase"` // "lower", "upper", "none"
}

type Config struct {
	WorkingDir         string              `json:"workingDir"`
	PatchNumbers       bool                `json:"patchNumbers"`
	NumberWidth        int                 `json:"numberWidth"`
	NumberPatchingMode string              `json:"numberPatchingMode"` // "first", "all", "none"
	DryRun             bool                `json:"dryRun"`
	LogLevel           string              `json:"logLevel"`
	LogPath            string              `json:"logPath"`
	SanitizeNames      bool                `json:"sanitizeNames"`
	SanitizeOptions    SanitizeOptions     `json:"sanitizeOptions"`
	PrintSummary       bool                `json:"printSummary"`
	VerboseOutput      bool                `json:"verboseOutput"`
	Ignore             []string            `json:"ignore"`
	Categories         map[string][]string `json:"categories"`
}

type RunStats struct {
	Scanned int
	Moved   int
	Ignored int
	Errors  int
}

var DefaultFileTypes = map[string][]string{
	"images":    {".jpg", ".jpeg", ".png", ".gif", ".bmp"},
	"videos":    {".mp4", ".mov", ".avi", ".mkv"},
	"documents": {".pdf", ".docx", ".txt", ".xlsx"},
	"audio":     {".mp3", ".wav", ".aac"},
	"archives":  {".zip", ".rar", ".tar", ".gz"},
}
