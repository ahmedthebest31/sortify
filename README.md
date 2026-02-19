
# 🚀 Sortify

[![Go Version](https://img.shields.io/github/go-mod/go-version/ahmedthebest31/sortify)](https://golang.org/)
[![License](https://img.shields.io/github/license/ahmedthebest31/sortify)](LICENSE)
[![Maintenance](https://img.shields.io/badge/Maintained%3F-yes-green.svg)](https://github.com/ahmedthebest31/sortify/graphs/commit-activity)

**Sortify** is a lightning-fast, safety-first CLI tool designed to automate the organization of your cluttered folders. Written in pure Go, it requires zero dependencies and provides a professional, interactive experience.

---

## ✨ Key Features

- **📂 Smart Categorization**: Automatically sorts files into logical folders (Images, Docs, Videos, etc.).
- **⚡ Watch Mode**: Monitor directories in real-time and organize files as they arrive.
- **🛡️ Safety Guards**: Prevents accidental modification of system roots or user home directories.
- **🤖 Interactive TUI**: Friendly interactive prompts if you forget command arguments.
- **🧹 Name Sanitization**: Cleans up messy filenames by removing emojis and collapsing spaces.

---

## 📥 Installation

Install Sortify directly using the Go toolchain:

```bash
go install github.com/ahmedthebest31/sortify@latest
```

*Ensure your `$GOPATH/bin` is in your system `PATH` to run `sortify` from any directory.*

---

## 🛠 Usage

Sortify is designed to be intuitive. If you run it without any arguments, it will launch an **Interactive Session**.

### Basic Commands

| Command | Description |
| :--- | :--- |
| `sortify` | Run interactive directory organization. |
| `sortify --dir <path>` | Organize a specific directory once. |
| `sortify watch --dir <path>` | Start real-time monitoring of a directory. |

### Global Flags

| Flag | Description |
| :--- | :--- |
| `--dir` | Target directory for organization. |
| `--dry-run` | Preview changes without moving files. |
| `--verbose` | Enable detailed logging output. |
| `--config` | Use a custom JSON configuration file. |

---

## ⚙️ Configuration

You can customize Sortify by creating a `config.json` file in your working directory. 

```json
{
  "sanitizeNames": true,
  "categories": {
    "Work": [".pdf", ".docx"],
    "Media": [".jpg", ".mp4"]
  }
}
```

---

## 🤝 Contributing

Contributions are welcome! Feel free to open an issue or submit a pull request.

## 📄 License

This project is licensed under the **MIT License**. See the [LICENSE](LICENSE) file for details.
