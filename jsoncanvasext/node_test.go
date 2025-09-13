package jsoncanvasext

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNodeUnknownFields(t *testing.T) {
	tests := []struct {
		name     string
		jsonData string
		expected map[string]any
	}{
		{
			name: "basic node with unknown fields",
			jsonData: `{
				"id": "node1",
				"type": "text",
				"x": 100,
				"y": 100,
				"width": 200,
				"height": 100,
				"text": "Hello World",
				"customField1": "customValue1",
				"customField2": 42,
				"customField3": true
			}`,
			expected: map[string]any{
				"customField1": "customValue1",
				"customField2": float64(42), // JSON numbers are unmarshaled as float64
				"customField3": true,
			},
		},
		{
			name: "node with nested unknown fields",
			jsonData: `{
				"id": "node2",
				"type": "file",
				"x": 200,
				"y": 200,
				"width": 150,
				"height": 80,
				"file": "example.md",
				"metadata": {
					"author": "test",
					"version": 1.0
				},
				"tags": ["important", "urgent"]
			}`,
			expected: map[string]any{
				"metadata": map[string]any{
					"author":  "test",
					"version": 1.0,
				},
				"tags": []any{"important", "urgent"},
			},
		},
		{
			name: "node without unknown fields",
			jsonData: `{
				"id": "node3",
				"type": "link",
				"x": 300,
				"y": 300,
				"width": 100,
				"height": 50,
				"url": "https://example.com"
			}`,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var node Node
			err := json.Unmarshal([]byte(tt.jsonData), &node)
			require.NoError(t, err)

			// Check that standard fields are populated
			assert.NotEmpty(t, node.ID)
			assert.NotEmpty(t, node.Type)

			// Check unknown fields
			assert.Equal(t, tt.expected, node.Unknown)

			// Test marshaling back to JSON
			marshaled, err := json.Marshal(node)
			require.NoError(t, err)

			// Parse back to verify unknown fields are preserved
			var node2 Node
			err = json.Unmarshal(marshaled, &node2)
			require.NoError(t, err)
			assert.Equal(t, node.Unknown, node2.Unknown)
		})
	}
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}
