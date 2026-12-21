package seen

import (
	"slices"

	"github.com/vibrantgio/seen/light"
	"github.com/vibrantgio/seen/matrix"
	"github.com/vibrantgio/seen/transform"
)

type Group struct {
	transform.Transform
	Lights   []Light
	Children []Node
}

var _ Node = (*Group)(nil)

func NewGroup(children ...Node) *Group {
	return &Group{Transform: transform.Default, Children: children}
}

func NewGroupWithLights(lights ...*light.Light) *Group {
	g := &Group{Transform: transform.Default}
	for light := range slices.Values(lights) {
		g.Lights = append(g.Lights, light)
	}
	return g
}

func (m *Group) Kind() string {
	return "group"
}

func (m *Group) AddLights(lights ...Light) {
	m.Lights = append(m.Lights, lights...)
}

func (m *Group) Add(children ...Node) {
	m.Children = append(m.Children, children...)
}

type ObjectFunc func(object Object, lights []light.ShaderData, model matrix.Matrix)

// The model matrix that the callback gets transforms the points of the node
// into the global World space.
func (m *Group) EachRenderable(cb ObjectFunc) {
	m.eachRenderable(cb, nil, m.Matrix())
}

func (m *Group) eachRenderable(cb ObjectFunc, lsd []light.ShaderData, model matrix.Matrix) {
	for _, light := range m.Lights {
		if light.IsEnabled() {
			lsd = append(lsd, light.ShaderData(model.Mul(light.Matrix())))
		}
	}
	for _, c := range m.Children {
		switch child := c.(type) {
		case Object:
			cb(child, lsd, model.Mul(child.Matrix()))
		case *Group:
			child.eachRenderable(cb, lsd, model.Mul(child.Matrix()))
		default:
		}
	}
}

func (m *Group) Accept(v Visitor) {
	v.VisitGroup(m)
}
