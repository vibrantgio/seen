package point

import "github.com/vibrantgio/seen/matrix"

type Points []Point

func (points Points) MulB(m matrix.Matrix, outPoints Points) (barycenter Point) {
	if len(outPoints) != len(points) {
		panic("internal error, slice lengths don't match")
	}

	for i, p := range points {
		p.X, p.Y, p.Z = m.Transform3(p.X, p.Y, p.Z)
		outPoints[i] = p
		barycenter = barycenter.Plus(p)
	}

	return barycenter.Times(1.0 / float64(len(points)))
}

func (points Points) Mul(m matrix.Matrix) Points {
	pts := make(Points, len(points))
	for i, p := range points {
		pts[i].X, pts[i].Y, pts[i].Z = m.Transform3(p.X, p.Y, p.Z)
	}
	return pts
}

// Face sorting in the painter's algorithm uses the barycenter.
func (points Points) Barycenter() Point {
	var barycenter Point
	for _, p := range points {
		barycenter.X += p.X
		barycenter.Y += p.Y
		barycenter.Z += p.Z
	}
	return barycenter.Times(1.0 / float64(len(points)))
}

func (points Points) Clip(m matrix.Matrix, Z float64, clippedPoints Points) bool {
	if len(clippedPoints) != len(points) {
		panic("internal error, slice lengths don't match")
	}
	for i, p := range points {
		x, y, z, w := m.Transform(p.X, p.Y, p.Z, 1.0)
		if z <= Z {
			return false
		}
		clippedPoints[i] = Point{X: x / w, Y: y / w, Z: z / w}
	}
	return true
}

// The normal is not normalized.
func (points Points) Normal() Point {
	pointsLen := len(points)
	if pointsLen < 3 {
		return Point{Z: 1}
	}
	p0 := points[0]
	p1 := points[1]
	p2 := points[pointsLen-1]
	v0 := p1.Minus(p0)
	v1 := p2.Minus(p0)
	return v0.Cross(v1)
}

func (points Points) Round() {
	for i := range points {
		points[i] = points[i].Round()
	}
}
