//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"math"
	"slices"
	"testing"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

type Tile struct {
	Wall bool
	Cost float64
}

var rows = []string{
	"...............",
	"..#.....#......",
	"..#.....#....G.",
	"..#..~~.#......",
	"....S~~........",
	"..#..~~...##...",
	"..#.......#....",
	"..........#....",
	"...............",
}

const body = 1.0 / 3

func main() {
	g := grid.NewRect[Tile](geom.Sz(len(rows[0]), len(rows)), grid.RectCellScale(1))
	scout, goal, walls := paint(g)

	route := walking(g, scout, goal)
	corners := route.Simplify(0)
	rounding(corners, walls)
	curve := drawing(g.Cell(scout).Center(), g.Cell(goal).Center(), walls)
	flat := flattening(curve)
	rejoining(flat)
	timings(route, curve, walls)
}

func paint(g *grid.Grid[Tile]) (scout, goal grid.Index, walls []geom.Box[float64]) {
	g.Fill(Tile{Cost: 1})
	for y, row := range rows {
		for x, r := range row {
			index := geom.Pt(x, y)
			switch r {
			case '#':
				g.Cell(index).Set(Tile{Wall: true})
				walls = append(walls, g.Cell(index).Bounds())
			case '~':
				g.Cell(index).Set(Tile{Cost: 5})
			case 'S':
				scout = index
			case 'G':
				goal = index
			}
		}
	}

	return scout, goal, walls
}

func walkable(cell grid.Cell[Tile]) bool {
	return !cell.Value().Wall
}

func cost(_, next grid.Cell[Tile]) float64 {
	return next.Value().Cost
}

func walking(g *grid.Grid[Tile], scout, goal grid.Index) geom.Polyline[float64] {
	path := g.Path(scout, goal, walkable, cost)

	centers := make([]geom.Point[float64], len(path))
	for i, index := range path {
		centers[i] = g.Cell(index).Center()
	}

	route := geom.PolLn(centers)
	for at := range route.Every(0.25) {
		place(at)
	}
	fmt.Println("the path as a route through the centers of its cells:")
	fmt.Printf("  %d cells, %d points, length %g\n", len(path), len(route.Points), route.Length())
	fmt.Printf("  a point every quarter of a cell: %d, the last %v\n", len(placed), placed[len(placed)-1])

	return route
}

var placed []geom.Point[float64]

func place(at geom.Point[float64]) {
	placed = append(placed, at)
}

func rounding(corners geom.Polyline[float64], walls []geom.Box[float64]) {
	fmt.Printf("simplified: %d points %v, length %g\n", len(corners.Points), corners.Points, corners.Length())
	corner := corners.Points[1]
	before := corner.Lerp(corners.Points[0], 0.5)
	after := corner.Lerp(corners.Points[2], 0.5)
	bend := geom.QuadBez(before, corner, after)
	fmt.Printf("the first corner %v bent from %v to %v: %d points flattened within 0.01\n", corner, before, after, len(bend.Polyline(0.01).Points))
	wide := rounded(corners, 0.5)
	tight := rounded(corners, 0.2)
	fmt.Println("rounded corners, against a body of radius a third of a cell:")
	for _, r := range []struct {
		name  string
		route geom.Polyline[float64]
	}{{"from half an edge", wide}, {"from a fifth of an edge", tight}} {
		fmt.Printf("  %-24s %3d points, length %5.2f, nearest wall %.2f away\n", r.name, len(r.route.Points), r.route.Length(), nearestWall(r.route, walls))
	}
}

func rounded(corners geom.Polyline[float64], reach float64) geom.Polyline[float64] {
	points := []geom.Point[float64]{corners.Points[0]}
	for i := 1; i < len(corners.Points)-1; i++ {
		before := corners.Points[i].Lerp(corners.Points[i-1], reach)
		after := corners.Points[i].Lerp(corners.Points[i+1], reach)
		points = geom.QuadBez(before, corners.Points[i], after).AppendPolyline(points, 0.01)
	}
	points = append(points, corners.Points[len(corners.Points)-1])

	return geom.PolLn(points).Simplify(0)
}

func nearestWall(route geom.Polyline[float64], walls []geom.Box[float64]) float64 {
	nearest := math.Inf(1)
	for at := range route.Every(0.01) {
		for _, wall := range walls {
			nearest = min(nearest, wall.DistanceTo(at))
		}
	}

	return nearest
}

func drawing(start, end geom.Point[float64], walls []geom.Box[float64]) geom.CubicBezier[float64] {
	first := geom.CubBez(start, geom.Pt(6.67, 1.33), geom.Pt(10.67, 1.78), end)
	curve := geom.CubBez(start, geom.Pt(9.33, 5.78), geom.Pt(10.67, 3.11), end)
	flat := curve.Polyline(0.01)
	rough := geom.Bx(geom.Pt(5.0, 3.0), geom.Pt(7.0, 6.0))
	fmt.Println("two curves from the scout to the goal:")
	fmt.Printf("  the first crosses wall edges %d times, at %.2f\n", len(crossings(first, walls)), crossings(first, walls))
	fmt.Printf("  the second crosses wall edges %d times, is %.2f long, %.2f from the nearest wall, %.2f of it on rough ground\n",
		len(crossings(curve, walls)), flat.Length(), nearestWall(flat, walls), within(flat, rough))

	return curve
}

func crossings(curve geom.CubicBezier[float64], walls []geom.Box[float64]) []geom.Point[float64] {
	var points []geom.Point[float64]
	for _, wall := range walls {
		for edge := range wall.Edges() {
			points = append(points, curve.IntersectionSegment(edge)...)
		}
	}

	return points
}

func within(route geom.Polyline[float64], box geom.Box[float64]) float64 {
	inside, all := 0, 0
	for at := range route.Every(0.01) {
		all++
		if box.Contains(at) {
			inside++
		}
	}

	return route.Length() * float64(inside) / float64(all)
}

func flattening(curve geom.CubicBezier[float64]) geom.Polyline[float64] {
	flat := curve.Polyline(0.01)
	fine := curve.Polyline(1e-9)
	half := curve.PointAt(0.5)
	fmt.Println("the second curve walked by its parameter and by its length:")
	fmt.Printf("  curve.PointAt(0.5) is %.2f, at %.3f of the length\n", half, fine.NearestFraction(half))
	fmt.Printf("  flat.PointAt(0.5) is %.2f, of %d edges\n", flat.PointAt(0.5), len(flat.Points)-1)
	fmt.Println("flattened within a tolerance:")
	for _, tolerance := range []float64{0.5, 0.1, 0.01, 0.001} {
		edges := curve.Polyline(tolerance)
		fmt.Printf("  %-6g %4d edges, length %.4f\n", tolerance, len(edges.Points)-1, edges.Length())
	}
	fmt.Printf("  1e-9   %4d edges, length %.4f\n", len(fine.Points)-1, fine.Length())

	return flat
}

func rejoining(flat geom.Polyline[float64]) {
	position := flat.PointAt(0.4).AddXY(0.3, -0.6)
	fraction := flat.NearestFraction(position)
	fmt.Printf("knocked from 0.4 of the route to %.2f: back on it at %.3f, %.2f, %.2f away\n", position, fraction, flat.PointAt(fraction), flat.DistanceTo(position))
}

var (
	sinkPolyline geom.Polyline[float64]
	sinkPoints   []geom.Point[float64]
	sinkPoint    geom.Point[float64]
	sinkCount    int
)

func timings(route geom.Polyline[float64], curve geom.CubicBezier[float64], walls []geom.Box[float64]) {
	flat := curve.Polyline(0.01)
	steps := int(flat.Length() / 0.25)
	buffer := make([]geom.Point[float64], 0, 256)
	fmt.Println("what each answer costs, the median of", runs, "runs:")
	for _, m := range []struct {
		name string
		run  func()
	}{
		{"curve.Polyline(0.01)", func() {
			sinkPolyline = curve.Polyline(0.01)
		}},
		{"curve.AppendPolyline(buffer, 0.01)", func() {
			sinkPoints = curve.AppendPolyline(buffer[:0], 0.01)
		}},
		{"the curve against every wall edge", func() {
			sinkCount = 0
			for _, wall := range walls {
				for edge := range wall.Edges() {
					sinkCount += len(curve.IntersectionSegment(edge))
				}
			}
		}},
		{fmt.Sprintf("PointAt for each of %d steps", steps), func() {
			for i := range steps {
				sinkPoint = flat.PointAt(float64(i) / float64(steps))
			}
		}},
		{"Every(0.25), one walk", func() {
			for at := range flat.Every(0.25) {
				sinkPoint = at
			}
		}},
		{"route.Simplify(0)", func() {
			sinkPolyline = route.Simplify(0)
		}},
	} {
		fmt.Printf("  %-36s %7.1f ns, %g allocations\n", m.name, median(m.run), testing.AllocsPerRun(100, m.run))
	}
}

const runs = 5

func median(run func()) float64 {
	times := make([]float64, runs)
	for i := range times {
		result := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				run()
			}
		})
		times[i] = float64(result.T.Nanoseconds()) / float64(result.N)
	}
	slices.Sort(times)

	return times[runs/2]
}
