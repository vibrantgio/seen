package layer

import "github.com/vibrantgio/seen/canvas"

type Layer interface {
	RenderOn(canvas.Canvas)
}
