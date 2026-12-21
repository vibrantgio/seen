package seen

import (
	"github.com/vibrantgio/seen/matrix"
	"github.com/vibrantgio/seen/quaternion"
	"github.com/vibrantgio/seen/transform"
)

type Transformer interface {
	// Relative to the parent's coordinate system.
	Translation() (tx, ty, tz float64)

	SetTranslation(tx, ty, tz float64)

	// Relative to the parent's coordinate system.
	Rotation() quaternion.Quat

	SetRotation(r quaternion.Quat)

	transform.Rotator

	Scale() (sx, sy, sz float64)

	SetScale(sx, sy, sz float64)

	// Relative to the parent.
	Matrix() matrix.Matrix
}

var _ Transformer = (*transform.Transform)(nil)
