package jsoncanvasext

import (
	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// Node extends the original jsoncanvas.Node with support for unknown fields in json/v2
type Node struct {
	jsoncanvas.Node

	Unknown map[string]any `json:",unknown"` //nolint:tagliatelle
}
