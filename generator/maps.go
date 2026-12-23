package main

import (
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

func walkable(cell grid.Cell[tile]) bool {
	return !cell.Value().wall
}

func stepCost(_, next grid.Cell[tile]) float64 {
	return next.Value().cost
}

func opaque(cell grid.Cell[tile]) bool {
	return cell.Value().wall
}
