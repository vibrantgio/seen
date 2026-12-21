package color

import "math/rand"

type DriftingSource struct {
	drift, hue, sat, lit, opacity float64
}

var _ Source = (*DriftingSource)(nil)

func NewDriftingSource() *DriftingSource {
	return &DriftingSource{
		drift:   0.03,
		hue:     rand.Float64(),
		sat:     0.5,
		lit:     0.4,
		opacity: 1.0,
	}
}

func NewDriftingSourceWith(options ...SourceOption) *DriftingSource {
	c := NewDriftingSource()
	for _, opt := range options {
		switch o := opt.(type) {
		case Drift:
			c.drift = o.Value()
		case Hue:
			c.hue = o.Value()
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

func (c *DriftingSource) Read() Color {
	c.hue += (rand.Float64() - 0.5) * c.drift
	for c.hue < 0 {
		c.hue += 1
	}
	for c.hue > 1 {
		c.hue -= 1
	}
	return ColorHSL(c.hue, c.sat, c.lit, c.opacity)
}
