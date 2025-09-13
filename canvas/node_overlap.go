package canvas

import jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"

// nodesOverlap checks if two nodes overlap spatially
func nodesOverlap(groupNode, node *jsoncanvas.Node) bool {
	// Check if the two rectangles intersect in both X and Y dimensions
	// Two rectangles overlap if they intersect in both dimensions

	// X dimension overlap: node's left edge is before group's right edge AND
	// node's right edge is after group's left edge
	xOverlap := node.X < groupNode.X+groupNode.Width && node.X+node.Width > groupNode.X

	// Y dimension overlap: node's top edge is before group's bottom edge AND
	// node's bottom edge is after group's top edge
	yOverlap := node.Y < groupNode.Y+groupNode.Height && node.Y+node.Height > groupNode.Y

	return xOverlap && yOverlap
}

// nodeInAnyGroup checks if a node overlaps with any group
func nodeInAnyGroup(node *jsoncanvas.Node, groups []*jsoncanvas.Node) bool {
	for _, group := range groups {
		if nodesOverlap(group, node) {
			return true
		}
	}

	return false
}
