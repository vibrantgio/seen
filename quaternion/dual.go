package quaternion

import (
	"fmt"

	"github.com/vibrantgio/seen/float"
	"github.com/vibrantgio/seen/matrix"
)

// A point transformed with it first has rotation applied and then translation,
// the same order as a homogeneous matrix.
type Dual struct{ Real, Dual Quat }

var DualIdentity = Dual{Real: Identity}

// Shorthand for Translate(tx, ty, tz).Rotate(r).
func DQ(tx, ty, tz float64, r Quat) Dual {
	return Dual{r, Q(tx, ty, tz, 0).Mul(r).Scale(0.5)}
}

func (dq Dual) Translate(tx, ty, tz float64) Dual {
	return dq.Mul(Dual{Identity, Q(tx, ty, tz, 0).Scale(0.5)})
}

func (dq Dual) Rotate(r Quat) Dual {
	return dq.Mul(Dual{Real: r})
}

func (dq Dual) Rotation() Quat {
	return dq.Real
}

func (dq Dual) Translation() (x, y, z float64) {
	t := dq.Dual.Mul(dq.Real.Conjugate()).Scale(2.0)
	return t.X, t.Y, t.Z
}

func (dq Dual) Conjugate() Dual {
	return Dual{dq.Real.Conjugate(), dq.Dual.Conjugate()}
}

func (lhs Dual) Add(rhs Dual) Dual {
	return Dual{lhs.Real.Add(rhs.Real), lhs.Dual.Add(rhs.Dual)}
}

func (dq Dual) Scale(scale float64) Dual {
	return Dual{dq.Real.Scale(scale), dq.Dual.Scale(scale)}
}

func (lhs Dual) Dot(rhs Dual) float64 {
	return lhs.Real.Dot(rhs.Real)
}

func (lhs Dual) Mul(rhs Dual) Dual {
	return Dual{lhs.Real.Mul(rhs.Real), lhs.Real.Mul(rhs.Dual).Add(lhs.Dual.Mul(rhs.Real))}
}

func (dq Dual) Normalize() Dual {
	magnitude := dq.Real.Length()
	if float.Equal(magnitude, 0) {
		return Dual{Real: Identity}
	}
	return dq.Scale(1.0 / magnitude)
}

// The vector goes from the space described by the dual quaternion into the
// parent space. This takes 38 muls and 27 adds. A homogeneous matrix
// transform takes 9 muls and 9 adds, but needs to have the Matrix extracted
// first.
func (dq Dual) Transform(x, y, z float64) (float64, float64, float64) {
	vx, vy, vz := dq.Real.Transform(x, y, z)
	dx, dy, dz := dq.Translation()
	return vx + dx, vy + dy, vz + dz
}

// The top left 3x3 matrix contains the rotation and the top right 3x1 vector
// contains the translation.
func (dq Dual) Matrix() matrix.Matrix {
	x, y, z, w := dq.Real.X, dq.Real.Y, dq.Real.Z, dq.Real.W
	xx, yy, zz := x*x, y*y, z*z
	xy, wz := x*y, w*z
	xz, wy := x*z, w*y
	yz, wx := y*z, w*x
	tx, ty, tz := dq.Translation()
	return [4][4]float64{
		{1 - 2*(yy+zz), 2 * (xy - wz), 2 * (xz + wy), tx},
		{2 * (xy + wz), 1 - 2*(xx+zz), 2 * (yz - wx), ty},
		{2 * (xz - wy), 2 * (yz + wx), 1 - 2*(xx+yy), tz},
		{0, 0, 0, 1},
	}
}

func (lhs Dual) Equal(rhs Dual) bool {
	return lhs.Real.Equal(rhs.Real) && lhs.Dual.Equal(rhs.Dual)
}

func (dq Dual) String() string {
	return fmt.Sprintf("{%v, %v}", dq.Real, dq.Dual)
}
