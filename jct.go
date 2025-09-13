package main

import (
	"encoding/json/v2"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"json-canvas-tools/canvas"

	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// Version information set by GoReleaser
var (
	version = "dev"
	commit  = "unknown" //nolint:gochecknoglobals
	date    = "unknown" //nolint:gochecknoglobals
)

type Format string

const (
	FormatCanvas   Format = "canvas"
	FormatText     Format = "text"
	FormatMarkdown Format = "markdown"
)

func main() {
	var (
		fromFile    = flag.String("from", "", "Input file (default: stdin)")
		toFile      = flag.String("to", "", "Output file (default: stdout)")
		fromFormat  = flag.String("from-format", "", "Input format: canvas, text (default: auto-detect)")
		toFormat    = flag.String("to-format", "", "Output format: canvas, markdown (default: auto-detect)")
		help        = flag.Bool("help", false, "Show help")
		showVersion = flag.Bool("version", false, "Show version information")
	)
	flag.Parse()

	if *help {
		printUsage()

		return
	}

	if *showVersion {
		fmt.Printf("jct version %s\n", version)
		fmt.Printf("commit: %s\n", commit)
		fmt.Printf("date: %s\n", date)

		return
	}

	// Determine input format
	inputFormat, err := determineInputFormat(*fromFormat, *fromFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error determining input format: %v\n", err)
		os.Exit(1)
	}

	// Determine output format
	outputFormat, err := determineOutputFormat(*toFormat, *toFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error determining output format: %v\n", err)
		os.Exit(1)
	}

	// Read input
	input, err := readInput(*fromFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	// Process conversion
	output, err := convert(input, inputFormat, outputFormat)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting: %v\n", err)
		os.Exit(1)
	}

	// Write output
	err = writeOutput(output, *toFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
		os.Exit(1)
	}
}

func determineInputFormat(formatFlag, fileFlag string) (Format, error) {
	if formatFlag != "" {
		switch Format(formatFlag) {
		case FormatCanvas, FormatText:
			return Format(formatFlag), nil
		case FormatMarkdown:
			return "", fmt.Errorf("invalid input format: %s (supported: canvas, text)", formatFlag)
		default:
			return "", fmt.Errorf("invalid input format: %s (supported: canvas, text)", formatFlag)
		}
	}

	// Auto-detect based on file extension or content
	if fileFlag != "" {
		if strings.HasSuffix(fileFlag, ".json") || strings.HasSuffix(fileFlag, ".canvas") {
			return FormatCanvas, nil
		}

		return FormatText, nil
	}

	// For stdin, we'll need to peek at the content
	return "", nil // Will be determined during processing
}

func determineOutputFormat(formatFlag, fileFlag string) (Format, error) {
	if formatFlag != "" {
		switch Format(formatFlag) {
		case FormatCanvas, FormatMarkdown:
			return Format(formatFlag), nil
		case FormatText:
			return "", fmt.Errorf("invalid output format: %s (supported: canvas, markdown)", formatFlag)
		}
	}

	// Auto-detect based on file extension
	if fileFlag != "" {
		if strings.HasSuffix(fileFlag, ".json") || strings.HasSuffix(fileFlag, ".canvas") {
			return FormatCanvas, nil
		}

		return FormatMarkdown, nil
	}

	// Default to markdown for stdout
	return FormatMarkdown, nil
}

func readInput(filePath string) (string, error) {
	var reader io.Reader
	if filePath == "" {
		// Check if stdin has data available
		stat, err := os.Stdin.Stat()
		if err != nil {
			return "", fmt.Errorf("failed to stat stdin: %w", err)
		}

		// If stdin is not a pipe or has no data, return empty string
		if (stat.Mode()&os.ModeCharDevice) != 0 || stat.Size() == 0 {
			return "", nil
		}

		reader = os.Stdin
	} else {
		file, err := os.Open(filePath) //nolint:gosec //expected behavior
		if err != nil {
			return "", fmt.Errorf("failed to open input file: %w", err)
		}

		defer func() {
			err := file.Close()
			if err != nil {
				panic(fmt.Errorf("error closing input file: %w", err))
			}
		}()

		reader = file
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read input: %w", err)
	}

	return string(data), nil
}

func convert(input string, inputFormat, outputFormat Format) (string, error) { //nolint:cyclop
	// Auto-detect input format if not specified
	if inputFormat == "" {
		inputFormat = autoDetectInputFormat(input)
	}

	switch {
	case inputFormat == FormatCanvas && outputFormat == FormatMarkdown:
		return canvasToMarkdown(input)
	case inputFormat == FormatText && outputFormat == FormatCanvas:
		return textToCanvas(input)
	case inputFormat == FormatCanvas && outputFormat == FormatCanvas:
		// Just validate and pretty-print
		return validateAndPrettyPrintCanvas(input)
	case inputFormat == FormatText && outputFormat == FormatMarkdown:
		// Convert text to canvas, then to markdown
		canvasJSON, err := textToCanvas(input)
		if err != nil {
			return "", err
		}

		return canvasToMarkdown(canvasJSON)
	default:
		return "", fmt.Errorf("unsupported conversion: %s -> %s", inputFormat, outputFormat)
	}
}

func autoDetectInputFormat(input string) Format {
	input = strings.TrimSpace(input)
	if input == "" {
		return FormatText
	}

	// Try to parse as JSON
	var temp interface{}

	err := json.Unmarshal([]byte(input), &temp)
	if err == nil {
		// Check if it has the structure of a canvas
		if canvas, ok := temp.(map[string]interface{}); ok {
			if _, hasNodes := canvas["nodes"]; hasNodes {
				return FormatCanvas
			}
		}
	}

	return FormatText
}

func canvasToMarkdown(input string) (string, error) {
	// Parse the canvas
	var inputCanvas jsoncanvas.Canvas

	err := json.Unmarshal([]byte(input), &inputCanvas)
	if err != nil {
		return "", fmt.Errorf("failed to parse canvas JSON: %w", err)
	}

	// Convert to markdown
	result, err := canvas.CanvasToListString(&inputCanvas)
	if err != nil {
		return "", fmt.Errorf("failed to convert canvas to list: %w", err)
	}

	return result, nil
}

func textToCanvas(input string) (string, error) {
	// Split input into lines
	lines := strings.Split(strings.TrimSpace(input), "\n")

	// Filter out empty lines
	var nonEmptyLines []string

	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			nonEmptyLines = append(nonEmptyLines, strings.TrimSpace(line))
		}
	}

	// Convert to canvas
	convertedCanvas := canvas.ListToCanvas(nonEmptyLines)

	// Convert to JSON
	result, err := canvas.CanvasToJSON(convertedCanvas)
	if err != nil {
		return "", fmt.Errorf("failed to convert canvas to JSON: %w", err)
	}

	return result, nil
}

func validateAndPrettyPrintCanvas(input string) (string, error) {
	// Parse the canvas
	var inputCanvas jsoncanvas.Canvas

	err := json.Unmarshal([]byte(input), &inputCanvas)
	if err != nil {
		return "", fmt.Errorf("failed to parse canvas JSON: %w", err)
	}

	// Validate the canvas
	err = inputCanvas.Validate()
	if err != nil {
		return "", fmt.Errorf("invalid canvas: %w", err)
	}

	// Pretty print
	result, err := canvas.CanvasToJSON(&inputCanvas)
	if err != nil {
		return "", fmt.Errorf("failed to convert canvas to JSON: %w", err)
	}

	return result, nil
}

func writeOutput(output, filePath string) error {
	var writer io.Writer
	if filePath == "" {
		writer = os.Stdout
	} else {
		file, err := os.Create(filePath) //nolint:gosec //expected behavior
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}

		defer func() {
			err := file.Close()
			if err != nil {
				panic(fmt.Errorf("error closing output file: %w", err))
			}
		}()

		writer = file
	}

	_, err := writer.Write([]byte(output))
	if err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}

	return nil
}

func printUsage() {
	fmt.Println(`jct (JSON Canvas Tool) - Convert between JSONCanvas and text formats

Usage:
  jct [flags]

Flags:
  --from <file>           Input file (default: stdin)
  --to <file>             Output file (default: stdout)
  --from-format <format>  Input format: canvas, text (default: auto-detect)
  --to-format <format>    Output format: canvas, markdown (default: auto-detect)
  --help                  Show this help message

Formats:
  canvas    - JSONCanvas format (.json files)
  text      - Plain text, one item per line
  markdown  - Hierarchical list with checkboxes

Examples:
  # Convert canvas to markdown
  jct --from canvas.json --to tasks.md

  # Convert text to canvas
  echo -e "Task 1\nTask 2" | jct --to-format canvas

  # Validate and pretty-print canvas
  jct --from canvas.json --to-format canvas

  # Convert text to markdown via canvas
  echo -e "Task 1\nTask 2" | jct --to-format markdown

Auto-detection:
  - Input format is auto-detected based on file extension or JSON structure
  - Output format defaults to markdown for stdout, canvas for .json files`)
}
