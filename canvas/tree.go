package canvas

import (
	"json-canvas-tools/jsoncanvasext"

	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

type TreeNode map[string]TreeNode

// buildNodeLookupMap creates a map of node ID to node for quick lookup
func buildNodeLookupMap(nodes []*jsoncanvasext.Node) map[string]*jsoncanvasext.Node {
	nodesByID := make(map[string]*jsoncanvasext.Node)
	for _, node := range nodes {
		nodesByID[node.ID] = node
	}

	return nodesByID
}

// separateGroupAndNonGroupNodes separates nodes into groups and non-groups
func separateGroupAndNonGroupNodes(nodes []*jsoncanvasext.Node) ([]*jsoncanvasext.Node, []*jsoncanvasext.Node) {
	var (
		groups        []*jsoncanvasext.Node
		nonGroupNodes []*jsoncanvasext.Node
	)

	for _, node := range nodes {
		if node.Type == "group" {
			groups = append(groups, node)
		} else {
			nonGroupNodes = append(nonGroupNodes, node)
		}
	}

	return groups, nonGroupNodes
}

// findOverlappingNodes finds all nodes that overlap with a group
func findOverlappingNodes(group *jsoncanvasext.Node, nodes []*jsoncanvasext.Node) []*jsoncanvasext.Node {
	var overlappingNodes []*jsoncanvasext.Node

	for _, node := range nodes {
		if nodesOverlap(group, node) {
			overlappingNodes = append(overlappingNodes, node)
		}
	}

	return overlappingNodes
}

// buildAdjacencyGraph creates an adjacency graph from edges
func buildAdjacencyGraph(edges []*jsoncanvas.Edge) map[string][]string {
	graph := make(map[string][]string)
	for _, edge := range edges {
		graph[edge.FromNode] = append(graph[edge.FromNode], edge.ToNode)
	}

	return graph
}

// getDestinationNodeIDs gets all node IDs that are destinations of edges
func getDestinationNodeIDs(edges []*jsoncanvas.Edge) map[string]bool {
	destIDs := make(map[string]bool)
	for _, edge := range edges {
		destIDs[edge.ToNode] = true
	}

	return destIDs
}

// buildTreeForNodes builds a tree structure for a set of nodes
func buildTreeForNodes(rootNodes, allNodes []*jsoncanvasext.Node, graph map[string][]string) TreeNode {
	tree := make(TreeNode)
	walkedNodes := make(map[string]bool)

	// Create a set of valid node IDs for this group
	validNodeIDs := make(map[string]bool)
	for _, node := range allNodes {
		validNodeIDs[node.ID] = true
	}

	for _, rootNode := range rootNodes {
		queue := []struct {
			nodeID string
			tree   TreeNode
		}{{rootNode.ID, tree}}

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			if walkedNodes[current.nodeID] {
				continue
			}

			walkedNodes[current.nodeID] = true
			current.tree[current.nodeID] = make(TreeNode)

			neighbors := graph[current.nodeID]
			for _, neighborID := range neighbors {
				// Only include neighbors that are also in this group
				if !walkedNodes[neighborID] && validNodeIDs[neighborID] {
					queue = append(queue, struct {
						nodeID string
						tree   TreeNode
					}{neighborID, current.tree[current.nodeID]})
				}
			}
		}
	}

	return tree
}

// buildRemainingTree builds a tree for nodes that don't belong to any group
func buildRemainingTree(nonGroupNodes, groups []*jsoncanvasext.Node, edges []*jsoncanvas.Edge) TreeNode {
	// Build adjacency graph
	graph := buildAdjacencyGraph(edges)
	destIDs := getDestinationNodeIDs(edges)

	// Find root nodes that don't belong to any group
	var rootNodes []*jsoncanvasext.Node

	for _, node := range nonGroupNodes {
		if !destIDs[node.ID] && !nodeInAnyGroup(node, groups) {
			rootNodes = append(rootNodes, node)
		}
	}

	// Build tree structure for remaining nodes
	return buildTreeForNodes(rootNodes, nonGroupNodes, graph)
}
