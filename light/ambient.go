package light

// A transformation of the light has no effect.
func AmbientLight() Light {
	return Of(AmbientKind)
}
