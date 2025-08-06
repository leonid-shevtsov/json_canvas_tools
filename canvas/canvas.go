package canvas

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// TreeNode represents a hierarchical tree structure
type TreeNode map[string]TreeNode

// CanvasToList converts a JSONCanvas to a hierarchical list structure
func CanvasToList(c *jsoncanvas.Canvas) (TreeNode, error) {
	// Build node lookup map
	nodesByID := make(map[string]*jsoncanvas.Node)
	for _, node := range c.Nodes {
		nodesByID[node.ID] = node
	}

	// Collect all node IDs and destination IDs
	allIDs := make(map[string]bool)
	destIDs := make(map[string]bool)

	for _, node := range c.Nodes {
		allIDs[node.ID] = true
	}

	for _, edge := range c.Edges {
		destIDs[edge.ToNode] = true
	}

	// Find root nodes (nodes that are not destinations of any edge)
	var rootIDs []string
	for id := range allIDs {
		if !destIDs[id] {
			rootIDs = append(rootIDs, id)
		}
	}

	// Build adjacency graph
	graph := make(map[string][]string)
	for _, edge := range c.Edges {
		graph[edge.FromNode] = append(graph[edge.FromNode], edge.ToNode)
	}

	// Build tree structure
	tree := make(TreeNode)
	walkedNodes := make(map[string]bool)

	for _, rootID := range rootIDs {
		queue := []struct {
			nodeID string
			tree   TreeNode
		}{{rootID, tree}}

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
				if !walkedNodes[neighborID] {
					queue = append(queue, struct {
						nodeID string
						tree   TreeNode
					}{neighborID, current.tree[current.nodeID]})
				}
			}
		}
	}

	return tree, nil
}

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

// ListToCanvas converts a list of strings to a JSONCanvas
func ListToCanvas(lines []string) *jsoncanvas.Canvas {
	const (
		nodeGap    = 10
		nodeWidth  = 300
		nodeHeight = 60
	)

	// Create nodes from lines
	var nodes []*jsoncanvas.Node
	for i, line := range lines {
		text := line
		node := &jsoncanvas.Node{
			ID:     uuid.New().String(),
			Type:   "text",
			X:      0,
			Y:      i * (nodeHeight + nodeGap),
			Width:  nodeWidth,
			Height: nodeHeight,
			Text:   &text,
		}
		nodes = append(nodes, node)
	}

	// Create canvas
	c := &jsoncanvas.Canvas{
		Nodes: nodes,
		Edges: []*jsoncanvas.Edge{},
	}

	return c
}

// CanvasToListString converts a JSONCanvas to a formatted string representation
func CanvasToListString(c *jsoncanvas.Canvas) (string, error) {
	tree, err := CanvasToList(c)
	if err != nil {
		return "", err
	}

	// Build node lookup map for printing
	nodesByID := make(map[string]*jsoncanvas.Node)
	for _, node := range c.Nodes {
		nodesByID[node.ID] = node
	}

	return PrintTree(nodesByID, tree, 0), nil
}

// CanvasToJSON converts a JSONCanvas to JSON string
func CanvasToJSON(c *jsoncanvas.Canvas) (string, error) {
	output, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "", fmt.Errorf("error marshaling JSON: %w", err)
	}
	return string(output), nil
}
