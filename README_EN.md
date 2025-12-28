# Git Stats

A powerful Git repository statistics analysis tool for deep insights into commit history, author contributions, file changes, and activity patterns.

## ✨ Features

- 📊 **Comprehensive Statistics** - Overall repository overview including commits, authors, file changes
- 👥 **Author Analysis** - Statistics on commits, code additions/deletions per contributor
- 📝 **Commit Statistics** - View commit history, daily commit trends, commit lists
- 📁 **File Analysis** - Track file changes, identify hot files, view file history
- 🔥 **Activity Analysis** - Statistics by hour, weekday, and month
- 🌿 **Branch Management** - View all branches and tags
- 🏆 **Contributors Ranking** - Display top contributors leaderboard
- 🎯 **Flexible Filtering** - Multi-dimensional filtering by time range, author, file patterns
- 📄 **Multiple Outputs** - Support for table and JSON format output

## 🚀 Quick Start

### Installation

```bash
# Clone the project
git clone <repository-url>
cd git-stats

# Build
go build -o git-stats

# Or run directly
go run main.go
```

### Basic Usage

```bash
# View comprehensive statistics of current directory repository
git-stats stats

# View author statistics
git-stats authors

# View commit history
git-stats commits list

# View activity analysis
git-stats activity

# View file statistics
git-stats files stats
```

## 📖 Command Reference

### Comprehensive Statistics

```bash
# Display comprehensive repository information
git-stats stats

# View all branches
git-stats stats branches

# View all tags
git-stats stats tags

# Display top 10 contributors
git-stats stats contributors
git-stats stats contributors --top 5
```

### Author Statistics

```bash
# Display contribution statistics for all authors
git-stats authors

# Display only top 10 authors
git-stats authors --top 10

# JSON format output
git-stats authors --json
```

### Commit Statistics

```bash
# Daily commit statistics
git-stats commits daily

# List all commits
git-stats commits list

# Repository summary
git-stats commits summary
```

### File Statistics

```bash
# File statistics summary
git-stats files stats

# View hot files (most frequently modified)
git-stats files hot

# View modification history of a specific file
git-stats files history path/to/file.go
```

### Activity Analysis

```bash
# Analyze commit activity (by hour, weekday, month)
git-stats activity
```

## 🎛️ Global Options

All commands support the following options:

| Option | Short | Description | Example |
|--------|-------|-------------|---------|
| `--repo` | `-r` | Specify repository path | `-r /path/to/repo` |
| `--since` | | Start date | `--since 2024-01-01` |
| `--until` | | End date | `--until 2024-12-31` |
| `--author` | `-a` | Filter by author (can specify multiple) | `-a "John" -a "Jane"` |
| `--include` | `-i` | Include file pattern | `-i "*.go" -i "*.js"` |
| `--exclude` | `-e` | Exclude file pattern | `-e "vendor/*" -e "*.test"` |
| `--json` | | JSON format output | `--json` |

### Usage Examples

```bash
# Analyze commits in a specific time range
git-stats stats --since 2024-01-01 --until 2024-12-31

# Analyze contributions by a specific author
git-stats authors --author "John Doe"

# Analyze only Go files, excluding vendor directory
git-stats files stats --include "*.go" --exclude "vendor/*"

# Analyze another repository
git-stats stats --repo /path/to/other/repo

# Combine multiple filters
git-stats commits list --since 2024-06-01 --author "John" --include "*.go" --json
```

## 📦 Dependencies

- [cobra](https://github.com/spf13/cobra) - Powerful CLI framework
- [go-git](https://github.com/go-git/go-git) - Git operations library
- [tablewriter](https://github.com/olekukonko/tablewriter) - Beautiful table output
- [color](https://github.com/fatih/color) - Colored terminal output

## 🏗️ Project Structure

```
git-stats/
├── main.go              # Program entry point
├── go.mod               # Go module definition
├── cmd/                 # Command-line commands
│   ├── root.go         # Root command and global config
│   ├── stats.go        # Comprehensive statistics command
│   ├── authors.go      # Author statistics command
│   ├── commits.go      # Commit statistics command
│   ├── files.go        # File statistics command
│   └── activity.go     # Activity analysis command
└── internal/           # Internal packages
    ├── analyzer/       # Core analysis logic
    │   └── analyzer.go
    ├── models/         # Data models
    │   └── models.go
    └── utils/          # Utility functions
        ├── filter.go   # Filters
        └── format.go   # Output formatting
```

## 🔧 Development

### Requirements

- Go 1.21 or higher

### Build

```bash
# Development build
go build -o git-stats

# Production build (optimized)
go build -ldflags="-s -w" -o git-stats

# Cross-platform build
# Windows
GOOS=windows GOARCH=amd64 go build -o git-stats.exe

# Linux
GOOS=linux GOARCH=amd64 go build -o git-stats

# macOS
GOOS=darwin GOARCH=amd64 go build -o git-stats
```

### Run Tests

```bash
go test ./...
```

## 📝 Example Output

### Comprehensive Statistics Example
```
===========================================
      Repository Statistics
===========================================

Basic Information
----------------------------------------
Total Commits:      1,234
Authors:            15
Files:              456
Lines (Current):    78,901
Total Additions:    125,678
Total Deletions:    46,789
```

### Author Statistics Example
```
+------------------+---------+------------+------------+
|      Author      | Commits |  Additions |  Deletions |
+------------------+---------+------------+------------+
| John Doe         |     456 |     45,678 |     12,345 |
| Jane Smith       |     234 |     23,456 |      8,901 |
+------------------+---------+------------+------------+
```

## 🤝 Contributing

Issues and Pull Requests are welcome!

## 📄 License

MIT License

---

**Git Stats** - Visualize Git repository data and gain insights into your development journey 🚀
