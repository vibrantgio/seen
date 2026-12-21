package shape

import (
	"math"

	"github.com/vibrantgio/seen"
	"github.com/vibrantgio/seen/face"
	"github.com/vibrantgio/seen/point"
)

// The altitude of an equilateral triangle, sqrt(3)/2, sets the triangular patch
// size.
const ALTITUDE = 0.86602540378443864676372317075293618347140262690519

// nx is the number of columns and ny the number of rows.
func Patch(nx, ny float64) seen.Object {
	nx = math.Round(nx)
	ny = math.Round(ny)
	var faces face.Faces
	for x := 0.0; x < nx; x++ {
		var triangularPatch []point.Points
		for y := 0.0; y < ny; y++ {
			triangles := []point.Points{{
				{X: x, Y: y},
				{X: x + 1, Y: y - 0.5},
				{X: x + 1, Y: y + 0.5},
			}, {
				{X: x, Y: y},
				{X: x + 1, Y: y + 0.5},
				{X: x, Y: y + 1},
			}}
			for i := range triangles {
				for j := range triangles[i] {
					triangles[i][j].X *= ALTITUDE
					if int(x)%2 == 0 {
						triangles[i][j].Y += 0.5
					}
				}
				triangularPatch = append(triangularPatch, triangles[i])
			}
		}
		if int(x)%2 != 0 {
			for i := range triangularPatch[0] {
				triangularPatch[0][i].Y += ny
			}
			triangularPatch = append(triangularPatch, triangularPatch[0])
			triangularPatch = triangularPatch[1:]
		}
		for _, tri := range triangularPatch {
			faces = append(faces, face.FaceWith(tri))
		}
	}
	return NewShapeWithFaces("patch", faces)
}
