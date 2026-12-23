//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"slices"
	"testing"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
	hex "github.com/gravitton/hexagon"
)

type Tile struct {
	Wall bool
	Cost float64
}

type layout struct {
	name string
	grid *grid.Grid[Tile]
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

func main() {
	size := geom.Sz(len(rows[0]), len(rows))
	layouts := []layout{
		{"NewRect", grid.NewRect[Tile](size, grid.RectCellScale(17))},
		{"NewIsometric", grid.NewIsometric[Tile](size, grid.IsometricPixelCellScale(28))},
		{"NewHexPointyTop", grid.NewHexPointyTop[Tile](size, grid.HexPointyTopCellScale(17))},
	}

	fmt.Println("the two questions:")
	for _, l := range layouts {
		scout, goal := paint(l.grid)
		visible := l.grid.FieldOfView(scout, 6, opaque)
		path := l.grid.Path(scout, goal, walkable, cost)
		fmt.Printf("  %-16s scout %v, goal %v, sees %d, path of %d cells at cost %g, %d neighbors of the scout\n",
			l.name, scout, goal, visible.Len(), len(path), total(l.grid, path), len(l.grid.Neighbors(scout)))
		fmt.Printf("  %-16s %s\n", "", symmetry(l.grid))
	}
	corners()

	fmt.Println("picking:")
	iso := layouts[1].grid
	mouse := geom.Pt(120.0, 60.0)
	cell := iso.CellAt(mouse)
	fmt.Printf("  iso.IndexAt(%v) = %v, its polygon holds the mouse: %t, its center %v\n",
		mouse, iso.IndexAt(mouse), cell.Polygon().Contains(mouse), cell.Center())
	for _, l := range layouts {
		picking(l)
	}

	fmt.Println("draw order:")
	for _, l := range layouts {
		drawOrder(l)
	}

	fmt.Println("cost, the median of five runs:")
	for _, l := range layouts {
		scout, goal := paint(l.grid)
		fmt.Println(" ", l.name)
		measure(l.grid, scout, goal)
	}

	fmt.Println("a layout without a grid:")
	hexLayout(layouts[2].grid)
}

func symmetry(g *grid.Grid[Tile]) string {
	pairs, oneWay := 0, 0
	for a := range g.All() {
		for b := range g.All() {
			if a.Index() == b.Index() || a.Value().Wall || b.Value().Wall {
				continue
			}
			pairs++
			if g.HasLineOfSight(a.Index(), b.Index(), opaque) != g.HasLineOfSight(b.Index(), a.Index(), opaque) {
				oneWay++
			}
		}
	}

	return fmt.Sprintf("%d ordered pairs of open cells, %d seen one way only", pairs, oneWay)
}

func corners() {
	pillar := grid.NewRect[Tile](geom.Sz(2, 2), grid.RectCellScale(17))
	pillar.Cell(geom.Pt(1, 0)).Set(Tile{Wall: true})
	diagonal := grid.NewRect[Tile](geom.Sz(2, 2), grid.RectCellScale(17))
	diagonal.Cell(geom.Pt(1, 0)).Set(Tile{Wall: true})
	diagonal.Cell(geom.Pt(0, 1)).Set(Tile{Wall: true})
	from, to := geom.Pt(0, 0), geom.Pt(1, 1)
	fmt.Printf("  on squares, past the corner of one wall: %t, of a diagonal wall: %t\n",
		pillar.HasLineOfSight(from, to, opaque), diagonal.HasLineOfSight(from, to, opaque))
}

func picking(l layout) {
	g := l.grid
	bounds := g.Bounds()
	inside, outside, disagree := 0, 0, 0
	for y := bounds.Min.Y + 0.5; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X + 0.5; x < bounds.Max.X; x++ {
			point := geom.Pt(x, y)
			index := g.IndexAt(point)
			if !g.Contains(index) {
				outside++

				continue
			}
			inside++
			if !g.Cell(index).Polygon().Contains(point) {
				disagree++
			}
		}
	}
	centers := 0
	for cell := range g.All() {
		if g.IndexAt(cell.Center()) == cell.Index() {
			centers++
		}
	}
	pick := bounds.Center()
	result := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			sinkIndex = g.IndexAt(pick)
		}
	})
	fmt.Printf("  %-16s bounds %.0f by %.0f: %d points in a cell, %d in none, %d outside the polygon of their cell\n",
		l.name, bounds.Width(), bounds.Height(), inside, outside, disagree)
	fmt.Printf("  %-16s centers that pick their own cell: %d of %d; IndexAt %.1f ns\n",
		"", centers, g.Size().Area(), float64(result.T.Nanoseconds())/float64(result.N))
}

func drawOrder(l layout) {
	g := l.grid
	bounds := g.Bounds()
	var first []grid.Index
	drawn := 0
	for cell := range g.DrawOrder(geom.Box[float64]{}) {
		if drawn < 4 {
			first = append(first, cell.Index())
		}
		drawn++
	}
	viewport := geom.BoxFromMin(bounds.Min, geom.Sz(bounds.Width()/2, bounds.Height()/2))
	culled := 0
	for range g.DrawOrder(viewport) {
		culled++
	}
	allocs := testing.AllocsPerRun(100, func() {
		sinkCount = 0
		for range g.DrawOrder(viewport) {
			sinkCount++
		}
	})
	fmt.Printf("  %-16s %d cells, the first %v; viewport %v, %d cells in view, %g allocations\n",
		l.name, drawn, first, viewport, culled, allocs)
}

func hexLayout(hexes *grid.Grid[Tile]) {
	far := hex.Pt(20, 5)
	layout := grid.NewHexPointyTopLayout(grid.HexPointyTopCellScale(17), hex.Axial)
	mouse := geom.Pt(380.0, 75.0)
	fmt.Printf("  layout.Center(far.Point()) = %v, the hex under %v: %v\n",
		layout.Center(far.Point()), mouse, hex.Axial.From(layout.IndexAt(mouse)))

	same := grid.NewHexPointyTopLayout(grid.HexPointyTopCellScale(17), hex.OffsetOddR)
	same.MoveTo(hexes.Cell(geom.Pt(0, 0)).Center())
	agree := 0
	for cell := range hexes.All() {
		if same.Center(cell.Index()).Equal(cell.Center()) && same.IndexAt(cell.Center()) == cell.Index() {
			agree++
		}
	}
	fmt.Printf("  a layout of the grid's scale and system, moved to its index zero, agrees on %d of %d cells\n",
		agree, hexes.Size().Area())
}

func paint(g *grid.Grid[Tile]) (scout, goal grid.Index) {
	g.Fill(Tile{Cost: 1})
	for y, row := range rows {
		for x, r := range row {
			index := geom.Pt(x, y)
			switch r {
			case '#':
				g.Cell(index).Set(Tile{Wall: true})
			case '~':
				g.Cell(index).Set(Tile{Cost: 5})
			case 'S':
				scout = index
			case 'G':
				goal = index
			}
		}
	}

	return scout, goal
}

func walkable(cell grid.Cell[Tile]) bool {
	return !cell.Value().Wall
}

func opaque(cell grid.Cell[Tile]) bool {
	return cell.Value().Wall
}

func cost(_, next grid.Cell[Tile]) float64 {
	return next.Value().Cost
}

func total(g *grid.Grid[Tile], path []grid.Index) float64 {
	sum := 0.0
	for i := 1; i < len(path); i++ {
		sum += cost(g.Cell(path[i-1]), g.Cell(path[i]))
	}

	return sum
}

func measure(g *grid.Grid[Tile], scout, goal grid.Index) {
	measures := []struct {
		name string
		run  func()
	}{
		{"FieldOfView", func() {
			sinkRegion = g.FieldOfView(scout, 6, opaque)
		}},
		{"FieldOfViewSeq", func() {
			sinkCount = 0
			for range g.FieldOfViewSeq(scout, 6, opaque) {
				sinkCount++
			}
		}},
		{"Path", func() {
			sinkPath = g.Path(scout, goal, walkable, cost)
		}},
	}
	for _, m := range measures {
		allocs := testing.AllocsPerRun(100, m.run)
		times := make([]float64, 5)
		for i := range times {
			result := testing.Benchmark(func(b *testing.B) {
				for b.Loop() {
					m.run()
				}
			})
			times[i] = float64(result.T.Nanoseconds()) / float64(result.N)
		}
		slices.Sort(times)
		fmt.Printf("    %-15s %7.0f ns, %g allocations\n", m.name, times[len(times)/2], allocs)
	}
}

var (
	sinkRegion grid.Region
	sinkPath   []grid.Index
	sinkCount  int
	sinkIndex  grid.Index
)
