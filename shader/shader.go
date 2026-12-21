package shader

import (
	"github.com/vibrantgio/seen/color"
	"github.com/vibrantgio/seen/light"
	"github.com/vibrantgio/seen/point"
)

type Shader func(lights []light.ShaderData, material *Material, barycenter, normal point.Point) color.Color

func (shade Shader) Shade(lights []light.ShaderData, material *Material, barycenter, normal point.Point) color.Color {
	return shade(lights, material, barycenter, normal)
}

var Default Shader = Phong
