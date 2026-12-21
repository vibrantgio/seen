package camera

import (
	"github.com/vibrantgio/seen/matrix"
	"github.com/vibrantgio/seen/point"
	"github.com/vibrantgio/seen/projection"
	"github.com/vibrantgio/seen/transform"
)

// A world point p goes into clip space as Projection · View() · p; the
// Viewport then maps the normalized device coordinates to pixels.
type Camera struct {
	// Applied to WORLD points directly: it is a view matrix, not a pose that
	// gets inverted. Rotation therefore orbits the world origin.
	transform.Transform

	Projection matrix.Matrix

	// In world space. Its translation is applied AFTER Transform (see View),
	// so it does not disturb Transform's world-transform semantics.
	Eye point.Point

	// The fit scale that maps the region of interest into the canonical view
	// volume; matrix.Identity when unused.
	Norm matrix.Matrix
}

var Default = CameraWithProjection(projection.DefaultPerspective)

func CameraWithProjection(projection matrix.Matrix) Camera {
	return Camera{
		Transform:  transform.Default,
		Projection: projection,
		Eye:        point.Pt(0, 0, 1),
		Norm:       matrix.Identity,
	}
}

// Transform first (world-transform semantics), then the eye translation,
// then the fit normalization.
func (c Camera) View() matrix.Matrix {
	return c.Norm.Mul(matrix.Translate(-c.Eye.X, -c.Eye.Y, -c.Eye.Z)).Mul(c.Matrix())
}

// The projection matrix's row 3 of [0, 0, −1, 0] makes w_clip vanish exactly
// at the view-space origin, so the center of projection is View()⁻¹ · 0.
// This is independent of the frustum's near/far and accounts for camera
// dolly and fit offsets. Sorting layers need it to order faces from the eye
// outward.
//
// For a degenerate view (e.g. a zero-scale Norm) it falls back to the
// estimate −1/proj[2][2] against the fully composed projection
// Projection · View().
func (c Camera) EyeInWorld() point.Point {
	if inv, ok := c.View().Invert(); ok {
		ex, ey, ez := inv.Transform3(0, 0, 0)
		return point.Pt(ex, ey, ez)
	}
	proj := c.Projection.Mul(c.View())
	return point.Pt(0, 0, -1.0/proj[2][2])
}
