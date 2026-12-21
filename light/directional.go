package light

// Only the Normal field determines the direction of the light; the light's
// transformation applies to it too.
func DirectionalLight() Light {
	return Of(DirectionalKind)
}
