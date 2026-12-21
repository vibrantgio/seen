// The model is the Stanford bunny from bunny-low.obj. This command is a Go port
// of the original seen.js multipleangles demo (see main.coffee).
package main

import (
	"bytes"
	_ "embed"
	"math"
	"math/rand"
	"os"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/seen"
	"github.com/vibrantgio/seen/color"
	"github.com/vibrantgio/seen/context/gio"
	"github.com/vibrantgio/seen/drag"
	"github.com/vibrantgio/seen/face"
	"github.com/vibrantgio/seen/layer"
	"github.com/vibrantgio/seen/layer/nsort"
	"github.com/vibrantgio/seen/light"
	"github.com/vibrantgio/seen/obj"
	"github.com/vibrantgio/seen/point"
	"github.com/vibrantgio/seen/quaternion"
	"github.com/vibrantgio/seen/shape"
)

//go:embed bunny-low.obj
var bunnyObj []byte

func main() {
	go MultipleAngles()
	app.Main()
}

func MultipleAngles() {
	window := new(app.Window)
	window.Option(
		app.Title("Seen - Same Scene, Multiple Angles"),
		app.Size(600, 450))

	bunny := Bunny()
	model := seen.NewGroupWithLights(light.DefaultLights()...)
	model.Add(bunny)

	scenes := make([]*seen.Scene, 5)
	layers := make([]layer.Layer, len(scenes))
	for i := range scenes {
		scenes[i] = seen.NewScene()
		scenes[i].Group = model
		layers[i] = nsort.NewLayerForScene(scenes[i])
	}

	scenes[0].Camera.SetScale(2, 2, 2)
	scenes[2].Camera.RotX(math.Pi / 2)
	scenes[3].Camera.RotX(-math.Pi / 2)
	scenes[4].Camera.RotY(-math.Pi / 2)

	context := gio.NewContext(window, layers...)

	context.Drag(drag.Inertia(true)).On(func(e drag.Event) {
		rotation := quaternion.RotY(e.Dx / 150).RotX(e.Dy / 150)
		bunny.SetRotation(rotation.Mul(bunny.Rotation()))
		context.Render()
	})

	widget := gio.Widget(context, func(w, h unit.Dp) {
		mini := float64(w) / 4
		for i, scene := range scenes {
			ox, oy, vw, vh := 0.0, 0.0, float64(w), float64(h)-mini
			if i > 0 {
				ox, oy, vw, vh = float64(i-1)*mini, float64(h)-mini, mini, mini
			}
			// The eye moves over the world origin so every camera looks
			// at the shared model while the pixels stay in the offset
			// region.
			scene.FitCenter(ox, oy, vw, vh)
			scene.Camera.Eye = point.Pt(0, 0, vh)
		}
	})

	ops := new(op.Ops)
	for {
		switch e := window.Event().(type) {
		case app.DestroyEvent:
			os.Exit(0)
		case app.FrameEvent:
			gtx := app.NewContext(ops, e)
			widget(gtx)
			e.Frame(ops)
		}
	}
}

// The model is posed and colored like the original demo.
func Bunny() *seen.Group {
	var faces face.Faces
	for pts := range obj.Parse(bytes.NewReader(bunnyObj)) {
		points := make(point.Points, 0, len(pts))
		for _, p := range pts {
			points = append(points, point.Pt(p[0], p[1], p[2]))
		}
		faces = append(faces, face.FaceWith(points))
	}
	faces.SetShowBackfaces(true) // the coffee loads the obj with cullBackfaces=false
	faces.SetColorFrom(&hueWalk{rng: rand.New(rand.NewSource(6)), hue: 0.35, step: 0.02})

	// The scale and translation apply before the rotations, an order
	// Transform's T*R*S cannot express in one node.
	node := shape.NewShapeWithFaces("bunny", faces)
	node.SetScale(8, 8, 8)
	node.SetTranslation(0, -30, 0)

	group := seen.NewGroup(node)
	group.RotX(math.Pi / 4)
	group.RotY(-math.Pi / 4)
	group.RotZ(-math.Pi / 4)
	return group
}

// This mirrors seen.Colors.randomSurfaces2,
// from a fixed seed so that every run
// gives the same coloring, and with a smaller step than the original so 400
// faces of bunny stay within one family of hues.
type hueWalk struct {
	rng  *rand.Rand
	hue  float64
	step float64
}

var _ color.Source = (*hueWalk)(nil)

func (walk *hueWalk) Read() color.Color {
	walk.hue += (walk.rng.Float64() - 0.5) * walk.step
	switch {
	case walk.hue < 0:
		walk.hue++
	case walk.hue > 1:
		walk.hue--
	}
	return color.ColorHSL(walk.hue, 0.5, 0.4, 1)
}
