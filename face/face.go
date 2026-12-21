package face

import (
	"github.com/vibrantgio/seen/matrix"
	"github.com/vibrantgio/seen/point"
	"github.com/vibrantgio/seen/shader"
)

// A planar object in 3D space. The points need not be convex, but they should
// be non-degenerate.
type Face struct {
	Points point.Points

	// Unique, so that the render face cache can look the face up quickly.
	Id int

	// True overrides backface culling, which is useful if the material is
	// transparent.
	ShowBackfaces bool

	FillMaterial *shader.Material

	StrokeMaterial *shader.Material

	// Set it to force the Coordinates generated from the face to be regenerated.
	Dirty bool

	// The option "stroke-width" goes in the style of PathPainter.Stroke. The
	// options "font" and "anchor" go in the style of TextPainter.FillText as
	// "font" and "text-anchor".
	Options map[string]string
}

// The array backing the points slice is integrated into the face.
func FaceWith(points point.Points) Face {
	face := Face{}
	face.Id = UniqueId()
	face.Options = make(map[string]string)
	face.Points = points
	return face
}

func (face *Face) SetFill(value any) (err error) {
	face.FillMaterial, err = shader.NewMaterialWith(value)
	return
}

func (face *Face) SetStroke(value any) (err error) {
	face.StrokeMaterial, err = shader.NewMaterialWith(value)
	return
}

func (face *Face) Coordinates(model, projection, viewport matrix.Matrix) Coordinates {
	rendering := Coordinates{}
	rendering.Face = face
	rendering.Update(face.Points, model, projection, viewport)
	return rendering
}
