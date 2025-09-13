package canvas

import (
	"json-canvas-tools/jsoncanvasext"

	"github.com/google/uuid"
	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// ListToCanvas converts a list of strings to a JSONCanvas
func ListToCanvas(lines []string) *jsoncanvasext.Canvas {
	const (
		nodeGap    = 10
		nodeWidth  = 300
		nodeHeight = 60
	)

	// Create nodes from lines
	nodes := make([]*jsoncanvasext.Node, 0, len(lines))

	for i, line := range lines {
		text := line
		node := &jsoncanvasext.Node{
			Node: jsoncanvas.Node{
				ID:     uuid.New().String(),
				Type:   "text",
				X:      0,
				Y:      i * (nodeHeight + nodeGap),
				Width:  nodeWidth,
				Height: nodeHeight,
				Text:   &text,
			},
		}
		nodes = append(nodes, node)
	}

	// Create canvas
	c := &jsoncanvasext.Canvas{
		Nodes: nodes,
		Edges: []*jsoncanvas.Edge{},
	}

	return c
}
