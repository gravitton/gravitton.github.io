//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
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

func main() {
	g := grid.NewRect[Tile](geom.Sz(len(rows[0]), len(rows)), grid.RectCellScale(17))
	scout, goal := paint(g)
	fewest(g, scout, goal)
	cheapest(g, scout, goal)
	searches(g, scout, goal)
	roads()
	noPath(g, scout, goal)
	flow(g, goal)
	budget(g, scout)
	allocations()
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

func cost(_, next grid.Cell[Tile]) float64 {
	return next.Value().Cost
}

func total(g *grid.Grid[Tile], path []grid.Index, cost func(_, next grid.Cell[Tile]) float64) float64 {
	sum := 0.0
	for i := 1; i < len(path); i++ {
		sum += cost(g.Cell(path[i-1]), g.Cell(path[i]))
	}

	return sum
}

var (
	sinkPath  []grid.Index
	sinkIndex grid.Index
)

func fewest(g *grid.Grid[Tile], scout, goal grid.Index) {
	path := g.PathBreadthFirst(scout, goal, walkable)
	fmt.Println("the fewest steps from the scout to the goal:", len(path), "cells")
	fmt.Println("  through the rough ground:", slices.Contains(path, scout.Add(geom.Vec(1, 0))))
	fmt.Println("  at a cost of", total(g, path, cost), "once the rough ground costs five")
}

func cheapest(g *grid.Grid[Tile], scout, goal grid.Index) {
	path := g.PathUniformCost(scout, goal, walkable, cost)
	fmt.Println("the cheapest path:", len(path), "cells at a cost of", total(g, path, cost))
}

func searches(g *grid.Grid[Tile], scout, goal grid.Index) {
	fmt.Println("the scout to the goal by each search, the median of", runs, "runs:")
	for _, s := range []struct {
		name string
		run  func() []grid.Index
	}{
		{"PathBreadthFirst", func() []grid.Index {
			return g.PathBreadthFirst(scout, goal, walkable)
		}},
		{"PathGreedyBestFirst", func() []grid.Index {
			return g.PathGreedyBestFirst(scout, goal, walkable)
		}},
		{"PathUniformCost", func() []grid.Index {
			return g.PathUniformCost(scout, goal, walkable, cost)
		}},
		{"Path", func() []grid.Index {
			return g.Path(scout, goal, walkable, cost)
		}},
	} {
		path := s.run()
		time := median(func(b *testing.B) {
			for b.Loop() {
				sinkPath = s.run()
			}
		})
		fmt.Printf("  %-20s %3d cells, cost %3g, %5.1f µs\n", s.name, len(path), total(g, path, cost), microseconds(time))
	}
	fmt.Println("  Path and PathUniformCost return the same cells:",
		slices.Equal(g.Path(scout, goal, walkable, cost), g.PathUniformCost(scout, goal, walkable, cost)))
}

func roads() {
	random := rand.New(rand.NewPCG(11, 12))
	roads := grid.NewRect[Tile](geom.Sz(40, 40), grid.RectCellScale(16))
	roads.Fill(Tile{Cost: 1})
	for cell := range roads.All() {
		if random.IntN(3) == 0 {
			cell.Set(Tile{Cost: 0.1})
		}
	}
	corner, far := geom.Pt(0, 0), geom.Pt(39, 39)
	fmt.Println("a 40 by 40 map, a third of the tiles road at 0.1 a step, corner to corner:")
	fmt.Printf("  PathUniformCost: %.1f\n", total(roads, roads.PathUniformCost(corner, far, walkable, cost), cost))
	fmt.Printf("  Path:            %.1f\n", total(roads, roads.Path(corner, far, walkable, cost), cost))
	tenfold := func(current, next grid.Cell[Tile]) float64 {
		return 10 * cost(current, next)
	}
	scaled := roads.Path(corner, far, walkable, tenfold)
	fmt.Printf("  Path, every cost ten times: %.0f, which is %.1f at the old costs\n", total(roads, scaled, tenfold), total(roads, scaled, cost))
}

func noPath(g *grid.Grid[Tile], scout, goal grid.Index) {
	wall, outside := geom.Pt(2, 1), geom.Pt(-1, 4)
	fmt.Println("a path to nowhere:")
	fmt.Println("  to a wall:", g.Path(scout, wall, walkable, cost) == nil)
	fmt.Println("  outside the grid:", g.Path(scout, outside, walkable, cost) == nil)
	fmt.Println("  nil callbacks, cells:", len(g.Path(scout, goal, nil, nil)))
	never := func(_, next grid.Cell[Tile]) float64 {
		if next.Value().Cost > 1 {
			return math.Inf(1)
		}

		return next.Value().Cost
	}
	fmt.Println("  rough ground at +Inf, cells:", len(g.Path(scout, goal, walkable, never)),
		"the same as the cheapest:", slices.Equal(g.Path(scout, goal, walkable, never), g.Path(scout, goal, walkable, cost)))
	refund := func(_, _ grid.Cell[Tile]) float64 {
		return -1
	}
	func() {
		defer func() {
			err, _ := recover().(error)
			fmt.Println("  a negative cost panics, errors.Is ErrInvalidCost:", errors.Is(err, grid.ErrInvalidCost))
		}()
		g.Path(scout, goal, walkable, refund)
	}()
}

func flow(g *grid.Grid[Tile], goal grid.Index) {
	units := make([]grid.Index, 0, 30)
	for cell := range g.All() {
		if walkable(cell) && cell.Index() != goal && len(units) < cap(units) && (cell.Index().X+cell.Index().Y)%4 == 0 {
			units = append(units, cell.Index())
		}
	}
	field := g.Field(goal, walkable, cost)
	served := 0
	for _, unit := range units {
		if _, ok := field.Next(unit); ok {
			served++
		}
	}
	fmt.Printf("%d units heading for the goal, %d with a step from one Field, the median of %d runs:\n", len(units), served, runs)
	dearer := 0
	for _, unit := range units {
		walk := []grid.Index{unit}
		for at, ok := field.Next(unit); ok; at, ok = field.Next(at) {
			walk = append(walk, at)
		}
		if total(g, walk, cost) > total(g, g.PathUniformCost(unit, goal, walkable, cost), cost) {
			dearer++
		}
	}
	fmt.Printf("  units whose walk along the field costs more than their own cheapest path: %d\n", dearer)
	paths := median(func(b *testing.B) {
		for b.Loop() {
			for _, unit := range units {
				sinkPath = g.Path(unit, goal, walkable, cost)
			}
		}
	})
	steps := median(func(b *testing.B) {
		for b.Loop() {
			field := g.Field(goal, walkable, cost)
			for _, unit := range units {
				sinkIndex, _ = field.Next(unit)
			}
		}
	})
	fmt.Printf("  a Path per unit: %.1f µs, one Field and a Next per unit: %.1f µs\n", microseconds(paths), microseconds(steps))
}

func budget(g *grid.Grid[Tile], scout grid.Index) {
	reach := g.Reachable(scout, 6, walkable, cost)
	steps := g.Reachable(scout, 6, walkable, nil)
	rough, beyond := scout.Add(geom.Vec(1, 0)), scout.Add(geom.Vec(2, 0))
	fmt.Println("where the scout gets on a budget of 6:")
	fmt.Println("  cells by cost:", reach.Len(), "by steps alone:", steps.Len())
	onto, ok := reach.CostTo(rough)
	_, further := reach.CostTo(beyond)
	fmt.Println("  onto the rough ground:", onto, ok, "one cell further:", further)
}

func allocations() {
	fmt.Println("allocations of a path, by the size of the map it crosses:")
	for _, side := range []int{15, 50, 200} {
		g := grid.NewRect[Tile](geom.SzU(side), grid.RectCellScale(16))
		g.Fill(Tile{Cost: 1})
		start, goal := geom.Pt(0, 0), geom.Pt(side-1, side-1)
		for range 10 {
			sinkPath = g.Path(start, goal, walkable, cost)
		}
		allocs := testing.AllocsPerRun(100, func() {
			sinkPath = g.Path(start, goal, walkable, cost)
		})
		fmt.Printf("  %3d by %3d, a path of %3d cells: %g allocations\n", side, side, len(sinkPath), allocs)
	}
}

const runs = 5

func median(bench func(*testing.B)) testing.BenchmarkResult {
	results := make([]testing.BenchmarkResult, runs)
	for i := range results {
		results[i] = testing.Benchmark(bench)
	}
	slices.SortFunc(results, func(a, b testing.BenchmarkResult) int {
		return cmp.Compare(microseconds(a), microseconds(b))
	})

	return results[runs/2]
}

func microseconds(result testing.BenchmarkResult) float64 {
	return float64(result.T.Nanoseconds()) / float64(result.N) / 1000
}
