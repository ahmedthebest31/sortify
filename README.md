# Go File Organizer

A powerful, cross-platform CLI tool to organize your files into categories based on their extensions.

## Features

- **Automatic Organization**: Sorts files into categories like Images, Videos, Documents, etc.
- **Watch Mode**: Real-time monitoring of directories to organize files as they arrive.
- **Customizable**: Configure categories, ignore patterns, and more via `config.json`.
- **Smart Handling**: Handles duplicates by renaming (e.g., `file (1).txt`) and sanitizes filenames.
- **Dry Run**: Preview changes before they happen.

## Installation

### From Source

1.  Ensure you have [Go](https://golang.org/dl/) installed (1.21+).
2.  Clone the repository:
    ```bash
    git clone https://github.com/ahmedthebest31/go-file-organizer.git
    cd go-file-organizer
    ```
3.  Build the binary:
    ```bash
    go build -o go-file-organizer main.go
    ```

## Usage

### Organize Once

Run the tool to organize the current directory (or specified directory):

```bash
./go-file-organizer --dir ./downloads
```

### Watch Mode

Watch a directory for new files:

```bash
./go-file-organizer watch --dir ./downloads
```

### Configuration

The tool uses a `config.json` file. If not found, it will look for one in the home directory or use defaults.

Example `config.json`:

```json
{
  "workingDir": "./downloads",
  "patchNumbers": true,
  "numberWidth": 3,
  "dryRun": false,
  "logLevel": "info",
  "sanitizeNames": true,
  "categories": {
    "images": [".jpg", ".png"],
    "docs": [".pdf", ".docx"]
  }
}
```

## License

MIT License
