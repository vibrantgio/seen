package matrix_test

import (
	"math"
	"testing"

	"github.com/vibrantgio/seen/float"
	"github.com/vibrantgio/seen/matrix"
)

func TestMatrixRotationOrthonormal(t *testing.T) {
	MR := matrix.RotateX(0.1 * math.Pi).RotateY(0.1 * math.Pi).RotateZ(0.1 * math.Pi)
	RT := MR.Transpose()
	I := MR.Mul(RT)
	if !I.Equal(matrix.Identity) {
		t.Log("Exp: IdentityMatrix")
		t.Errorf("Got: %.4v", I)
	}
}

func TestMatrixInvert(t *testing.T) {
	MR := matrix.RotateX(0.1 * math.Pi).RotateY(0.1 * math.Pi).RotateZ(0.1 * math.Pi)
	MRS := MR.Scale(1, 2, 3)
	if Ri, ok := MRS.Invert(); !ok {
		t.Error("matrix not invertable")
	} else {

		I := MRS.Mul(Ri)

		if !I.Equal(matrix.Identity) {
			t.Log("R * Ri")
			t.Log("  Exp: IdentityMatrix")
			t.Errorf("  Got: %.4v", I)
		}

		det := MRS.Determinant()
		if float.Equal(det, 0.0) {
			t.Errorf("Determinant != 0 but got %.4v", det)
		}
	}
}

func TestMatrixExtractScale(t *testing.T) {
	// Scale extraction assumes that R is orthonormal (Rt * R = R * Rt = I, Rt is
	// R transposed) and that the S components are >= 0.

	// TRS = T * RS, so zeroing TRS03, TRS13 and TRS23 gives RS.

	// (RS)t * RS = St * (Rt * R) * S = St * S, and St == S because the scale is
	// on the diagonal. SS00, SS11 and SS22 hold the squared scale components;
	// their square roots give SX, SY and SZ.
	MR := matrix.RotateX(0.1 * math.Pi).RotateY(0.1 * math.Pi).RotateZ(0.1 * math.Pi)

	MS := matrix.Scale(2, 3, 4)

	MRxMS := MR.Mul(MS)
	MRxMS_T := MRxMS.Transpose()
	StS := MRxMS_T.Mul(MRxMS)

	sx, sy, sz := math.Sqrt(StS[0][0]), math.Sqrt(StS[1][1]), math.Sqrt(StS[2][2])

	if !float.EqualPairs(sx, 2, sy, 3, sz, 4) {
		t.Errorf("EqualPairs:\nExp: {2,3,4}\nGot: {%.5v,%.5v,%.5v}", sx, sy, sz)
	}
}

// Scene.FitCenter sets Camera.Norm to 1/2200 per axis for a fixed reference
// distance: the determinant is far below any absolute epsilon, yet the matrix
// is invertible.
func TestMatrixInvertSmallScale(t *testing.T) {
	s := 1.0 / 2200.0
	view := matrix.Scale(s, s, s).Translate(0, 0, -2200)
	inv, ok := view.Invert()
	if !ok {
		t.Fatal("small-prescale view matrix reported singular")
	}
	if I := view.Mul(inv); !I.Equal(matrix.Identity) {
		t.Errorf("view * view^-1 != I, got %.4v", I)
	}
	// The eye recovery this exists for: the preimage of the origin.
	x, y, z := inv.Transform3(0, 0, 0)
	if math.Abs(x) > 1e-9 || math.Abs(y) > 1e-9 || math.Abs(z-2200) > 1e-6 {
		t.Errorf("eye = (%v, %v, %v), want (0, 0, 2200)", x, y, z)
	}
}

func TestMatrixInvertSingular(t *testing.T) {
	if _, ok := matrix.Scale(0, 1, 1).Invert(); ok {
		t.Error("zero-scale matrix reported invertible")
	}
	collapsed := matrix.Identity
	collapsed[2] = collapsed[1] // two identical rows: det = 0 at unit scale
	if _, ok := collapsed.Invert(); ok {
		t.Error("rank-deficient matrix reported invertible")
	}
}
