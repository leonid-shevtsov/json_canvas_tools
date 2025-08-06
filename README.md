# JSON Canvas Tools

Convert canvas to/from text (Markdown)

**Usage:**

```bash
jct [flags]
```

**Flags:**

- `--from <file>` - Input file (default: stdin)
- `--to <file>` - Output file (default: stdout)
- `--from-format <format>` - Input format: canvas, text (default: auto-detect)
- `--to-format <format>` - Output format: canvas, markdown (default: auto-detect)
- `--help` - Show help message

**Formats:**

- `canvas` - JSONCanvas format (.json files)
- `text` - Plain text, one item per line
- `markdown` - Hierarchical list with checkboxes

**Examples:**

```bash
# Convert canvas to markdown
jct --from canvas.json --to tasks.md

# Convert text to canvas
echo -e "Task 1\nTask 2" | jct --to-format canvas

# Validate and pretty-print canvas
jct --from canvas.json --to-format canvas

# Convert text to markdown via canvas
echo -e "Task 1\nTask 2" | jct --to-format markdown
```

**Features:**

- Auto-detection of input format based on file extension or content
- Support for all conversion combinations
- File and stdin/stdout I/O
- Canvas validation and pretty-printing
- Comprehensive error handling

---

(c) 2025 [Leonid Shevtsov](https://leonid.shevtsov.me)
