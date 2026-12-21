package solid

// The vertices must be coplanar and form a convex loop.
type Polygon struct {
	Vertices []Vertex
	Plane    Plane
}

func PolygonFromVertices(vertices ...Vertex) Polygon {
	return Polygon{
		Vertices: vertices,
		Plane:    PlaneFromPoints(vertices[0].Pos, vertices[1].Pos, vertices[2].Pos),
	}
}

func (p *Polygon) Flip() {
	for i, j := 0, len(p.Vertices)-1; i < j; i, j = i+1, j-1 {
		p.Vertices[i], p.Vertices[j] = p.Vertices[j], p.Vertices[i]
	}
	for i := range p.Vertices {
		p.Vertices[i].Flip()
	}
	p.Plane.Flip()
}
