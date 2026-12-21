package shader

import (
	"github.com/vibrantgio/seen/color"
	"github.com/vibrantgio/seen/light"
	"github.com/vibrantgio/seen/point"
)

type Material struct {
	Color color.Color

	Metallic bool

	SpecularColor color.Color

	// A low exponent creates a low-intensity, diffuse specular shine. A high
	// exponent creates an intense, point-like specular shine.
	SpecularExponent float64

	// A non-nil Shader overrides the shader used for this material.
	Shader Shader
}

// The source can be another Material, a Color, or a string with a hex color.
func NewMaterialWith(source any) (m *Material, err error) {
	err = nil
	switch s := source.(type) {
	case Material:
		m = &s
	case *Material:
		mc := *s
		m = &mc
	case color.Color:
		m = &Material{
			Color:            s,
			SpecularColor:    color.White,
			SpecularExponent: 15.0,
		}
	case string:
		c, err := color.ColorWithString(s)
		if err == nil {
			m = &Material{
				Color:            c,
				SpecularColor:    color.White,
				SpecularExponent: 15.0,
			}
		}
	default:
		m = &Material{
			Color:            color.Grey,
			SpecularColor:    color.White,
			SpecularExponent: 15.0,
		}
	}
	return
}

func (material *Material) Shade(shader Shader, lights []light.ShaderData, barycenter, normal point.Point) color.Color {
	if material.Shader != nil {
		shader = material.Shader
	}
	fill := shader.Shade(lights, material, barycenter, normal)
	fill.A = material.Color.A
	return fill
}
