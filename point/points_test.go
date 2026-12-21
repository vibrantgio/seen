package point

import (
	"testing"

	"github.com/vibrantgio/seen/float"
)

func TestPointsRoundAlterInSlice(t *testing.T) {
	points := Points{{1.4, 1.5, 1.6}, {1.2, 1.5, 1.6}}

	points[0] = points[0].Round()
	points[1] = points[1].Round()

	p := points[0]
	if !float.EqualPairs(p.X, 1, p.Y, 2, p.Z, 2) {
		t.Fail()
	}
	p = points[1]
	if !float.EqualPairs(p.X, 1, p.Y, 2, p.Z, 2) {
		t.Fail()
	}
}
func TestPointsRoundAlteredInFor(t *testing.T) {
	points := Points{{1.4, 1.5, 1.6}, {1.2, 1.5, 1.6}}

	for i, p := range points {
		points[i] = p.Round()
	}

	p := points[0]
	if !float.EqualPairs(p.X, 1, p.Y, 2, p.Z, 2) {
		t.Fail()
	}
	p = points[1]
	if !float.EqualPairs(p.X, 1, p.Y, 2, p.Z, 2) {
		t.Fail()
	}
}
