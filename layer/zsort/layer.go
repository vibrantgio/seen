package zsort

import (
	"cmp"
	"slices"

	"github.com/vibrantgio/seen"
	"github.com/vibrantgio/seen/canvas"
	"github.com/vibrantgio/seen/face"
	"github.com/vibrantgio/seen/layer"
	"github.com/vibrantgio/seen/light"
	"github.com/vibrantgio/seen/matrix"
)

type Layer struct {
	scene      *seen.Scene
	cache      map[int]face.Coordinates
	zfragments []zfragment
}

type zfragment struct {
	z        float64
	fragment layer.Fragment
}

var _ layer.Layer = (*Layer)(nil)

func NewLayerForScene(scene *seen.Scene) layer.Layer {
	return &Layer{
		scene:      scene,
		cache:      make(map[int]face.Coordinates),
		zfragments: make([]zfragment, 0, 32),
	}
}

func (l *Layer) RenderOn(canvas canvas.Canvas) {
	projection := l.scene.Camera.Projection.Mul(l.scene.Camera.View())

	viewport := l.scene.Viewport.Screen

	l.zfragments = l.zfragments[:0]

	l.scene.Group.EachRenderable(func(object seen.Object, lights []light.ShaderData, model matrix.Matrix) {
		faces := object.Faces()
		for i := range faces {
			f := &faces[i]

			var coordinates face.Coordinates
			if l.scene.Regenerate {
				coordinates = f.Coordinates(model, projection, viewport)
			} else {
				var updated, present bool
				if coordinates, present = l.cache[f.Id]; !present {
					coordinates = f.Coordinates(model, projection, viewport)
					updated = true
				} else {
					if f.Dirty {
						coordinates.Update(f.Points, model, projection, viewport)
						updated = true
					} else {
						updated = coordinates.MaybeUpdate(f.Points, model, projection, viewport)
					}
				}
				if updated {
					l.cache[f.Id] = coordinates
				}
			}
			f.Dirty = false

			if (l.scene.ShowBackfaces || f.ShowBackfaces || coordinates.ScreenSpace.Normal.Z < 0.0) && coordinates.InViewFrustum {
				var zfrag zfragment
				zfrag.z = coordinates.ScreenSpace.Barycenter.Z
				zfrag.fragment.Points = coordinates.ScreenSpace.Points

				barycenter := coordinates.WorldSpace.Barycenter
				normal := coordinates.WorldSpace.Normal
				if f.FillMaterial != nil {
					fill := f.FillMaterial.Shade(l.scene.Shader, lights, barycenter, normal)
					zfrag.fragment.Fill = &fill
				}
				if f.StrokeMaterial != nil {
					stroke := f.StrokeMaterial.Shade(l.scene.Shader, lights, barycenter, normal)
					zfrag.fragment.Stroke = &stroke
				}
				zfrag.fragment.Options = f.Options

				// Painter's algorithm: the fragments for faces farthest from the eye are
				// painted first.
				index, _ := slices.BinarySearchFunc(l.zfragments, zfrag, func(e, t zfragment) int {
					return -cmp.Compare(e.z, t.z)
				})
				l.zfragments = slices.Insert(l.zfragments, index, zfrag)
			}
		}
	})

	for _, zf := range l.zfragments {
		layer.RenderOn(canvas, zf.fragment)
	}
}

// The cache has no eviction policy, so a caller that adds and removes many
// shapes from the scene's groups may need to flush it.
func (s *Layer) FlushCache() {
	for k := range s.cache {
		delete(s.cache, k)
	}
}

type ByZ []zfragment

func (a ByZ) Len() int {
	return len(a)
}

func (a ByZ) Swap(i, j int) {
	a[i], a[j] = a[j], a[i]
}

func (a ByZ) Less(i, j int) bool {
	return a[i].z < a[j].z
}
