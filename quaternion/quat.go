package quaternion

import (
	"fmt"
	"math"

	"github.com/vibrantgio/seen/float"
	"github.com/vibrantgio/seen/matrix"
)

// Quaternion multiplications create more natural mouse rotations.
//
// Attribution: adapted from
// http://glprogramming.com/codedump/godecho/quaternion.html
type Quat struct {
	X, Y, Z, W float64
}

const PixelsPerRadian = 150

var Identity = Quat{0, 0, 0, 1}

func Q(x, y, z, w float64) Quat {
	return Quat{x, y, z, w}
}

// The rotation angle is in radians. A zero axis vector gives the Identity
// quaternion.
func AxisAngle(x, y, z, angle float64) Quat {
	l := math.Sqrt(x*x + y*y + z*z)
	if float.Equal(l, 0) {
		return Identity
	}
	s, c := math.Sincos(angle / 2)
	return Quat{s * x / l, s * y / l, s * z / l, c}
}

func RotX(angle float64) Quat {
	s, c := math.Sincos(angle / 2)
	return Quat{s, 0.0, 0.0, c}
}

func RotY(angle float64) Quat {
	s, c := math.Sincos(angle / 2)
	return Quat{0.0, s, 0.0, c}
}

func RotZ(angle float64) Quat {
	s, c := math.Sincos(angle / 2)
	return Quat{0.0, 0.0, s, c}
}

func (q Quat) String() string {
	return fmt.Sprintf("{X=%v,Y=%v,Z=%v,W=%v}", q.X, q.Y, q.Z, q.W)
}

func (lhs Quat) Equal(rhs Quat) bool {
	return float.EqualPairs(lhs.X, rhs.X, lhs.Y, rhs.Y, lhs.Z, rhs.Z, lhs.W, rhs.W)
}

func (q Quat) Conjugate() Quat {
	return Quat{-q.X, -q.Y, -q.Z, q.W}
}

func (lhs Quat) Add(rhs Quat) Quat {
	return Quat{lhs.X + rhs.X, lhs.Y + rhs.Y, lhs.Z + rhs.Z, lhs.W + rhs.W}
}

func (q Quat) Scale(scale float64) Quat {
	return Quat{q.X * scale, q.Y * scale, q.Z * scale, q.W * scale}
}

// For two normalized quaternions, the result is 1 if they are equal, -1 if they
// are opposite and 0 if they are perpendicular.
func (lhs Quat) Dot(rhs Quat) float64 {
	return lhs.X*rhs.X + lhs.Y*rhs.Y + lhs.Z*rhs.Z + lhs.W*rhs.W
}

func (q Quat) Length() float64 {
	return math.Sqrt(q.Dot(q))
}

func (q Quat) Normalize() Quat {
	magnitude := q.Length()
	if float.Equal(magnitude, 0) {
		return Identity
	}
	return q.Scale(1 / magnitude)
}

// The Hamilton product is not commutative: q1.Mul(q2) does not necessarily
// equal q2.Mul(q1).
func (lhs Quat) Mul(rhs Quat) Quat {
	return Quat{
		lhs.W*rhs.X + lhs.X*rhs.W + lhs.Y*rhs.Z - lhs.Z*rhs.Y,
		lhs.W*rhs.Y - lhs.X*rhs.Z + lhs.Y*rhs.W + lhs.Z*rhs.X,
		lhs.W*rhs.Z + lhs.X*rhs.Y - lhs.Y*rhs.X + lhs.Z*rhs.W,
		lhs.W*rhs.W - lhs.X*rhs.X - lhs.Y*rhs.Y - lhs.Z*rhs.Z,
	}
}

// q' = qqX
func (q Quat) RotX(angle float64) Quat {
	s, c := math.Sincos(angle / 2)
	return q.Mul(Quat{s, 0.0, 0.0, c})
}

// q' = qqY
func (q Quat) RotY(angle float64) Quat {
	s, c := math.Sincos(angle / 2)
	return q.Mul(Quat{0.0, s, 0.0, c})
}

// q' = qqZ
func (q Quat) RotZ(angle float64) Quat {
	s, c := math.Sincos(angle / 2)
	return q.Mul(Quat{0.0, 0.0, s, c})
}

// It performs q*v*q' on the passed in vector.
func (q Quat) Transform(vx, vy, vz float64) (x, y, z float64) {
	cross := func(ax, ay, az, bx, by, bz float64) (x, y, z float64) {
		return ay*bz - az*by, az*bx - ax*bz, ax*by - ay*bx
	}

	tx, ty, tz := cross(2*q.X, 2*q.Y, 2*q.Z, vx, vy, vz)
	ux, uy, uz := cross(q.X, q.Y, q.Z, tx, ty, tz)
	x = vx + q.W*tx + ux
	y = vy + q.W*ty + uy
	z = vz + q.W*tz + uz
	return
}

func (q Quat) Matrix() matrix.Matrix {
	x, y, z, w := q.X, q.Y, q.Z, q.W
	xx, yy, zz := x*x, y*y, z*z
	xy, wz := x*y, w*z
	xz, wy := x*z, w*y
	yz, wx := y*z, w*x
	return [4][4]float64{
		{1 - 2*(yy+zz), 2 * (xy - wz), 2 * (xz + wy), 0},
		{2 * (xy + wz), 1 - 2*(xx+zz), 2 * (yz - wx), 0},
		{2 * (xz - wy), 2 * (yz + wx), 1 - 2*(xx+yy), 0},
		{0, 0, 0, 1},
	}
}
