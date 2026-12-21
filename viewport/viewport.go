package viewport

import "github.com/vibrantgio/seen/matrix"

// Screen is applied after projection and the perspective divide.
// Scene.FitCenter and Scene.FitOrigin configure Screen together with the
// camera's Eye and Norm so the scene fills the view.
type Viewport struct{ Screen matrix.Matrix }

// It pairs with camera.Default, which supplies the matching eye at (0, 0, 1).
var Default = Viewport{Screen: matrix.Translate(0, 0, 1).Scale(1, -1, 1)}
