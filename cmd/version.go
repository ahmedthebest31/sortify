package cmd

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func SetVersion(v, c, d string) {
	Version = v
	Commit = c
	Date = d
}