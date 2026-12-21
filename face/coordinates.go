package face

import (
	"github.com/vibrantgio/seen/matrix"
	"github.com/vibrantgio/seen/point"
)

// To force a re-computation, mark the face as Dirty.
type Coordinates struct {
	Face *Face

	// Model to World space transformation.
	Model      matrix.Matrix
	WorldSpace struct {
		Points     point.Points
		Barycenter point.Point
		Normal     point.Point
	}

	Projection    matrix.Matrix
	InViewFrustum bool

	Viewport    matrix.Matrix
	ScreenSpace struct {
		Points     point.Points
		Barycenter point.Point
		Normal     point.Point
	}
}

func (r *Coordinates) MaybeUpdate(points point.Points, model, projection, viewport matrix.Matrix) bool {
	if !model.Equal(r.Model) || !projection.Equal(r.Projection) || !viewport.Equal(r.Viewport) {
		r.Update(points, model, projection, viewport)
		return true
	}
	return false
}

func (r *Coordinates) Update(points point.Points, model, projection, viewport matrix.Matrix) {
	r.Model = model
	r.Projection = projection
	r.Viewport = viewport
	if len(r.WorldSpace.Points) != len(points) {
		r.WorldSpace.Points = make([]point.Point, len(points))
	}
	if len(r.ScreenSpace.Points) != len(points) {
		r.ScreenSpace.Points = make([]point.Point, len(points))
	}

	r.WorldSpace.Barycenter = points.MulB(r.Model, r.WorldSpace.Points)
	r.WorldSpace.Normal = r.WorldSpace.Points.Normal().Normalize()

	var clippedPoints = make(point.Points, len(r.WorldSpace.Points))
	if r.InViewFrustum = r.WorldSpace.Points.Clip(r.Projection, -2, clippedPoints); r.InViewFrustum {
		r.ScreenSpace.Barycenter = clippedPoints.MulB(r.Viewport, r.ScreenSpace.Points)
		r.ScreenSpace.Normal = r.ScreenSpace.Points.Normal().Normalize()
	}
}
