package canvas

import (
	"encoding/json"
	"fmt"

	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// CanvasToJSON converts a JSONCanvas to JSON string
func CanvasToJSON(c *jsoncanvas.Canvas) (string, error) {
	output, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "", fmt.Errorf("error marshaling JSON: %w", err)
	}

	return string(output), nil
}
