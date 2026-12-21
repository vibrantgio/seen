package light

// The Point field determines the location of the light; the light's
// transformation can move it too.
func PointLight() Light {
	return Of(PointKind)
}
