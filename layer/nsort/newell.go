package nsort

import (
	"math"
	"sort"

	"github.com/vibrantgio/seen/color"
	"github.com/vibrantgio/seen/layer/bsort/bsp"
	"github.com/vibrantgio/seen/point"
)

// Vertices within SideEpsilon of a plane count as lying on it, so
// edge-sharing neighbours pass the plane tests instead of reading as
// conflicts.
const SideEpsilon = bsp.SideEpsilon

// In screen pixels: projections that touch by less than this (shared edges,
// shared vertices) do not count as overlapping area.
const overlapSlackPx = 1e-3

// plane is a bsp.Plane so that bsp.Plane.Split is reusable for cycle cuts.
type record struct {
	plane  bsp.Plane
	scr    point.Points
	fill   *color.Color
	stroke *color.Color
	opts   map[string]string

	minX, maxX, minY, maxY float64 // screen AABB
	nearD, farD            float64 // squared world-space distance to the eye

	movedEpoch int  // last standoff epoch this record was moved-to-front in
	unverified bool // emitted without an occlusion proof (forced or capped)
}

// Tests only: when set, it runs at the top of every resolver iteration to
// assert the loop invariants from outside.
var debugValidate func(list []*record, i, pert int)

// Tests pin these; scenes without interpenetration must keep swaps == splits
// == 0.
type stats struct {
	swaps  int // conflicts resolved by reordering alone
	splits int // polygons cut because a cycle was detected
	forced int // unresolvable (coplanar/degenerate/capped) pairs emitted anyway
	capped bool
}

// Eye distance is measured in world space: along any single eye ray it agrees
// with depth, which is all the extent prune relies on.
func (r *record) computeExtents(eye point.Point) {
	r.minX, r.minY = math.Inf(1), math.Inf(1)
	r.maxX, r.maxY = math.Inf(-1), math.Inf(-1)
	for _, p := range r.scr {
		r.minX, r.maxX = math.Min(r.minX, p.X), math.Max(r.maxX, p.X)
		r.minY, r.maxY = math.Min(r.minY, p.Y), math.Max(r.maxY, p.Y)
	}
	r.nearD, r.farD = math.Inf(1), math.Inf(-1)
	for _, p := range r.plane.Points {
		d := p.Minus(eye)
		dd := d.Dot(d)
		r.nearD, r.farD = math.Min(r.nearD, dd), math.Max(r.farD, dd)
	}
}

// Polygons are emitted farthest-first (Newell-Newell-Sancha); a polygon may be
// emitted once it provably occludes no other unemitted polygon from the
// current eye. Only a genuine occlusion cycle forces a polygon to be cut.
// project reports false when a polygon leaves the view frustum: such pieces
// are dropped, matching how whole faces are culled. The recs slice is
// reordered and grown in place.
//
// Invariants of the working list list[i:]:
//   - the first pert entries ([i, i+pert)) are the "perturbed prefix":
//     records moved to the front by conflict resolution, in no particular
//     depth order; the scan always tests all of them;
//   - the rest ([i+pert, len)) is the sorted suffix, descending by farD: the
//     scan may stop at the first suffix entry wholly nearer than the
//     candidate, because everything after it is nearer still.
//
// Split pieces are inserted into the sorted suffix at their depth position,
// so the suffix invariant survives cuts. Emitting advances i past a prefix
// entry first whenever pert > 0, because moved records sit at the front.
//
// Termination: between two emits, every move marks a record that was not yet
// marked in the current standoff epoch (marked conflicts split instead of
// moving), so moves per standoff are bounded by the list length; splits are
// bounded by maxSplits; emits strictly shrink the working set. The ops guard
// is a backstop: if it ever fires, the remaining records are emitted in
// their current, approximate order rather than looping.
func orderRecords(recs []*record, eye point.Point, project func(point.Points) (point.Points, bool), emit func(*record), st *stats) {
	sort.Slice(recs, func(i, j int) bool { return recs[i].farD > recs[j].farD })

	list := recs
	maxSplits := 4 * len(list)
	maxOps := 64*len(list) + 1024
	ops := 0

	epoch := 1
	pert := 0 // size of the perturbed prefix at [i, i+pert)

	i := 0
	for i < len(list) {
		if debugValidate != nil {
			debugValidate(list, i, pert)
		}
		if ops++; ops > maxOps {
			st.capped = true
			break
		}
		P := list[i]

		conflictAt := -1
		for j := i + 1; j < len(list); j++ {
			Q := list[j]
			if j >= i+pert && Q.farD <= P.nearD {
				// Sorted suffix and Q is wholly nearer than P: P cannot
				// occlude Q nor anything after it.
				break
			}
			if occludes(P, Q, eye) {
				conflictAt = j
				break
			}
		}

		if conflictAt < 0 {
			emit(P)
			i++
			if pert > 0 {
				pert--
			}
			epoch++ // progress: previous standoff's marks expire
			continue
		}

		Q := list[conflictAt]
		if Q.movedEpoch != epoch {
			Q.movedEpoch = epoch
			copy(list[i+1:conflictAt+1], list[i:conflictAt])
			list[i] = Q
			if conflictAt >= i+pert {
				pert++ // Q left the sorted suffix
			}
			st.swaps++
			continue
		}

		// Q was already moved in this standoff: P and Q occlude each other in turn,
		// a cycle that no linear order satisfies. After a cut by the other's plane,
		// each piece lies wholly on one side and orders cleanly.
		if st.splits < maxSplits {
			if !P.plane.NoSplit {
				if front, back, ok := Q.plane.Split(P.plane); ok {
					list, pert = replaceWithPieces(list, i, i, pert, P, front, back, eye, project)
					st.splits++
					continue
				}
			}
			if !Q.plane.NoSplit {
				if front, back, ok := P.plane.Split(Q.plane); ok {
					list, pert = replaceWithPieces(list, conflictAt, i, pert, Q, front, back, eye, project)
					st.splits++
					continue
				}
			}
		}

		// No cut is possible (coplanar within epsilon, NoSplit text faces, or the
		// split cap). The scan stopped at its first conflict, so the candidate may
		// occlude more than one later polygon: it is emitted without any proof.
		st.forced++
		P.unverified = true
		emit(P)
		i++
		if pert > 0 {
			pert--
		}
		epoch++
	}

	for ; i < len(list); i++ {
		list[i].unverified = true
		emit(list[i])
	}
}

// True means that painting P before Q could be wrong. Any passing Newell test
// proves that P occludes no part of Q; the tests run cheapest first.
func occludes(P, Q *record, eye point.Point) bool {
	// Q wholly nearer than P: along any shared eye ray P's hit is at least
	// P.nearD out and Q's at most Q.farD, so P is never strictly in front. The
	// scan's sorted-suffix cutoff is this same proof; the test here keeps the
	// check complete for perturbed-prefix pairs too.
	if Q.farD <= P.nearD {
		return false
	}
	// Screen bounding boxes disjoint: no shared pixel at all.
	if P.maxX <= Q.minX || Q.maxX <= P.minX || P.maxY <= Q.minY || Q.maxY <= P.minY {
		return false
	}
	// P wholly on the far side of Q's plane: along any shared ray Q's
	// surface comes first, so P cannot be in front of Q anywhere.
	if wholeSideOpposite(P.plane.Points, Q.plane, eye) {
		return false
	}
	// Q wholly on the eye's side of P's plane: Q is in front of P's plane
	// everywhere, so P cannot poke in front of Q.
	if wholeSideSame(Q.plane.Points, P.plane, eye) {
		return false
	}
	return polyOverlap(P.scr, Q.scr)
}

// On-plane within SideEpsilon counts as compatible. It is false when the eye
// is on the plane: the test is then inconclusive.
func wholeSideOpposite(pts point.Points, plane bsp.Plane, eye point.Point) bool {
	d := plane.Normal.Dot(plane.Barycenter)
	eyeDist := plane.Normal.Dot(eye) - d
	if math.Abs(eyeDist) <= SideEpsilon {
		return false
	}
	for _, p := range pts {
		dist := plane.Normal.Dot(p) - d
		if math.Abs(dist) <= SideEpsilon {
			continue
		}
		if (dist > 0) == (eyeDist > 0) {
			return false
		}
	}
	return true
}

// On-plane within SideEpsilon counts as compatible.
func wholeSideSame(pts point.Points, plane bsp.Plane, eye point.Point) bool {
	d := plane.Normal.Dot(plane.Barycenter)
	eyeDist := plane.Normal.Dot(eye) - d
	if math.Abs(eyeDist) <= SideEpsilon {
		return false
	}
	for _, p := range pts {
		dist := plane.Normal.Dot(p) - d
		if math.Abs(dist) <= SideEpsilon {
			continue
		}
		if (dist > 0) != (eyeDist > 0) {
			return false
		}
	}
	return true
}

// A separating axis among the edge normals proves that the polygons are
// disjoint (valid for any point sets); absence of one reports overlap, which
// is exact for convex polygons and errs conservative for concave ones.
// Touching by no more than overlapSlackPx (shared edges and vertices) counts
// as disjoint.
func polyOverlap(a, b point.Points) bool {
	if len(a) < 3 || len(b) < 3 {
		return false
	}
	project := func(pts point.Points, nx, ny float64) (min, max float64) {
		min, max = math.Inf(1), math.Inf(-1)
		for _, p := range pts {
			d := nx*p.X + ny*p.Y
			min, max = math.Min(min, d), math.Max(max, d)
		}
		return min, max
	}
	axesOf := func(pts point.Points) bool { // true when a separating axis exists
		for i := range pts {
			j := (i + 1) % len(pts)
			nx, ny := -(pts[j].Y - pts[i].Y), pts[j].X-pts[i].X
			// A degenerate edge spans no axis; skipping it is mandatory —
			// its zero-length projections would fake a separation.
			if nx*nx+ny*ny < 1e-12 {
				continue
			}
			// Normalise so the slack is in screen units regardless of edge length.
			il := 1 / math.Hypot(nx, ny)
			nx, ny = nx*il, ny*il
			minA, maxA := project(a, nx, ny)
			minB, maxB := project(b, nx, ny)
			if maxA-minB <= overlapSlackPx || maxB-minA <= overlapSlackPx {
				return true
			}
		}
		return false
	}
	return !axesOf(a) && !axesOf(b)
}

// Pieces inherit the parent's fill, stroke and options because they shade
// from the same face. They go into the sorted suffix at their depth position
// so that the suffix invariant survives, and a piece that leaves the frustum
// is dropped. It returns the updated list and prefix size.
func replaceWithPieces(list []*record, at, i, pert int, parent *record, front, back bsp.Plane, eye point.Point, project func(point.Points) (point.Points, bool)) ([]*record, int) {
	// The parent sits in the perturbed prefix whenever it is marked or is the
	// candidate during a standoff; positionally that is exactly at < i+pert.
	if at < i+pert {
		pert--
	}
	list = append(list[:at], list[at+1:]...)

	for _, piece := range []bsp.Plane{front, back} {
		scr, ok := project(piece.Points)
		if !ok {
			continue
		}
		r := &record{
			plane:  piece,
			scr:    scr,
			fill:   parent.fill,
			stroke: parent.stroke,
			opts:   parent.opts,
		}
		r.computeExtents(eye)
		lo := i + pert
		pos := lo + sort.Search(len(list)-lo, func(k int) bool { return list[lo+k].farD <= r.farD })
		list = append(list, nil)
		copy(list[pos+1:], list[pos:])
		list[pos] = r
	}
	return list, pert
}
