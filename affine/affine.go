package affine

import (
	"github.com/vibrantgio/seen/point"
)

type Basis [3]point.Point

// A face that uses an affine transform for rendering must use these points.
// The coordinate system is right-handed: the x-axis points right, the y-axis
// points up and the z-axis points out of the screen.
var ORTHONORMAL_BASIS = Basis{
	{0, 0, 0},
	{20, 0, 0},
	{0, 20, 0}}

// The fields are in the order that SVG and HTML5 Canvas use:
//
//	| A C E |
//	| B D F |
//	| 0 0 1 |
type Matrix struct {
	A, B, C, D, E, F float64
}

// Canvas and SVG support only affine transformations, so text in a scene with
// a perspective projection uses an affine transform that approximates the
// projection of the text's planar face. Large strings of text that are not
// broken into their own shapes give unrealistic results.
//
// The points use positive x going right, positive y going up and positive z
// coming out of the screen; the Z component is not used. The vectors that
// the result transforms have the positive x-axis going right but the positive
// y-axis going down.
func SolveForAffineTransform(points Basis) Matrix {
	// The initial values of the points are fixed, so the state matrix can be
	// reused. Its upper triangular layout avoids a matrix factorization:
	// back-substitution solves the matrix equation directly.
	A := _INITIAL_STATE_MATRIX
	b := [...]float64{
		points[1].X,
		points[2].X,
		points[0].X,
		points[1].Y,
		points[2].Y,
		points[0].Y,
	}
	var x [6]float64
	n := len(A)
	for i := n - 1; i >= 0; i-- {
		x[i] = b[i]
		for j := i + 1; j < n; j++ {
			x[i] -= A[i][j] * x[j]
		}
		x[i] /= A[i][i]
	}
	// The affine transform needs y flipped.
	return Matrix{x[0], x[3], -x[1], -x[4], x[2], x[5]}
}

// The method is from
// http://stackoverflow.com/questions/22954239/given-three-points-compute-affine-transformation,
// applied to the ORTHONORMAL_BASIS vectors without their Z component. The
// rows are rearranged so that no matrix factorization is needed.
var _INITIAL_STATE_MATRIX = [6][6]float64{
	{20, 0, 1, 0, 0, 0},
	{0, 20, 1, 0, 0, 0},
	{0, 0, 1, 0, 0, 0},
	{0, 0, 0, 20, 0, 1},
	{0, 0, 0, 0, 20, 1},
	{0, 0, 0, 0, 0, 1},
}
