package solid

import (
	"math"
	"slices"
)

type CSG []Polygon

// Neither this solid nor the other solid is modified.
func (s CSG) Union(other CSG) CSG {
	// An empty BSP tree cannot represent the difference between "empty solid" and
	// "universe", so inverting one inside the boolean pipeline is meaningless and
	// dereferences a nil root plane. Emptiness is judged after dropping degenerate
	// polygons, because a solid of zero-area debris is empty too.
	sp, op := s.cloneSpanning(), other.cloneSpanning()
	if len(sp) == 0 {
		return op
	}
	if len(op) == 0 {
		return sp
	}
	a, b := &BSP{}, &BSP{}
	a.AddPolygons(sp)
	b.AddPolygons(op)
	a.ClipTo(b)
	b.ClipTo(a)
	b.Invert()
	b.ClipTo(a)
	b.Invert()
	a.AddPolygons(b.AllPolygons())
	return CSG(a.AllPolygons())
}

// Neither this solid nor the other solid is modified.
func (s CSG) Subtract(other CSG) CSG {
	// See Union for why empty operands must not enter the BSP pipeline.
	sp, op := s.cloneSpanning(), other.cloneSpanning()
	if len(sp) == 0 {
		return CSG{}
	}
	if len(op) == 0 {
		return sp
	}
	a, b := &BSP{}, &BSP{}
	a.AddPolygons(sp)
	b.AddPolygons(op)
	a.Invert()
	a.ClipTo(b)
	b.ClipTo(a)
	b.Invert()
	b.ClipTo(a)
	b.Invert()
	a.AddPolygons(b.AllPolygons())
	a.Invert()
	return CSG(a.AllPolygons())
}

// Neither this solid nor the other solid is modified.
func (s CSG) Intersect(other CSG) CSG {
	// See Union for why empty operands must not enter the BSP pipeline.
	sp, op := s.cloneSpanning(), other.cloneSpanning()
	if len(sp) == 0 || len(op) == 0 {
		return CSG{}
	}
	a, b := &BSP{}, &BSP{}
	a.AddPolygons(sp)
	b.AddPolygons(op)
	a.Invert()
	b.ClipTo(a)
	b.Invert()
	a.ClipTo(b)
	b.ClipTo(a)
	a.AddPolygons(b.AllPolygons())
	a.Invert()
	return CSG(a.AllPolygons())
}

// This solid is not modified.
func (s CSG) Inverse() CSG {
	polygons := s.Clone()
	for i := range polygons {
		polygons[i].Flip()
	}
	return CSG(polygons)
}

// The clone is deep.
func (p CSG) Clone() CSG {
	p = slices.Clone(p)
	for i := range p {
		p[i].Vertices = slices.Clone(p[i].Vertices)
	}
	return p
}

// Degenerate polygons (collinear or duplicated points, with a NaN plane normal)
// have zero area, so removing them never changes the solid. In the boolean
// pipeline, a NaN partition plane would collapse whole polygon sets into one
// unsorted node and make later clips keep everything.
func (p CSG) cloneSpanning() CSG {
	out := make(CSG, 0, len(p))
	for _, poly := range p {
		if math.IsNaN(poly.Plane.Normal.X) {
			continue
		}
		poly.Vertices = slices.Clone(poly.Vertices)
		out = append(out, poly)
	}
	return out
}
