package projection

import (
	"math"

	"github.com/vibrantgio/seen/matrix"
)

// The cube of the points that the matrix projects to clip coordinates is
// l,r,b,t,n,f = -r,r,-t,t,-n,-f. A clip coordinate that is not
// clipped holds -wc < xc,yc,zc < wc. Dividing xc,yc,zc by wc gives coordinates
// in the range [-1,1], which a viewport maps to screen coordinates.
func Frustum(r, t, n, f float64) matrix.Matrix {
	return matrix.Matrix{
		{n / r, 0, 0, 0},
		{0, n / t, 0, 0},
		{0, 0, (f + n) / (n - f), 2 * f * n / (n - f)},
		{0, 0, -1, 0},
	}
}

func Perspective(fovy, aspect, near, far float64) matrix.Matrix {
	t := math.Tan(0.5*fovy) * near
	r := t * aspect
	return Frustum(r, t, near, far)
}

var DefaultPerspective = Frustum(1, 1, 1, 100)

func Ortho(r, t, n, f float64) matrix.Matrix {
	return matrix.Matrix{
		{1 / r, 0, 0, 0},
		{0, 1 / t, 0, 0},
		{0, 0, 2 / (n - f), (f + n) / (n - f)},
		{0, 0, 0, 1},
	}
}

var DefaultOrthographic = Ortho(1, 1, 1, 100)
