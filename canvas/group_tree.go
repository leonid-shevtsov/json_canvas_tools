package canvas

import (
	"fmt"
	"strings"

	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// GroupTree represents a tree structure for a group
type GroupTree struct {
	Group *jsoncanvas.Node
	Tree  TreeNode
}

// processGroups processes all groups and builds tree structures for each
func processGroups(groups, nonGroupNodes []*jsoncanvas.Node, edges []*jsoncanvas.Edge, nodesByID map[string]*jsoncanvas.Node) []GroupTree {
	var groupTrees []GroupTree

	for _, group := range groups {
		// Find nodes that directly overlap with this group
		overlappingNodes := findOverlappingNodes(group, nonGroupNodes)

		if len(overlappingNodes) > 0 {
			// Build adjacency graph for this group's nodes
			graph := buildAdjacencyGraph(edges)

			// Find root nodes within this group (nodes that are not destinations of any edge)
			destIDs := getDestinationNodeIDs(edges)
			var rootNodes []*jsoncanvas.Node

			for _, node := range overlappingNodes {
				if !destIDs[node.ID] {
					rootNodes = append(rootNodes, node)
				}
			}

			// Build tree structure for this group
			tree := buildTreeForNodes(rootNodes, overlappingNodes, graph)

			groupTrees = append(groupTrees, GroupTree{
				Group: group,
				Tree:  tree,
			})
		}
	}

	return groupTrees
}

// formatGroupTree formats a group tree as markdown
func formatGroupTree(groupTree GroupTree, nodesByID map[string]*jsoncanvas.Node) string {
	var result strings.Builder

	groupLabel := "Group"
	if groupTree.Group.Label != nil && *groupTree.Group.Label != "" {
		groupLabel = *groupTree.Group.Label
	}

	result.WriteString(fmt.Sprintf("\n## %s\n\n", groupLabel))

	// Print the tree structure for this group
	result.WriteString(PrintTree(nodesByID, groupTree.Tree, 0))
	result.WriteString("\n")

	return result.String()
}
