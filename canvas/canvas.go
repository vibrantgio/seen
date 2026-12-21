package canvas

import (
	"github.com/vibrantgio/seen/affine"
	"github.com/vibrantgio/seen/point"
)

type Canvas interface {
	Path() PathPainter
	Rect() RectPainter
	Circle() CirclePainter
	Text() TextPainter

	Reset()
	Cleanup()
}

type PathPainter interface {
	// After Path, call Fill or Stroke, or both, to paint the path.
	Path(points []point.Point) PathPainter

	Fill(Style)

	// Key "stroke-width" is supported in style.
	Stroke(Style)
}

type RectPainter interface {
	Rect(width, height float64) RectPainter
	CornerRadius(rx, ry float64) RectPainter

	Fill(Style)
}

type CirclePainter interface {
	Circle(center point.Point, radius float64) CirclePainter

	Fill(Style)
}

type TextPainter interface {
	// transform approximates the 3D transform of the plane on which the text is
	// painted. Style supports the keys "fill", "font" and "text-anchor".
	FillText(transform affine.Matrix, text string, style Style)
}

type Style = map[string]string
