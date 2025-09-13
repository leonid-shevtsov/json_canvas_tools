package canvas

import (
	"strings"

	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// CanvasToListString converts a JSONCanvas to a formatted string representation
func CanvasToListString(canvas *jsoncanvas.Canvas) (string, error) {
	var result strings.Builder

	// Build node lookup map
	nodesByID := buildNodeLookupMap(canvas.Nodes)

	// Separate group and non-group nodes
	groups, nonGroupNodes := separateGroupAndNonGroupNodes(canvas.Nodes)

	// Build and output remaining nodes that don't belong to any group first
	remainingTree := buildRemainingTree(nonGroupNodes, groups, canvas.Edges)
	result.WriteString(PrintTree(nodesByID, remainingTree, 0))

	// Process each group and build tree structures
	groupTrees := processGroups(groups, nonGroupNodes, canvas.Edges)

	// Output group trees
	for _, groupTree := range groupTrees {
		result.WriteString(formatGroupTree(groupTree, nodesByID))
	}

	return result.String(), nil
}
