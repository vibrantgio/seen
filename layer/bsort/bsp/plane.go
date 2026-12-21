package bsp

import (
	"github.com/vibrantgio/seen/float"
	"github.com/vibrantgio/seen/matrix"
	"github.com/vibrantgio/seen/point"
)

// Points, Barycenter and Normal are in world space.
type Plane struct {
	Id int

	Points point.Points

	Barycenter point.Point

	Normal point.Point

	// A piece is a fragment of the face identified by Id. The renderer projects
	// a piece's own Points instead of the cached whole-face coordinates.
	Piece bool

	NoSplit bool
}

func PlaneWith(id int, points point.Points, model matrix.Matrix) Plane {
	plane := Plane{Id: id, Points: make(point.Points, len(points))}
	plane.Barycenter = points.MulB(model, plane.Points)
	plane.Normal = plane.Points.Normal().Normalize()
	return plane
}

// Parallel means that the planes have the same normal.
func (l Plane) ParallelWith(r Plane) bool {
	return float.Equal(l.Normal.Dot(r.Normal), 1.0)
}

func (l Plane) CoplanarWith(r Plane) bool {
	if parallel := float.Equal(l.Normal.Dot(r.Normal), 1.0); parallel {
		return float.Equal(l.Normal.Dot(l.Barycenter), r.Normal.Dot(r.Barycenter))
	}
	return false
}
