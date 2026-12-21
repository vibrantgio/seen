package layer

import (
	"github.com/vibrantgio/seen/color"
	"github.com/vibrantgio/seen/point"
)

type Fragment struct {
	// In screen coordinates.
	Points point.Points
	// Fill and Stroke are nil when the fragment is not filled or stroked.
	Fill    *color.Color
	Stroke  *color.Color
	Options map[string]string
}
