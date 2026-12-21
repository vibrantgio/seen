package shape

import (
	"slices"

	"github.com/vibrantgio/seen"
	"github.com/vibrantgio/seen/affine"
	"github.com/vibrantgio/seen/face"
)

// The text is set as face option "text" before faceOptions are assigned.
//
//	font	e.g. "20px sans-serif" or "10px Roboto"
//	anchor	e.g. "middle"
func Text(text string, faceOptions map[string]string) seen.Object {
	f := face.FaceWith(slices.Clone(affine.ORTHONORMAL_BASIS[:]))
	f.Options["text"] = text
	for key, val := range faceOptions {
		f.Options[key] = val
	}
	return NewShapeWithFaces("text", face.Faces{f})
}
