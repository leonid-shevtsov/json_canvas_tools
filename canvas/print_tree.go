package canvas

import (
	"encoding/json/v2"
	"fmt"
	"strings"

	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// PrintTree formats and prints a tree structure to a string
func PrintTree(nodesByID map[string]*jsoncanvas.Node, tree TreeNode, indent int) string {
	var result strings.Builder

	for nodeID, children := range tree {
		node := nodesByID[nodeID]
		spaces := strings.Repeat("  ", indent)

		printNode(&result, node, spaces)

		result.WriteString(PrintTree(nodesByID, children, indent+1))
	}

	return result.String()
}

func printNode(result *strings.Builder, node *jsoncanvas.Node, spaces string) {
	switch {
	case node.Text != nil && *node.Text != "":
		printTextNode(result, *node.Text, spaces)
	case node.Label != nil && *node.Label != "":
		result.WriteString(fmt.Sprintf("%s- [ ] %s\n", spaces, *node.Label))
	case node.File != nil && *node.File != "":
		result.WriteString(fmt.Sprintf("%s- [[%s]]\n", spaces, *node.File))
	case node.URL != nil && *node.URL != "":
		result.WriteString(fmt.Sprintf("%s- %s\n", spaces, *node.URL))
	default:
		printRawJSON(result, node, spaces)
	}
}

func printTextNode(result *strings.Builder, text string, spaces string) {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if i == 0 {
			result.WriteString(fmt.Sprintf("%s- [ ] %s\n", spaces, line))
		} else {
			result.WriteString(fmt.Sprintf("%s  %s\n", spaces, line))
		}
	}
}

func printRawJSON(result *strings.Builder, node *jsoncanvas.Node, spaces string) {
	// Fallback: print node as JSON
	nodeData, err := json.Marshal(node)
	if err == nil {
		result.WriteString(fmt.Sprintf("%s- %s\n", spaces, string(nodeData)))
	}
}
