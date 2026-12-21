package light

import (
	"github.com/vibrantgio/seen/color"
	"github.com/vibrantgio/seen/intensity"
	"github.com/vibrantgio/seen/matrix"
	"github.com/vibrantgio/seen/point"
	"github.com/vibrantgio/seen/transform"
)

type Light struct {
	transform.Transform
	Kind  Kind
	Point point.Point

	Color color.Color

	// A value between 0.0 and 1.0: 0.0 turns the light off, and 1.0 adds the
	// value of the Color field to the face being lit.
	Intensity intensity.Intensity

	Normal  point.Point
	Enabled bool
}

func Of(kind Kind) (l Light) {
	l.Transform = transform.Default
	l.Kind = kind
	l.Point = point.Point{}
	l.Color = color.White
	l.Intensity = intensity.Default
	l.Normal = point.Point{X: 1, Y: -1, Z: -1}.Normalize()
	l.Enabled = true
	return
}

func (l Light) IsEnabled() bool {
	return l.Enabled
}

func (l Light) ShaderData(model matrix.Matrix) (lsd ShaderData) {
	lsd.Kind = l.Kind
	lsd.Point = l.Point.Mul(model)
	lsd.Color = l.Color.Scale(float64(l.Intensity))
	lsd.Intensity = l.Intensity
	origin := point.Point{}.Mul(model)
	lsd.Normal = l.Normal.Mul(model).Minus(origin).Normalize()
	return lsd
}
