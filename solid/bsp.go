package solid

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

type BSP struct {
	Plane    *Plane
	Polygons []Polygon
	Front    *BSP
	Back     *BSP
}

// Inverting an empty tree is a no-op: with no plane there is no orientation to
// flip. The CSG operations resolve empty operands algebraically, but
// intermediate results may be empty.
func (n *BSP) Invert() {
	for i := range n.Polygons {
		n.Polygons[i].Flip()
	}
	if n.Plane != nil {
		n.Plane.Flip()
	}
	if n.Front != nil {
		n.Front.Invert()
	}
	if n.Back != nil {
		n.Back.Invert()
	}
	n.Front, n.Back = n.Back, n.Front
}

func (n BSP) ClipPolygons(polygons []Polygon) []Polygon {
	if n.Plane == nil {
		return slices.Clone(polygons)
	}
	var front, back []Polygon
	for _, p := range polygons {
		n.Plane.SplitPolygon(p, &front, &back, &front, &back)
	}
	if n.Front != nil {
		front = n.Front.ClipPolygons(front)
	}
	if n.Back != nil {
		back = n.Back.ClipPolygons(back)
	} else {
		back = nil
	}
	return append(front, back...)
}

func (n *BSP) ClipTo(bsp *BSP) {
	n.Polygons = bsp.ClipPolygons(n.Polygons)
	if n.Front != nil {
		n.Front.ClipTo(bsp)
	}
	if n.Back != nil {
		n.Back.ClipTo(bsp)
	}
}

func (n BSP) AllPolygons() []Polygon {
	polygons := slices.Clone(n.Polygons)
	if n.Front != nil {
		polygons = append(polygons, n.Front.AllPolygons()...)
	}
	if n.Back != nil {
		polygons = append(polygons, n.Back.AllPolygons()...)
	}
	return polygons
}

// On an existing tree, the new polygons are filtered down to the bottom of the
// tree and become new nodes there. Each set of polygons is partitioned on its
// first polygon that spans a plane; no heuristic picks a better split.
func (n *BSP) AddPolygons(polygons []Polygon) {
	if len(polygons) == 0 {
		return
	}
	if n.Plane == nil {
		// A degenerate polygon (collinear or duplicated points) has a NaN normal, so
		// every comparison against it is false. Partitioning on it would put the whole
		// set into this one unsorted node, and later clips against the NaN plane would
		// delete nothing. A set with no polygon that spans a plane is zero-area debris
		// and is dropped.
		pivot := -1
		for i := range polygons {
			if !math.IsNaN(polygons[i].Plane.Normal.X) {
				pivot = i
				break
			}
		}
		if pivot < 0 {
			return
		}
		p := polygons[pivot].Plane
		n.Plane = &p
	}
	var front, back []Polygon
	for _, p := range polygons {
		n.Plane.SplitPolygon(p, &n.Polygons, &n.Polygons, &front, &back)
	}
	if len(front) > 0 {
		if n.Front == nil {
			n.Front = &BSP{}
		}
		n.Front.AddPolygons(front)
	}
	if len(back) > 0 {
		if n.Back == nil {
			n.Back = &BSP{}
		}
		n.Back.AddPolygons(back)
	}
}

func (n *BSP) print(level int, sb *strings.Builder) {
	if n.Plane == nil {
		sb.WriteString(fmt.Sprintf("%*sempty\n", level*2, ""))
		return
	}
	sb.WriteString(fmt.Sprintf("%*s%s:%+v\n", level*2, "", "plane", n.Plane.Normal))
	if n.Front != nil {
		n.Front.print(level+1, sb)
	}
	if n.Back != nil {
		n.Back.print(level+1, sb)
	}
}

func (n *BSP) String() string {
	var sb strings.Builder
	n.print(0, &sb)
	return sb.String()
}
