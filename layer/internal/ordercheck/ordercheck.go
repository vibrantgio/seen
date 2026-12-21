package ordercheck

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/vibrantgio/seen"
	"github.com/vibrantgio/seen/camera"
	"github.com/vibrantgio/seen/context/svg"
	"github.com/vibrantgio/seen/face"
	"github.com/vibrantgio/seen/layer"
	"github.com/vibrantgio/seen/point"
	"github.com/vibrantgio/seen/shader"
	"github.com/vibrantgio/seen/shape"
	"github.com/vibrantgio/seen/viewport"
)

const (
	viewSize = 500.0
)

// The fill's channels are restricted to 00/FF so that Color.Hex() round-trips
// exactly: the fill identifies which face was painted.
type faceSpec struct {
	name  string
	hex   string
	world []point.Point
}

// It must configure the camera and viewport exactly as renderScene configures
// the rendered scenes.
func fitView() (camera.Camera, viewport.Viewport) {
	s := seen.NewScene() // Camera is camera.Default
	s.FitCenter(0, 0, viewSize, viewSize)
	return s.Camera, s.Viewport
}

// It must map a world point exactly as the renderers do: projection -> clip
// (reject when clip-space z <= -2) -> perspective divide -> screen mapping.
func projectPoint(p point.Point) (sx, sy float64, ok bool) {
	cam, vp := fitView()
	proj := cam.Projection.Mul(cam.View())
	x, y, z, w := proj.Transform(p.X, p.Y, p.Z, 1.0)
	if z <= -2 {
		return 0, 0, false
	}
	rx, ry, _ := vp.Screen.Transform3(x/w, y/w, z/w)
	return rx, ry, true
}

// It must recover the eye that the renderers use for back-to-front order,
// with the same degenerate-view fallback that the renderers keep.
func eyePoint() point.Point {
	cam, _ := fitView()
	return cam.EyeInWorld()
}

func projectPoly(world []point.Point) [][2]float64 {
	out := make([][2]float64, len(world))
	for i, p := range world {
		sx, sy, ok := projectPoint(p)
		if !ok {
			panic("harness: face point clipped; choose geometry inside the frustum")
		}
		out[i] = [2]float64{sx, sy}
	}
	return out
}

// It uses the winding convention of point.Points.Normal: cross(p1-p0,
// p_last-p0). d is the offset with n.x == d.
func planeNormalD(pts []point.Point) (n point.Point, d float64) {
	p0, p1, pl := pts[0], pts[1], pts[len(pts)-1]
	n = p1.Minus(p0).Cross(pl.Minus(p0)).Normalize()
	d = n.Dot(p0)
	return
}

func rayPlaneT(E, dir, n point.Point, d float64) (t float64, ok bool) {
	denom := n.Dot(dir)
	if math.Abs(denom) < 1e-12 {
		return 0, false
	}
	return (d - n.Dot(E)) / denom, true
}

// Sample points are chosen well away from edges and vertices.
func pointInPoly(px, py float64, poly [][2]float64) bool {
	inside := false
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		xi, yi := poly[i][0], poly[i][1]
		xj, yj := poly[j][0], poly[j][1]
		if (yi > py) != (yj > py) {
			xint := (xj-xi)*(py-yi)/(yj-yi) + xi
			if px < xint {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

// sampleWorld must lie on one of the faces. covering counts the faces that
// cover the sample's screen projection, as a harness sanity figure. The ray
// direction is the exact eye->sampleWorld direction, so no screen
// unprojection is needed.
func expectedFace(sampleWorld point.Point, faces []faceSpec) (name string, covering int) {
	E := eyePoint()
	sx, sy, ok := projectPoint(sampleWorld)
	if !ok {
		return "", 0
	}
	dir := sampleWorld.Minus(E)
	bestT := math.Inf(1)
	for _, f := range faces {
		if !pointInPoly(sx, sy, projectPoly(f.world)) {
			continue
		}
		covering++
		n, d := planeNormalD(f.world)
		t, okp := rayPlaneT(E, dir, n, d)
		if okp && t > 0 && t < bestT {
			bestT = t
			name = f.name
		}
	}
	return name, covering
}

// Every face gets a flat fill so it is always emitted; ShowBackfaces is on so
// backface culling never drops a face. The Flat shader ignores lights, so the
// emitted fill color equals the face's material color exactly.
func renderScene(t *testing.T, id string, faces []faceSpec, layerFor func(*seen.Scene) layer.Layer) *svg.SVG {
	t.Helper()

	scene := seen.NewScene()
	scene.Shader = shader.Flat
	scene.ShowBackfaces = true
	scene.Camera = camera.Default // the identity camera isolates the ordering from the eye position
	scene.FitCenter(0, 0, viewSize, viewSize)

	for _, fs := range faces {
		pts := make(point.Points, len(fs.world))
		copy(pts, fs.world)
		f := face.FaceWith(pts)
		if err := f.SetFill(fs.hex); err != nil {
			t.Fatalf("harness: SetFill(%q): %v", fs.hex, err)
		}
		obj := shape.NewShapeWithFaces(fs.name, face.Faces{f})
		scene.Group.Add(obj)
	}

	doc, err := svg.NewSVG(id, int(viewSize), int(viewSize))
	if err != nil {
		t.Fatalf("harness: NewSVG: %v", err)
	}
	ctx := svg.NewContext(doc.GetElementById(id), layerFor(scene))
	if ctx == nil {
		t.Fatalf("harness: nil svg render context")
	}
	ctx.Render()
	return doc
}

// fill is lowercased "#rrggbb". Slice order == document order == paint order.
type paintedPath struct {
	fill string
	poly [][2]float64
}

// Walking the ordered DOM tree, rather than regexing the serialized string,
// whose attribute order is map-random, keeps paint order exact.
func parsePaths(t *testing.T, doc *svg.SVG) []paintedPath {
	t.Helper()
	var out []paintedPath
	var visit func(e *svg.Element)
	visit = func(e *svg.Element) {
		if e == nil {
			return
		}
		if strings.EqualFold(e.Tag, "path") {
			style, _ := e.Attribute("style")
			if strings.Contains(style, "display: none") {
				return // hidden leftover from canvas.Cleanup, not painted
			}
			d, hasD := e.Attribute("d")
			if !hasD {
				return
			}
			out = append(out, paintedPath{
				fill: fillFromStyle(style),
				poly: parsePathD(t, d),
			})
			return
		}
		for _, c := range e.ChildNodes {
			visit(c)
		}
	}
	visit(doc.Element)
	return out
}

func fillFromStyle(style string) string {
	for _, part := range strings.Split(style, ";") {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) == 2 && strings.TrimSpace(kv[0]) == "fill" {
			return strings.ToLower(strings.TrimSpace(kv[1]))
		}
	}
	return ""
}

// d has the format that context/svg/path.go emits: "M{x} {y}L{x} {y}...",
// with precision 3 and no explicit Z, so the polygon is implicitly closed.
func parsePathD(t *testing.T, d string) [][2]float64 {
	t.Helper()
	flat := strings.NewReplacer("M", " ", "L", " ", "Z", " ", "z", " ").Replace(d)
	fields := strings.Fields(flat)
	var nums []float64
	for _, f := range fields {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			t.Fatalf("harness: cannot parse path coordinate %q in d=%q", f, d)
		}
		nums = append(nums, v)
	}
	if len(nums)%2 != 0 {
		t.Fatalf("harness: odd number of path coordinates in d=%q", d)
	}
	poly := make([][2]float64, 0, len(nums)/2)
	for i := 0; i+1 < len(nums); i += 2 {
		poly = append(poly, [2]float64{nums[i], nums[i+1]})
	}
	return poly
}

func gotFace(paths []paintedPath, sx, sy float64) (fill string, covered bool) {
	for _, p := range paths {
		if pointInPoly(sx, sy, p.poly) {
			fill = p.fill
			covered = true
		}
	}
	return
}

func colorToName(faces []faceSpec) map[string]string {
	m := make(map[string]string, len(faces))
	for _, f := range faces {
		m[strings.ToLower(f.hex)] = f.name
	}
	return m
}

// Quad A slopes z=+x and quad B z=-x; each straddles the other's plane, so no
// single whole-polygon paint order is right on both sides of x==0.
func crossFaces() []faceSpec {
	const w, h = 120.0, 120.0
	A := []point.Point{point.Pt(-w, -h, -w), point.Pt(w, -h, w), point.Pt(w, h, w), point.Pt(-w, h, -w)}
	B := []point.Point{point.Pt(-w, -h, w), point.Pt(w, -h, -w), point.Pt(w, h, -w), point.Pt(-w, h, w)}
	return []faceSpec{
		{name: "A", hex: "#FF0000", world: A},
		{name: "B", hex: "#00FF00", world: B},
	}
}

// Each bar's world z ramps from -60 at its start vertex to +60 at its end
// vertex, and the eye is at +z, so the ending bar is in front at each corner.
// The three corner overlaps form a non-transitive occlusion cycle: no linear
// paint order can satisfy all three corners.
func cycleFaces() []faceSpec {
	V0 := point.Pt(120, 0, 0)
	V1 := point.Pt(-60, 103.9, 0)
	V2 := point.Pt(-60, -103.9, 0)
	const halfW, over, zLow, zHigh = 18.0, 35.0, -60.0, 60.0

	bar := func(a, b point.Point) []point.Point {
		dx, dy := b.X-a.X, b.Y-a.Y
		L := math.Hypot(dx, dy)
		ux, uy := dx/L, dy/L
		px, py := -uy, ux
		sx, sy := a.X-ux*over, a.Y-uy*over
		ex, ey := b.X+ux*over, b.Y+uy*over
		zr := (zHigh - zLow) / L
		zs := zLow - zr*over
		ze := zHigh + zr*over
		return []point.Point{
			point.Pt(sx+px*halfW, sy+py*halfW, zs),
			point.Pt(ex+px*halfW, ey+py*halfW, ze),
			point.Pt(ex-px*halfW, ey-py*halfW, ze),
			point.Pt(sx-px*halfW, sy-py*halfW, zs),
		}
	}
	return []faceSpec{
		{name: "0", hex: "#FF0000", world: bar(V0, V1)},
		{name: "1", hex: "#00FF00", world: bar(V1, V2)},
		{name: "2", hex: "#0000FF", world: bar(V2, V0)},
	}
}

// The screen projections are disjoint, so paint order is irrelevant: the
// scene guards the harness against false positives.
func controlFaces() []faceSpec {
	L := []point.Point{point.Pt(-200, -50, 0), point.Pt(-100, -50, 0), point.Pt(-100, 50, 0), point.Pt(-200, 50, 0)}
	R := []point.Point{point.Pt(100, -50, 80), point.Pt(200, -50, 80), point.Pt(200, 50, 80), point.Pt(100, 50, 80)}
	return []faceSpec{
		{name: "L", hex: "#FF0000", world: L},
		{name: "R", hex: "#00FF00", world: R},
	}
}

type sample struct {
	label  string
	world  point.Point // a world point on the intended-visible face
	expect string
}

// tag distinguishes the layer under test in SVG document ids and failure
// output.
func Run(t *testing.T, tag string, layerFor func(*seen.Scene) layer.Layer) {
	cases := []struct {
		scene   string
		faces   []faceSpec
		samples []sample
	}{
		{
			scene: "cross",
			faces: crossFaces(),
			samples: []sample{
				// +x side: quad A (z=+x) is nearer.
				{label: "+x side", world: point.Pt(60, 0, 60), expect: "A"},
				// -x side: quad B (z=-x) is nearer.
				{label: "-x side", world: point.Pt(-60, 0, -60), expect: "B"},
			},
		},
		{
			scene: "cycle",
			faces: cycleFaces(),
			samples: []sample{
				// Near vertex V1: bar 0 (ending here, high z) over bar 1.
				{label: "corner V1", world: point.Pt(-49.2, 85.198, 0), expect: "0"},
				// Near vertex V2: bar 1 over bar 2.
				{label: "corner V2", world: point.Pt(-49.2, -85.198, 0), expect: "1"},
				// Near vertex V0: bar 2 over bar 0.
				{label: "corner V0", world: point.Pt(98.4, 0, 0), expect: "2"},
			},
		},
		{
			scene: "coplanar-control",
			faces: controlFaces(),
			samples: []sample{
				{label: "left square", world: point.Pt(-150, 0, 0), expect: "L"},
				{label: "right square", world: point.Pt(150, 0, 80), expect: "R"},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.scene, func(t *testing.T) {
			doc := renderScene(t, "artifact-"+tag+"-"+tc.scene, tc.faces, layerFor)
			paths := parsePaths(t, doc)
			c2n := colorToName(tc.faces)

			for _, s := range tc.samples {
				sx, sy, ok := projectPoint(s.world)
				if !ok {
					t.Fatalf("harness bug: %s/%s sample world %v projects outside the frustum",
						tc.scene, s.label, s.world)
				}

				// A mismatch between the declared and the analytic answer is a harness bug,
				// not an artifact: Fatal keeps it from passing as a visibility failure.
				analytic, covering := expectedFace(s.world, tc.faces)
				if analytic != s.expect {
					t.Fatalf("harness bug: %s/%s analytic-nearest=%q but declared expect=%q (covering=%d)",
						tc.scene, s.label, analytic, s.expect, covering)
				}

				gotFill, covered := gotFace(paths, sx, sy)
				if !covered {
					t.Fatalf("harness bug: %s/%s screen point (%.3f,%.3f) covered by NO painted path "+
						"(expected face %q); face may have been clipped or culled",
						tc.scene, s.label, sx, sy, s.expect)
				}
				got := c2n[gotFill]
				if got == "" {
					got = "unknown(" + gotFill + ")"
				}

				if got != s.expect {
					t.Errorf("%s[%s]/%s: at screen (%.3f,%.3f) painter's order is wrong: "+
						"expected face %q nearest the eye, but face %q is painted last (covers the pixel). "+
						"covering=%d.",
						tc.scene, tag, s.label, sx, sy, s.expect, got, covering)
				}
			}
		})
	}
}
