package canvas

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"json-canvas-tools/jsoncanvasext"
)

// CanvasToJSON converts a JSONCanvas to JSON string
func CanvasToJSON(c *jsoncanvasext.Canvas) (string, error) {
	output, err := json.Marshal(c, jsontext.WithIndent("  "))
	if err != nil {
		return "", fmt.Errorf("error marshaling JSON: %w", err)
	}

	return string(output), nil
}
