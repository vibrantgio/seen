package face

import "github.com/vibrantgio/seen/point"

type Facets []Facet

// A facet is a list of indexes into the list of points. A point referenced in
// multiple facets is inserted into multiple faces, so it is transformed
// multiple times instead of only once.
func (facets Facets) FacesWith(points point.Points) (faces Faces) {
	faces = make(Faces, len(facets))
	for i, facet := range facets {
		face := &faces[i]
		face.Id = UniqueId()
		face.Options = make(map[string]string)
		for _, j := range facet {
			face.Points = append(face.Points, points[j])
		}
	}
	return
}
