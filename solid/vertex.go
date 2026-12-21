package solid

// Normal lets convenience functions like Sphere return a smooth vertex normal,
// but no other code uses Normal.
type Vertex struct{ Pos, Normal Vector }

// Polygon.Flip calls it when it flips the orientation of a polygon.
func (v *Vertex) Flip() {
	v.Normal = v.Normal.Negated()
}

func (v Vertex) Interpolate(other Vertex, t float64) Vertex {
	return Vertex{
		Pos:    v.Pos.Lerp(other.Pos, t),
		Normal: v.Normal.Lerp(other.Normal, t),
	}
}
