//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/gravitton/container"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const runs = 5

type Tile struct {
	Wall bool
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
	seen := order(g, scout, goal)
	operations(g, seen)
	adjacency(g, seen)
	cost(g, scout, seen)
	arrays(g, seen)
	deques()
}

func paint(g *grid.Grid[Tile]) (scout, goal grid.Index) {
	for y, row := range rows {
		for x, r := range row {
			index := geom.Pt(x, y)
			switch r {
			case '#':
				g.Cell(index).Set(Tile{Wall: true})
			case 'S':
				scout = index
			case 'G':
				goal = index
			}
		}
	}

	return scout, goal
}

func opaque(cell grid.Cell[Tile]) bool {
	return cell.Value().Wall
}

func order(g *grid.Grid[Tile], scout, goal grid.Index) grid.Region {
	fmt.Println("## Order")
	sight := map[grid.Index]struct{}{}
	for index := range g.FieldOfViewSeq(scout, 6, opaque) {
		sight[index] = struct{}{}
	}
	_, ok := sight[goal]
	fmt.Println("len(sight):", len(sight), " sight[goal]:", ok)
	fmt.Println("slices.Collect(maps.Keys(sight))[:3]:", slices.Collect(maps.Keys(sight))[:3])
	fmt.Println("slices.Collect(maps.Keys(sight))[:3]:", slices.Collect(maps.Keys(sight))[:3])

	seen := g.FieldOfView(scout, 6, opaque)
	fmt.Println("seen.Len():", seen.Len(), " seen.Contains(goal):", seen.Contains(goal))
	fmt.Println("seen.Elements()[:3]:", seen.Elements()[:3])
	fmt.Println("seen.Elements()[:3]:", seen.Elements()[:3])

	return seen
}

var (
	sinkRegion grid.Region
	sinkBool   bool
)

func operations(g *grid.Grid[Tile], seen grid.Region) {
	fmt.Println("## Regions")
	shell := geom.Pt(8, 3)
	blast := g.Range(shell, 3)
	fmt.Println("blast:", blast.Len(), "cells, a wall at the shell:", g.Cell(shell).Value().Wall)
	fmt.Println("seen.Intersection(blast):", seen.Intersection(blast).Len())
	fmt.Println("seen.Union(blast):", seen.Union(blast).Len())
	fmt.Println("seen.Difference(blast):", seen.Difference(blast).Len())
	fmt.Println("seen.Intersects(blast):", seen.Intersects(blast))
	fmt.Println("seen still:", seen.Len(), " blast still:", blast.Len())
}

func adjacency(g *grid.Grid[Tile], seen grid.Region) {
	fmt.Println("## Adjacency")
	fmt.Println("g.Grow(seen, 1):", g.Grow(seen, 1).Len())
	fmt.Println("g.Border(seen):", g.Border(seen).Len())
	walls := g.Select(opaque)
	pieces := g.Components(walls)
	sizes := make([]int, len(pieces))
	for i, piece := range pieces {
		sizes[i] = piece.Len()
	}
	fmt.Println("walls:", walls.Len(), "cells; g.Components(walls):", len(pieces), "pieces of", sizes)
}

func cost(g *grid.Grid[Tile], scout grid.Index, seen grid.Region) {
	fmt.Println("## Maps")
	blast := g.Range(geom.Pt(8, 3), 3)
	near := g.Range(scout, 2)
	fmt.Println("near:", near.Len(), "cells, seen encloses near:", seen.Encloses(near))
	fmt.Println("allocations of seen.Intersection(blast):", testing.AllocsPerRun(100, func() {
		sinkRegion = seen.Intersection(blast)
	}))
	fmt.Println("allocations of seen.Intersects(blast):", testing.AllocsPerRun(100, func() {
		sinkBool = seen.Intersects(blast)
	}))
	fmt.Println("allocations of seen.Union(near):", testing.AllocsPerRun(100, func() {
		sinkRegion = seen.Union(near)
	}))
	fmt.Println("seen.Union(near) equals seen:", seen.Union(near).Equal(seen))

	a := grid.Reg(grid.Sq(50, 50).Range(20, grid.MovementDiagonal)...)
	b := grid.Reg(grid.Sq(70, 50).Range(20, grid.MovementDiagonal)...)
	fmt.Printf("two overlapping squares of %d cells each, %d in common, the median of %d runs:\n", a.Len(), a.Intersection(b).Len(), runs)

	aMap, bMap := toMap(a), toMap(b)
	set := median(func(bench *testing.B) {
		for bench.Loop() {
			sinkRegion = a.Intersection(b)
		}
	})
	hashed := median(func(bench *testing.B) {
		for bench.Loop() {
			common := map[grid.Index]struct{}{}
			for index := range aMap {
				if _, ok := bMap[index]; ok {
					common[index] = struct{}{}
				}
			}
			sinkBool = len(common) > 0
		}
	})
	fmt.Printf("  Intersection: %.1f µs as regions, %.1f µs as maps\n", set/1000, hashed/1000)

	index := geom.Pt(63, 41)
	contains := median(func(bench *testing.B) {
		for bench.Loop() {
			sinkBool = a.Contains(index)
		}
	})
	lookup := median(func(bench *testing.B) {
		for bench.Loop() {
			_, sinkBool = aMap[index]
		}
	})
	fmt.Printf("  Contains: %.1f ns as a region, %.1f ns as a map\n", contains, lookup)

	elements := a.Elements()
	build := testing.Benchmark(func(bench *testing.B) {
		bench.ReportAllocs()
		for bench.Loop() {
			sinkRegion = grid.Reg(elements...)
		}
	})
	buildMap := testing.Benchmark(func(bench *testing.B) {
		bench.ReportAllocs()
		for bench.Loop() {
			sinkBool = len(toMap(a)) > 0
		}
	})
	fmt.Printf("  built from a slice: %d bytes as a region, %d bytes as a map\n", build.AllocedBytesPerOp(), buildMap.AllocedBytesPerOp())
}

func toMap(region grid.Region) map[grid.Index]struct{} {
	m := make(map[grid.Index]struct{}, region.Len())
	for index := range region.All() {
		m[index] = struct{}{}
	}

	return m
}

func arrays(g *grid.Grid[Tile], seen grid.Region) {
	fmt.Println("## Arrays")
	fog := g.Layer[bool]()
	for index := range seen.All() {
		fog.Cell(index).Set(true)
	}
	revealed := fog.Select(func(cell grid.Cell[bool]) bool {
		return *cell.Value()
	})
	fmt.Println("fog: revealed", revealed.Len(), "of", fog.Size().Area())

	var first []grid.Index
	for cell := range fog.All() {
		if len(first) == 3 {
			break
		}
		first = append(first, cell.Index())
	}
	fmt.Println("fog.All(), the first three:", first)

	small := container.Arr[uint8](geom.Sz[int16](320, 200))
	fmt.Println("container.Arr[uint8](geom.Sz[int16](320, 200)):", small.Len(), "values")
}

func deques() {
	fmt.Println("## Deques")
	const steps = 10_000
	var deque container.Deque[grid.Index]
	ring := func() {
		for i := range steps {
			deque.PushBack(geom.Pt(i, i))
			if i%4 != 0 {
				deque.PopFront()
			}
		}
		deque.Clear()
	}
	var slice []grid.Index
	sliced := func() {
		for i := range steps {
			slice = append(slice, geom.Pt(i, i))
			if i%4 != 0 {
				slice = slice[1:]
			}
		}
		slice = slice[:0]
	}
	ring()
	sliced()
	fmt.Printf("a frontier of %d pushes, three of four popped from the front, after the first search, the median of %d runs:\n", steps, runs)
	for _, m := range []struct {
		name string
		run  func()
	}{{"container.Deque", ring}, {"append and s[1:]", sliced}} {
		took := median(func(b *testing.B) {
			for b.Loop() {
				m.run()
			}
		})
		allocs := testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m.run()
			}
		})
		fmt.Printf("  %-17s %6.1f µs, %d allocations, %d bytes\n", m.name, took/1000, allocs.AllocsPerOp(), allocs.AllocedBytesPerOp())
	}
}

func median(f func(*testing.B)) float64 {
	times := make([]float64, runs)
	for i := range times {
		result := testing.Benchmark(f)
		times[i] = float64(result.T.Nanoseconds()) / float64(result.N)
	}
	slices.Sort(times)

	return times[runs/2]
}
