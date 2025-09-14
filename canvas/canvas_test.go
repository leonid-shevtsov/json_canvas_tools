package canvas

import (
	"testing"

	"json-canvas-tools/jsoncanvasext"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

func TestListToCanvas(t *testing.T) {
	examples := []struct {
		name     string
		lines    []string
		expected *jsoncanvasext.Canvas
	}{
		{
			name:  "empty list",
			lines: []string{},
			expected: &jsoncanvasext.Canvas{
				Nodes: []*jsoncanvasext.Node{},
				Edges: []*jsoncanvas.Edge{},
			},
		},
		{
			name:  "single line",
			lines: []string{"Task 1"},
			expected: &jsoncanvasext.Canvas{
				Nodes: []*jsoncanvasext.Node{
					{
						Node: jsoncanvas.Node{
							Type:   "text",
							X:      0,
							Y:      0,
							Width:  300,
							Height: 60,
							Text:   stringPtr("Task 1"),
						},
					},
				},
				Edges: []*jsoncanvas.Edge{},
			},
		},
		{
			name:  "multiple lines",
			lines: []string{"Task 1", "Task 2", "Task 3"},
			expected: &jsoncanvasext.Canvas{
				Nodes: []*jsoncanvasext.Node{
					{
						Node: jsoncanvas.Node{
							Type:   "text",
							X:      0,
							Y:      0,
							Width:  300,
							Height: 60,
							Text:   stringPtr("Task 1"),
						},
					},
					{
						Node: jsoncanvas.Node{
							Type:   "text",
							X:      0,
							Y:      70,
							Width:  300,
							Height: 60,
							Text:   stringPtr("Task 2"),
						},
					},
					{
						Node: jsoncanvas.Node{
							Type:   "text",
							X:      0,
							Y:      140,
							Width:  300,
							Height: 60,
							Text:   stringPtr("Task 3"),
						},
					},
				},
				Edges: []*jsoncanvas.Edge{},
			},
		},
	}

	for _, example := range examples {
		t.Run(example.name, func(t *testing.T) {
			result := ListToCanvas(example.lines)

			// Check that we have the right number of nodes
			assert.Len(t, result.Nodes, len(example.expected.Nodes))
			assert.Len(t, result.Edges, len(example.expected.Edges))

			// Check node properties (excluding ID which is random)
			for i, expectedNode := range example.expected.Nodes {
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

func TestPrintTree(t *testing.T) {
	nodesByID := map[string]*jsoncanvasext.Node{
		"1": {
			Node: jsoncanvas.Node{
				ID:   "1",
				Type: "text",
				Text: stringPtr("Root Task"),
			},
		},
		"2": {
			Node: jsoncanvas.Node{
				ID:   "2",
				Type: "text",
				Text: stringPtr("Subtask 1"),
			},
		},
		"3": {
			Node: jsoncanvas.Node{
				ID:    "3",
				Type:  "group",
				Label: stringPtr("Group Node"),
			},
		},
		"4": {
			Node: jsoncanvas.Node{
				ID:   "4",
				Type: "file",
				File: stringPtr("example.md"),
			},
		},
		"5": {
			Node: jsoncanvas.Node{
				ID:   "5",
				Type: "link",
				URL:  stringPtr("https://example.com"),
			},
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

func TestPrintTreeWithImages(t *testing.T) {
	nodesByID := map[string]*jsoncanvasext.Node{
		"1": {
			Node: jsoncanvas.Node{
				ID:   "1",
				Type: "file",
				File: stringPtr("image.png"),
			},
		},
		"2": {
			Node: jsoncanvas.Node{
				ID:   "2",
				Type: "file",
				File: stringPtr("document.pdf"),
			},
		},
		"3": {
			Node: jsoncanvas.Node{
				ID:   "3",
				Type: "link",
				URL:  stringPtr("https://example.com/image.jpg"),
			},
		},
		"4": {
			Node: jsoncanvas.Node{
				ID:   "4",
				Type: "link",
				URL:  stringPtr("https://example.com/page.html"),
			},
		},
		"5": {
			Node: jsoncanvas.Node{
				ID:   "5",
				Type: "file",
				File: stringPtr("photo.webp"),
			},
		},
	}

	tree := TreeNode{
		"1": TreeNode{},
		"2": TreeNode{},
		"3": TreeNode{},
		"4": TreeNode{},
		"5": TreeNode{},
	}

	result := PrintTree(nodesByID, tree, 0)

	// Check that image files are rendered with ![[filename]] syntax
	assert.Contains(t, result, "- ![[image.png]]")
	assert.Contains(t, result, "- ![[photo.webp]]")

	// Check that non-image files are rendered with [[filename]] syntax
	assert.Contains(t, result, "- [[document.pdf]]")

	// Check that image URLs are rendered with ![alt](url) syntax
	assert.Contains(t, result, "- ![image.jpg](https://example.com/image.jpg)")

	// Check that non-image URLs are rendered as plain URLs
	assert.Contains(t, result, "- https://example.com/page.html")
}

func TestIsImageFile(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"image.jpg", true},
		{"image.jpeg", true},
		{"image.png", true},
		{"image.gif", true},
		{"image.webp", true},
		{"IMAGE.JPG", true}, // case insensitive
		{"document.pdf", false},
		{"text.txt", false},
		{"https://example.com/image.png", true},
		{"https://example.com/page.html", false},
		{"", false},
		{"noextension", false},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			result := IsImageFile(test.path)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestCanvasToListString(t *testing.T) {
	canvas := &jsoncanvasext.Canvas{
		Nodes: []*jsoncanvasext.Node{
			{
				Node: jsoncanvas.Node{
					ID:   "1",
					Type: "text",
					Text: stringPtr("Root Task"),
				},
			},
			{
				Node: jsoncanvas.Node{
					ID:   "2",
					Type: "text",
					Text: stringPtr("Subtask 1"),
				},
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
	canvas := &jsoncanvasext.Canvas{
		Nodes: []*jsoncanvasext.Node{
			{
				Node: jsoncanvas.Node{
					ID:   "1",
					Type: "text",
					Text: stringPtr("Test Node"),
				},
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
	nodesByID := map[string]*jsoncanvasext.Node{
		"1": {
			Node: jsoncanvas.Node{
				ID:   "1",
				Type: "text",
				Text: stringPtr("Line 1\nLine 2\nLine 3"),
			},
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
	nodesByID := map[string]*jsoncanvasext.Node{
		"1": {
			Node: jsoncanvas.Node{
				ID:   "1",
				Type: "unknown",
			},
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
