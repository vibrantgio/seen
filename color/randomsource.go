package color

import "math/rand"

type RandomSource struct {
	sat, lit, opacity float64
}

var _ Source = (*RandomSource)(nil)

func NewRandomSource() *RandomSource {
	return &RandomSource{
		sat:     0.5,
		lit:     0.4,
		opacity: 1.0,
	}
}

func NewRandomSourceWith(options ...SourceOption) *RandomSource {
	c := NewRandomSource()
	for _, opt := range options {
		switch o := opt.(type) {
		case Sat:
			c.sat = o.Value()
		case Lit:
			c.lit = o.Value()
		case Opacity:
			c.opacity = o.Value()
		}
	}
	return c
}

func (c *RandomSource) Read() Color {
	return ColorHSL(rand.Float64(), c.sat, c.lit, c.opacity)
}
