package main

import (
	"fmt"
	"math"
	"slices"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
	hex "github.com/gravitton/hexagon"
)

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
	moving()
	hexes()
	grids()
}

func moving() {
	position := geom.Pt(2.0, 7.0)
	velocity := geom.Vec(3.0, -2.0)
	position = position.Add(velocity)
	fmt.Println("geometry: a position moved by a velocity:", position)

	player := geom.Circ(geom.Pt(2.0, 7.0), 1.5)
	player = player.Translate(velocity)
	fmt.Println("geometry: a circle moved by the same vector, its center:", player.Center)

	crate := geom.Rect(geom.Pt(5.0, 5.0), geom.Sz(6.0, 3.0), 0)
	fmt.Println("geometry: a crate, its corners:", slices.Collect(crate.Vertices()))
	crate = crate.Rotate(math.Pi / 6)
	fmt.Println("geometry: the crate turned by a twelfth of a turn, its corners:", slices.Collect(crate.Vertices()))

	screen := geom.Bx(geom.Pt(0, 0), geom.Pt(640, 360))
	fmt.Println("geometry: a screen as a box of whole pixels:", screen.Min, screen.Max, "its bounds of the turned crate:", crate.Bounds())

	ship := geom.Pol([]geom.Point[float64]{{X: 0, Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}})
	place := geom.TRSMatrix(5.0, 5.0, math.Pi/2, 2.0, 3.0)
	placed := ship.Transform(place)
	fmt.Println("geometry: a ship scaled, turned and moved by one matrix, its points:", placed.Points)

	shapes := []geom.Shape[float64]{player, crate, placed, geom.Circ(geom.Pt(9.0, 1.0), 0.5)}
	touching := 0
	for i, a := range shapes {
		for _, b := range shapes[i+1:] {
			if geom.Intersects(a, b) {
				touching++
			}
		}
	}
	fmt.Printf("geometry: of %d shapes of mixed kinds, %d pairs touch\n", len(shapes), touching)
}

func hexes() {
	center := hex.Pt(0, 0)
	far := hex.Pt(3, -1)
	fmt.Printf("hexagon: a hex has %d neighbors, %d hexes within two steps, and %v is %d steps away\n",
		len(center.Neighbors()), len(center.Range(2)), far, far.DistanceTo(center))
	fmt.Printf("hexagon: %v turned a sixth of a turn about the center is %v\n", far, far.Turn(1))

	cursor := geom.Pt(0.48, 0.3)
	alone := hex.Pt(int(math.Round(cursor.X)), int(math.Round(cursor.Y)))
	fractional := hex.FracPt(cursor.X, cursor.Y)
	fmt.Printf("hexagon: the cursor at %v, each coordinate rounded alone: %v; FractionalHex.Round: %v\n",
		cursor, alone, fractional.Round())

	fmt.Printf("hexagon: in hexes a corner apart from their center, the cursor is %.2f from the center of %v and %.2f from that of %v\n",
		apart(fractional, alone.Float()), alone, apart(fractional, fractional.Round().Float()), fractional.Round())

	corner := geom.Pt(4, 3)
	stored := hex.OffsetOddR.From(corner)
	fmt.Printf("hexagon: column %d of row %d is the hex %v, and back: %v\n", corner.X, corner.Y, stored, hex.OffsetOddR.To(stored))

	ground := map[hex.Hex]bool{}
	walls := map[hex.Hex]bool{}
	var scout, goal hex.Hex
	for y, row := range rows {
		for x, tile := range row {
			h := hex.OffsetOddR.From(geom.Pt(x, y))
			ground[h] = true
			switch tile {
			case '#':
				walls[h] = true
			case 'S':
				scout = h
			case 'G':
				goal = h
			}
		}
	}

	blocked := func(h hex.Hex) bool {
		return walls[h]
	}

	visible := scout.FieldOfView(6, blocked)
	fmt.Printf("hexagon: the scout sees %d hexes of the map within 6; sees the goal: %v\n",
		onMap(visible, ground), scout.HasLineOfSight(goal, blocked))
}

func apart(a, b hex.FractionalHex) float64 {
	d := a.Subtract(b)

	return math.Hypot(math.Sqrt(3)*(d.Q+d.R/2), 1.5*d.R)
}

func onMap(hexes []hex.Hex, ground map[hex.Hex]bool) int {
	count := 0
	for _, h := range hexes {
		if ground[h] {
			count++
		}
	}

	return count
}

type Tile struct {
	wall bool
	cost float64
}

var mouse = geom.Pt(120.0, 60.0)

func grids() {
	size := geom.Sz(15, 9)
	layouts := []struct {
		name string
		grid *grid.Grid[Tile]
	}{
		{"rectangular", grid.NewRect[Tile](size, grid.RectCellScale(17))},
		{"isometric", grid.NewIsometric[Tile](size, grid.IsometricCellScale(17))},
		{"flat-top", grid.NewHexFlatTop[Tile](size, grid.HexFlatTopCellScale(17))},
		{"pointy-top", grid.NewHexPointyTop[Tile](size, grid.HexPointyTopCellScale(17))},
	}

	for _, l := range layouts {
		scout, goal := paint(l.grid)
		visible := l.grid.FieldOfView(scout, 6, opaque)
		path := l.grid.Path(scout, goal, walkable, cost)
		fmt.Printf("grid: on the %s layout the mouse at %v is over the cell %v, the scout sees %d cells, its path has %d cells at a cost of %.0f\n",
			l.name, mouse, l.grid.IndexAt(mouse), visible.Len(), len(path), total(l.grid, path))
	}
}

func paint(g *grid.Grid[Tile]) (scout, goal grid.Index) {
	g.Fill(Tile{cost: 1})
	for y, row := range rows {
		for x, r := range row {
			index := geom.Pt(x, y)
			switch r {
			case '#':
				g.Cell(index).Set(Tile{wall: true})
			case '~':
				g.Cell(index).Set(Tile{cost: 5})
			case 'S':
				scout = index
			case 'G':
				goal = index
			}
		}
	}

	return scout, goal
}

func total(g *grid.Grid[Tile], path []grid.Index) float64 {
	sum := 0.0
	for i := 1; i < len(path); i++ {
		sum += cost(g.Cell(path[i-1]), g.Cell(path[i]))
	}

	return sum
}

func opaque(cell grid.Cell[Tile]) bool {
	return cell.Value().wall
}

func walkable(cell grid.Cell[Tile]) bool {
	return !cell.Value().wall
}

func cost(_, next grid.Cell[Tile]) float64 {
	return next.Value().cost
}
