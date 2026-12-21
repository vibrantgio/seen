package bsp

import (
	"math"

	"github.com/vibrantgio/seen/float"
)

// In world units. Plane normals are unit length, so Normal.Dot(p)-d is a true
// distance, and an absolute tolerance keeps the classification independent of
// a model's distance from the origin: a relative epsilon's dead zone grows
// with coordinate magnitude. Measured on mocap scenes, genuine
// interpenetrations are >= 1e-3 world units deep and numerical jitter stays
// below 1e-6, so 1e-5 separates the two cleanly.
const SideEpsilon = 1e-5

// -1 is the negative-normal side of the plane, +1 the positive-normal side,
// and 0 is on the plane within SideEpsilon.
func side(distance float64) int {
	switch {
	case distance < -SideEpsilon:
		return -1
	case distance > +SideEpsilon:
		return +1
	case math.IsNaN(distance):
		// A NaN distance (degenerate plane normal) must not read as on the plane:
		// grouping unrelated faces as coplanar with a garbage partition would
		// collapse them into one unsorted node.
		return +1
	}
	return 0
}

type PlaneComparison int

const (
	Coplanar = PlaneComparison(iota)
	Before
	Behind
	Splits
)

// Before means that r is entirely on l's negative-normal side, Behind that r
// is entirely on the positive-normal side, and Splits that l's plane cuts r's
// polygon.
func Compare(l, r Plane) PlaneComparison {
	if parallel := float.Equal(l.Normal.Dot(r.Normal), 1.0); parallel {
		d := l.Normal.Dot(l.Barycenter)
		dr := r.Normal.Dot(r.Barycenter)
		switch side(d - dr) {
		case 0:
			return Coplanar
		case +1:
			return Before
		default:
			return Behind
		}
	}
	d := l.Normal.Dot(l.Barycenter)
	c := Coplanar
	for _, p := range r.Points {
		switch side(l.Normal.Dot(p) - d) {
		case -1:
			if c == Behind {
				return Splits
			}
			c = Before
		case +1:
			if c == Before {
				return Splits
			}
			c = Behind
		}
	}
	return c
}
