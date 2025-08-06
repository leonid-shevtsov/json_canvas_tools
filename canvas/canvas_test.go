package canvas

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

func TestListToCanvas(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		expected *jsoncanvas.Canvas
	}{
		{
			name:  "empty list",
			lines: []string{},
			expected: &jsoncanvas.Canvas{
				Nodes: []*jsoncanvas.Node{},
				Edges: []*jsoncanvas.Edge{},
			},
		},
		{
			name:  "single line",
			lines: []string{"Task 1"},
			expected: &jsoncanvas.Canvas{
				Nodes: []*jsoncanvas.Node{
					{
						Type:   "text",
						X:      0,
						Y:      0,
						Width:  300,
						Height: 60,
						Text:   stringPtr("Task 1"),
					},
				},
				Edges: []*jsoncanvas.Edge{},
			},
		},
		{
			name:  "multiple lines",
			lines: []string{"Task 1", "Task 2", "Task 3"},
			expected: &jsoncanvas.Canvas{
				Nodes: []*jsoncanvas.Node{
					{
						Type:   "text",
						X:      0,
						Y:      0,
						Width:  300,
						Height: 60,
						Text:   stringPtr("Task 1"),
					},
					{
						Type:   "text",
						X:      0,
						Y:      70,
						Width:  300,
						Height: 60,
						Text:   stringPtr("Task 2"),
					},
					{
						Type:   "text",
						X:      0,
						Y:      140,
						Width:  300,
						Height: 60,
						Text:   stringPtr("Task 3"),
					},
				},
				Edges: []*jsoncanvas.Edge{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ListToCanvas(tt.lines)

			// Check that we have the right number of nodes
			assert.Equal(t, len(tt.expected.Nodes), len(result.Nodes))
			assert.Equal(t, len(tt.expected.Edges), len(result.Edges))

			// Check node properties (excluding ID which is random)
			for i, expectedNode := range tt.expected.Nodes {
				if i < len(result.Nodes) {
					actualNode := result.Nodes[i]
					assert.Equal(t, expectedNode.Type, actualNode.Type)
					assert.Equal(t, expectedNode.X, actualNode.X)
					assert.Equal(t, expectedNode.Y, actualNode.Y)
					assert.Equal(t, expectedNode.Width, actualNode.Width)
					assert.Equal(t, expectedNode.Height, actualNode.Height)
					assert.Equal(t, expectedNode.Text, actualNode.Text)
					assert.NotEmpty(t, actualNode.ID) // ID should be generated
				}
			}
		})
	}
}

func TestCanvasToList(t *testing.T) {
	tests := []struct {
		name     string
		canvas   *jsoncanvas.Canvas
		expected TreeNode
	}{
		{
			name: "empty canvas",
			canvas: &jsoncanvas.Canvas{
				Nodes: []*jsoncanvas.Node{},
				Edges: []*jsoncanvas.Edge{},
			},
			expected: TreeNode{},
		},
		{
			name: "single node",
			canvas: &jsoncanvas.Canvas{
				Nodes: []*jsoncanvas.Node{
					{
						ID:   "1",
						Type: "text",
						Text: stringPtr("Root"),
					},
				},
				Edges: []*jsoncanvas.Edge{},
			},
			expected: TreeNode{
				"1": TreeNode{},
			},
		},
		{
			name: "parent-child relationship",
			canvas: &jsoncanvas.Canvas{
				Nodes: []*jsoncanvas.Node{
					{
						ID:   "1",
						Type: "text",
						Text: stringPtr("Parent"),
					},
					{
						ID:   "2",
						Type: "text",
						Text: stringPtr("Child"),
					},
				},
				Edges: []*jsoncanvas.Edge{
					{
						ID:       "edge1",
						FromNode: "1",
						ToNode:   "2",
					},
				},
			},
			expected: TreeNode{
				"1": TreeNode{
					"2": TreeNode{},
				},
			},
		},
		{
			name: "multiple children",
			canvas: &jsoncanvas.Canvas{
				Nodes: []*jsoncanvas.Node{
					{
						ID:   "1",
						Type: "text",
						Text: stringPtr("Parent"),
					},
					{
						ID:   "2",
						Type: "text",
						Text: stringPtr("Child 1"),
					},
					{
						ID:   "3",
						Type: "text",
						Text: stringPtr("Child 2"),
					},
				},
				Edges: []*jsoncanvas.Edge{
					{
						ID:       "edge1",
						FromNode: "1",
						ToNode:   "2",
					},
					{
						ID:       "edge2",
						FromNode: "1",
						ToNode:   "3",
					},
				},
			},
			expected: TreeNode{
				"1": TreeNode{
					"2": TreeNode{},
					"3": TreeNode{},
				},
			},
		},
		{
			name: "disconnected nodes",
			canvas: &jsoncanvas.Canvas{
				Nodes: []*jsoncanvas.Node{
					{
						ID:   "1",
						Type: "text",
						Text: stringPtr("Node 1"),
					},
					{
						ID:   "2",
						Type: "text",
						Text: stringPtr("Node 2"),
					},
				},
				Edges: []*jsoncanvas.Edge{},
			},
			expected: TreeNode{
				"1": TreeNode{},
				"2": TreeNode{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CanvasToList(tt.canvas)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPrintTree(t *testing.T) {
	nodesByID := map[string]*jsoncanvas.Node{
		"1": {
			ID:   "1",
			Type: "text",
			Text: stringPtr("Root Task"),
		},
		"2": {
			ID:   "2",
			Type: "text",
			Text: stringPtr("Subtask 1"),
		},
		"3": {
			ID:    "3",
			Type:  "group",
			Label: stringPtr("Group Node"),
		},
		"4": {
			ID:   "4",
			Type: "file",
			File: stringPtr("example.md"),
		},
		"5": {
			ID:  "5",
			Type: "link",
			URL:  stringPtr("https://example.com"),
		},
	}

	tree := TreeNode{
		"1": TreeNode{
			"2": TreeNode{},
		},
		"3": TreeNode{},
		"4": TreeNode{},
		"5": TreeNode{},
	}

	result := PrintTree(nodesByID, tree, 0)

	expectedLines := []string{
		"- [ ] Root Task",
		"  - [ ] Subtask 1",
		"- [ ] Group Node",
		"- [[example.md]]",
		"- https://example.com",
	}

	for _, expectedLine := range expectedLines {
		assert.Contains(t, result, expectedLine)
	}
}

func TestCanvasToListString(t *testing.T) {
	canvas := &jsoncanvas.Canvas{
		Nodes: []*jsoncanvas.Node{
			{
				ID:   "1",
				Type: "text",
				Text: stringPtr("Root Task"),
			},
			{
				ID:   "2",
				Type: "text",
				Text: stringPtr("Subtask 1"),
			},
		},
		Edges: []*jsoncanvas.Edge{
			{
				ID:       "edge1",
				FromNode: "1",
				ToNode:   "2",
			},
		},
	}

	result, err := CanvasToListString(canvas)
	require.NoError(t, err)

	assert.Contains(t, result, "- [ ] Root Task")
	assert.Contains(t, result, "  - [ ] Subtask 1")
}

func TestCanvasToJSON(t *testing.T) {
	canvas := &jsoncanvas.Canvas{
		Nodes: []*jsoncanvas.Node{
			{
				ID:   "1",
				Type: "text",
				Text: stringPtr("Test Node"),
			},
		},
		Edges: []*jsoncanvas.Edge{},
	}

	result, err := CanvasToJSON(canvas)
	require.NoError(t, err)

	assert.Contains(t, result, `"id": "1"`)
	assert.Contains(t, result, `"type": "text"`)
	assert.Contains(t, result, `"text": "Test Node"`)
	assert.Contains(t, result, `"nodes"`)
	assert.Contains(t, result, `"edges"`)
}

func TestPrintTreeWithMultilineText(t *testing.T) {
	nodesByID := map[string]*jsoncanvas.Node{
		"1": {
			ID:   "1",
			Type: "text",
			Text: stringPtr("Line 1\nLine 2\nLine 3"),
		},
	}

	tree := TreeNode{
		"1": TreeNode{},
	}

	result := PrintTree(nodesByID, tree, 0)

	expectedLines := []string{
		"- [ ] Line 1",
		"  Line 2",
		"  Line 3",
	}

	for _, expectedLine := range expectedLines {
		assert.Contains(t, result, expectedLine)
	}
}

func TestPrintTreeWithFallback(t *testing.T) {
	nodesByID := map[string]*jsoncanvas.Node{
		"1": {
			ID:   "1",
			Type: "unknown",
		},
	}

	tree := TreeNode{
		"1": TreeNode{},
	}

	result := PrintTree(nodesByID, tree, 0)

	// Should contain JSON representation of the node
	assert.Contains(t, result, `"id":"1"`)
	assert.Contains(t, result, `"type":"unknown"`)
}

// Helper function to create string pointers
func stringPtr(s string) *string {
	return &s
}
