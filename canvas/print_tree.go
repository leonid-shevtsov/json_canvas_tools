package canvas

import (
	"encoding/json"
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

		switch {
		case node.Text != nil && *node.Text != "":
			lines := strings.Split(*node.Text, "\n")
			for i, line := range lines {
				if i == 0 {
					result.WriteString(fmt.Sprintf("%s- [ ] %s\n", spaces, line))
				} else {
					result.WriteString(fmt.Sprintf("%s  %s\n", spaces, line))
				}
			}
		case node.Label != nil && *node.Label != "":
			result.WriteString(fmt.Sprintf("%s- [ ] %s\n", spaces, *node.Label))
		case node.File != nil && *node.File != "":
			result.WriteString(fmt.Sprintf("%s- [[%s]]\n", spaces, *node.File))
		case node.URL != nil && *node.URL != "":
			result.WriteString(fmt.Sprintf("%s- %s\n", spaces, *node.URL))
		default:
			// Fallback: print node as JSON
			if nodeData, err := json.Marshal(node); err == nil {
				result.WriteString(fmt.Sprintf("%s- %s\n", spaces, string(nodeData)))
			}
		}

		result.WriteString(PrintTree(nodesByID, children, indent+1))
	}

	return result.String()
}
