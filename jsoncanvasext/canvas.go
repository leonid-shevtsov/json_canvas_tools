package jsoncanvasext

import (
	jsoncanvas "github.com/supersonicpineapple/go-jsoncanvas/canvas"
)

// Canvas extends the original jsoncanvas.Canvas to use extended Node types
type Canvas struct {
	Nodes []*Node            `json:"nodes"`
	Edges []*jsoncanvas.Edge `json:"edges"`
}
