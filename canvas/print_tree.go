package canvas

import (
	"encoding/json/v2"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"json-canvas-tools/jsoncanvasext"
)

// PrintTree formats and prints a tree structure to a string
func PrintTree(nodesByID map[string]*jsoncanvasext.Node, tree TreeNode, indent int) string {
	var result strings.Builder

	for nodeID, children := range tree {
		node := nodesByID[nodeID]
		spaces := strings.Repeat("  ", indent)

		printNode(&result, node, spaces)

		result.WriteString(PrintTree(nodesByID, children, indent+1))
	}

	return result.String()
}

// formatUnknownAttributes formats unknown attributes as key=value pairs
func formatUnknownAttributes(unknown map[string]any) string {
	if len(unknown) == 0 {
		return ""
	}

	pairs := make([]string, 0, len(unknown))
	// Sort keys for consistent output
	keys := make([]string, 0, len(unknown))

	for k := range unknown {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, k := range keys {
		v := unknown[k]
		pairs = append(pairs, fmt.Sprintf("%s=%v", k, v))
	}

	return " (" + strings.Join(pairs, ", ") + ")"
}

// IsImageFile checks if a filename or URL has an image extension
func IsImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	imageExtensions := []string{".jpg", ".jpeg", ".gif", ".png", ".webp"}

	for _, imgExt := range imageExtensions {
		if ext == imgExt {
			return true
		}
	}

	return false
}

func printNode(result *strings.Builder, node *jsoncanvasext.Node, spaces string) {
	switch {
	case node.Text != nil && *node.Text != "":
		printTextNode(result, *node.Text, spaces, node.Unknown)
	case node.Label != nil && *node.Label != "":
		printLabelNode(result, *node.Label, spaces, node.Unknown)
	case node.File != nil && *node.File != "":
		printFileNode(result, *node.File, spaces, node.Unknown)
	case node.URL != nil && *node.URL != "":
		printURLNode(result, *node.URL, spaces, node.Unknown)
	default:
		printRawJSON(result, node, spaces)
	}
}

func printTextNode(result *strings.Builder, text string, spaces string, unknown map[string]any) {
	lines := strings.Split(text, "\n")
	unknownAttrs := formatUnknownAttributes(unknown)

	for i, line := range lines {
		if i == 0 {
			result.WriteString(fmt.Sprintf("%s- [ ] %s%s\n", spaces, line, unknownAttrs))
		} else {
			result.WriteString(fmt.Sprintf("%s  %s\n", spaces, line))
		}
	}
}

func printLabelNode(result *strings.Builder, label string, spaces string, unknown map[string]any) {
	unknownAttrs := formatUnknownAttributes(unknown)
	result.WriteString(fmt.Sprintf("%s- [ ] %s%s\n", spaces, label, unknownAttrs))
}

func printFileNode(result *strings.Builder, file string, spaces string, unknown map[string]any) {
	unknownAttrs := formatUnknownAttributes(unknown)

	if IsImageFile(file) {
		// Render as image using Obsidian syntax
		result.WriteString(fmt.Sprintf("%s- ![[%s]]%s\n", spaces, file, unknownAttrs))
	} else {
		// Render as regular file link
		result.WriteString(fmt.Sprintf("%s- [[%s]]%s\n", spaces, file, unknownAttrs))
	}
}

func printURLNode(result *strings.Builder, url string, spaces string, unknown map[string]any) {
	unknownAttrs := formatUnknownAttributes(unknown)

	if IsImageFile(url) {
		// Render as image using markdown syntax
		result.WriteString(fmt.Sprintf("%s- ![%s](%s)%s\n", spaces, filepath.Base(url), url, unknownAttrs))
	} else {
		// Render as regular URL
		result.WriteString(fmt.Sprintf("%s- %s%s\n", spaces, url, unknownAttrs))
	}
}

func printRawJSON(result *strings.Builder, node *jsoncanvasext.Node, spaces string) {
	// Fallback: print node as JSON
	nodeData, err := json.Marshal(node)
	if err == nil {
		result.WriteString(fmt.Sprintf("%s- %s\n", spaces, string(nodeData)))
	}
}
