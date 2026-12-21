package seen

import (
	"github.com/vibrantgio/seen/camera"
	"github.com/vibrantgio/seen/light"
	"github.com/vibrantgio/seen/matrix"
	"github.com/vibrantgio/seen/point"
	"github.com/vibrantgio/seen/shader"
	"github.com/vibrantgio/seen/viewport"
)

type Scene struct {
	Group *Group

	Camera camera.Camera

	// The default maps to a space from (0,0,0) to (1,1,1). To map to pixels,
	// configure the scene with FitCenter or FitOrigin, using the width and
	// height of the view.
	Viewport viewport.Viewport

	Shader shader.Shader

	// Turning this on can slow down a scene's rendering by a factor of 2. A face
	// can also turn on backface showing for itself only.
	ShowBackfaces bool

	// When false, the render faces are cached in a map keyed by the face's
	// unique id. The cache has no eviction policy.
	Regenerate bool
}

func NewScene() *Scene {
	return &Scene{
		Group:    NewGroup(),
		Camera:   camera.Default,
		Viewport: viewport.Default,
		Shader:   shader.Default,
	}
}

func NewDefaultScene() *Scene {
	return &Scene{
		Group:    NewGroupWithLights(light.DefaultLights()...),
		Camera:   camera.Default,
		Viewport: viewport.Default,
		Shader:   shader.Default,
	}
}

func (scene *Scene) Accept(handler Handler) {
	scene.Group.Accept(NewVisitor(handler))
}

// Without dist, the projection's scale and camera distance follow the
// view's width and height, so the scene fills the view and rescales as the
// view is resized. With dist, they use that fixed reference distance, and
// width and height only position the centre: one world unit projects to a
// constant number of pixels at any view size. Only the first dist value is
// used.
//
// Camera.Transform and Camera.Projection are left untouched.
func (s *Scene) FitCenter(x, y, w, h float64, dist ...float64) {
	projW, projH, projD := fitReference(w, h, dist)
	s.Camera.Eye = point.Pt(x, y, projD)
	s.Camera.Norm = matrix.Scale(1/projW, 1/projH, 1/projD)
	// The centring Translate always uses the real width and height, never the
	// reference.
	s.Viewport.Screen = matrix.Translate(x+w/2, y+h/2, projD).Scale(projW, -projH, projD)
}

// Without dist, the projection follows the view's width and height. With
// dist, the scale and camera distance use that fixed reference, so
// on-screen size stays constant as the view is resized, and width and height
// only place the origin. Only the first dist value is used.
//
// Camera.Transform and Camera.Projection are left untouched.
func (s *Scene) FitOrigin(x, y, w, h float64, dist ...float64) {
	projW, projH, projD := fitReference(w, h, dist)
	s.Camera.Eye = point.Pt(x, y, projD)
	s.Camera.Norm = matrix.Scale(1/projW, 1/projH, 1/projD)
	s.Viewport.Screen = matrix.Translate(x, y, projD).Scale(projW, -projH, projD)
}

func fitReference(w, h float64, dist []float64) (projW, projH, projD float64) {
	if len(dist) > 0 {
		return dist[0], dist[0], dist[0]
	}
	return w, h, h
}
