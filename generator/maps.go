package main

import (
	"fmt"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const bodySize = 1.0 / 3

var seriesMap = []string{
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

type tile struct {
	wall bool
	cost float64
}

func mapSize() geom.Size[int] {
	return geom.Sz(len(seriesMap[0]), len(seriesMap))
}

func painted(g *grid.Grid[tile]) (scout, goal grid.Index) {
	g.Fill(tile{cost: 1})
	for y, row := range seriesMap {
		for x, r := range row {
			index := geom.Pt(x, y)
			switch r {
			case '#':
				g.Cell(index).Set(tile{wall: true})
			case '~':
				g.Cell(index).Set(tile{cost: 5})
			case 'S':
				scout = index
			case 'G':
				goal = index
			}
		}
	}

	return scout, goal
}

type world struct {
	grid  *grid.Grid[tile]
	walls []geom.Box[float64]
	rough []geom.Box[float64]
	scout grid.Index
	goal  grid.Index
}

func worldOf(rows []string) world {
	w := world{grid: grid.NewRect[tile](geom.Sz(len(rows[0]), len(rows)), grid.RectCellScale(1))}
	w.grid.Fill(tile{cost: 1})
	for y, row := range rows {
		for x, r := range row {
			cell := w.grid.Cell(geom.Pt(x, y))
			switch r {
			case '#':
				cell.Set(tile{wall: true})
				w.walls = append(w.walls, cell.Bounds())
			case '~':
				cell.Set(tile{cost: 5})
				w.rough = append(w.rough, cell.Bounds())
			case 'S':
				w.scout = cell.Index()
			case 'G':
				w.goal = cell.Index()
			case '.':
			default:
				panic(fmt.Sprintf("diagrams: unknown tile %q on the series map", r))
			}
		}
	}

	return w
}

func (w world) start() point {
	return w.grid.Cell(w.scout).Center()
}

func (w world) end() point {
	return w.grid.Cell(w.goal).Center()
}

func (w world) route() geom.Polyline[float64] {
	return geom.PolLn(w.centers(w.grid.Path(w.scout, w.goal, walkable, stepCost)))
}

func (w world) centers(path []grid.Index) []point {
	centers := make([]point, len(path))
	for i, index := range path {
		centers[i] = w.grid.Cell(index).Center()
	}

	return centers
}

func (w world) cost(path []grid.Index) float64 {
	sum := 0.0
	for i := 1; i < len(path); i++ {
		sum += stepCost(w.grid.Cell(path[i-1]), w.grid.Cell(path[i]))
	}

	return sum
}

func (w world) clearance(route geom.Polyline[float64]) (float64, point) {
	nearest, where := -1.0, point{}
	for at := range route.Every(0.01) {
		for _, wall := range w.walls {
			if distance := wall.DistanceTo(at); nearest < 0 || distance < nearest {
				nearest, where = distance, at
			}
		}
	}

	return nearest, where
}

func (w world) roughLength(route geom.Polyline[float64]) float64 {
	inside, all := 0, 0
	for at := range route.Every(0.01) {
		all++
		for _, patch := range w.rough {
			if patch.Contains(at) {
				inside++

				break
			}
		}
	}

	return route.Length() * float64(inside) / float64(all)
}

func (w world) backdrop(t theme, caption string, cell float64) *panel {
	p := newPanel(t, caption)
	p.cell = cell
	for cell := range w.grid.All() {
		fill := t.cell
		switch {
		case cell.Value().wall:
			fill = t.wall
		case cell.Value().cost > 1:
			fill = t.leafSoft
		}
		p.area(cell.Bounds().Polygon().Points, style{fill: fill, stroke: t.edge, width: 1})
	}

	return p
}

func (w world) floor(t theme, caption string, cell float64) *panel {
	p := newPanel(t, caption)
	p.cell = cell
	for cell := range w.grid.All() {
		p.box(cell.Bounds(), style{fill: t.cell, stroke: t.edge, width: 1})
	}
	w.blocks(p)

	return p
}

func (w world) blocks(p *panel) {
	for _, wall := range w.walls {
		p.box(wall, style{fill: p.theme.wall, stroke: p.theme.edge, width: 1})
	}
}

func (w world) fill(p *panel, region grid.Region, color string) {
	for index := range region.All() {
		p.box(w.grid.Cell(index).Bounds(), style{fill: color, stroke: p.theme.edge, width: 1})
	}
}

func (w world) number(p *panel, index grid.Index, n int, size float64) {
	ink := p.theme.ink
	switch {
	case w.grid.Cell(index).Value().wall:
		ink = p.theme.cell
	case index == w.scout, index == w.goal:
		ink = p.theme.onAccent
	}
	p.canvas.text(p.scaled(w.grid.Cell(index).Center()), font{size: size}, span{fmt.Sprint(n), ink})
}

func (w world) actors(p *panel) {
	p.body(w.start(), bodySize, p.theme.accent)
	p.body(w.end(), bodySize, p.theme.cool)
}

func walkable(cell grid.Cell[tile]) bool {
	return !cell.Value().wall
}

func stepCost(_, next grid.Cell[tile]) float64 {
	return next.Value().cost
}

func opaque(cell grid.Cell[tile]) bool {
	return cell.Value().wall
}
