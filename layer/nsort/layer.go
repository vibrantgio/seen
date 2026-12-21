package nsort

import (
	"github.com/vibrantgio/seen"
	"github.com/vibrantgio/seen/canvas"
	"github.com/vibrantgio/seen/float"
	"github.com/vibrantgio/seen/layer"
	"github.com/vibrantgio/seen/layer/bsort"
	"github.com/vibrantgio/seen/point"
)

type Layer struct {
	scene *seen.Scene
	cache bsort.ShaderCache
	recs  []*record
	stats stats // resolver counters for the last rendered frame
}

var _ layer.Layer = (*Layer)(nil)

// It cuts a polygon only when an actual occlusion cycle is on screen, so a
// scene without interpenetration costs a plain depth sort with zero cuts.
// That suits per-frame dynamic geometry, where the view-independent splitting
// BSP of layer/bsort would rebuild and re-split every frame.
func NewLayerForScene(scene *seen.Scene) layer.Layer {
	return &Layer{
		scene: scene,
		cache: make(bsort.ShaderCache),
	}
}

func (l *Layer) RenderOn(canvas canvas.Canvas) {
	projection := l.scene.Camera.Projection.Mul(l.scene.Camera.View())
	viewport := l.scene.Viewport.Screen

	// nsort re-sorts every frame regardless, so only the cache effect of the
	// shared bsort shader matters here, not its change flags.
	shader := bsort.NewShader(l.cache)
	shader.Shade(l.scene, projection, viewport)

	eye := l.scene.Camera.EyeInWorld()

	// Culling matches bsort: frustum and backfaces against the world-space eye.
	var planes bsort.Planes
	l.scene.Accept(&planes)
	recs := l.recs[:0]
	for idx := range planes {
		pl := planes[idx]
		frag, present := l.cache[pl.Id]
		if !present || !frag.InViewFrustum {
			continue
		}
		if !l.scene.ShowBackfaces && !frag.Face.ShowBackfaces {
			ed := pl.Normal.Dot(eye)
			pd := pl.Normal.Dot(pl.Barycenter)
			if !float.Equal(ed, pd) && ed < pd {
				continue
			}
		}
		r := &record{
			plane:  pl,
			scr:    frag.ScreenSpace.Points,
			fill:   frag.Fill,
			stroke: frag.Stroke,
			opts:   frag.Face.Options,
		}
		r.computeExtents(eye)
		recs = append(recs, r)
	}

	// Pieces go through the same clip and viewport path that the cached
	// whole-face coordinates went through.
	project := func(pts point.Points) (point.Points, bool) {
		clipped := make(point.Points, len(pts))
		if !pts.Clip(projection, -2, clipped) {
			return nil, false
		}
		screen := make(point.Points, len(clipped))
		clipped.MulB(viewport, screen)
		return screen, true
	}

	l.stats = stats{}
	orderRecords(recs, eye, project, func(r *record) {
		layer.RenderOn(canvas, layer.Fragment{
			Points:  r.scr,
			Fill:    r.fill,
			Stroke:  r.stroke,
			Options: r.opts,
		})
	}, &l.stats)
	l.recs = recs[:0]
}
