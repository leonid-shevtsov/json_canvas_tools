package canvas

import (
	"strings"

	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// CanvasToListString converts a JSONCanvas to a formatted string representation
func CanvasToListString(c *jsoncanvas.Canvas) (string, error) {
	var result strings.Builder

	// Build node lookup map
	nodesByID := buildNodeLookupMap(c.Nodes)

	// Separate group and non-group nodes
	groups, nonGroupNodes := separateGroupAndNonGroupNodes(c.Nodes)

	// Build and output remaining nodes that don't belong to any group first
	remainingTree := buildRemainingTree(nonGroupNodes, groups, c.Edges)
	result.WriteString(PrintTree(nodesByID, remainingTree, 0))

	// Process each group and build tree structures
	groupTrees := processGroups(groups, nonGroupNodes, c.Edges, nodesByID)

	// Output group trees
	for _, groupTree := range groupTrees {
		result.WriteString(formatGroupTree(groupTree, nodesByID))
	}

	return result.String(), nil
}
