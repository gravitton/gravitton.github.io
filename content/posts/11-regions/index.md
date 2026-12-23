---
title: "Immutable sorted sets in Go"
date: 2027-01-19
lastmod: 2027-01-19
slug: regions
draft: true
description: "Walk the cells a unit sees as a Go map and the first three differ every time. Every area query of the grid returns a sorted, immutable set instead; what that costs against the map."
repository: container
series: libraries
keywords: ["Go", "sorted set", "immutable set", "generics", "map iteration order", "determinism", "set operations", "2D array", "deque", "grid region", "container"]
---

A scout stands on the [level of the series](../gravitton-libraries/#grids), fifteen cells by nine, and looks six
cells around. The game keeps what the scout sees, and asks about it all the time.

The level is a grid of tiles, with [`gravitton/grid`](https://github.com/gravitton/grid#readme). The grid never
learns what a wall is, so sight takes a callback that says which tiles block it:

```go
type Tile struct {
	Wall bool
}

g := grid.NewRect[Tile](geom.Sz(15, 9), grid.RectCellScale(17))
scout, goal := paint(g) // (4,4) and (13,2), with the walls of the level set

opaque := func(cell grid.Cell[Tile]) bool {
	return cell.Value().Wall
}
```

## Order

A set of cells in Go is a map. Fill one from the field of view, and ask it whether the goal is in sight:

```go
sight := map[grid.Index]struct{}{}
for index := range g.FieldOfViewSeq(scout, 6, opaque) {
	sight[index] = struct{}{}
}

len(sight)           // 61
_, ok := sight[goal] // false, the goal is out of sight
```

It works, and the set is done.

Then the scout gets a rifle and shoots the first enemy it sees. First in what order? Walk the map twice, and look
at the first three cells:

```go
slices.Collect(maps.Keys(sight))[:3] // [(6,4) (5,1) (9,4)]
slices.Collect(maps.Keys(sight))[:3] // [(4,4) (2,6) (7,3)]
```

Two walks, two orders. Go randomizes a map walk on purpose, so that nothing comes to depend on it.

A game does depend on it, as soon as the loop does something. The first enemy in sight is the one shot. The first
free cell is where a unit spawns. The cells are drawn in that order, and the animation flickers.

The [fused multiply-add post](../fused-multiply-add/) made the arithmetic give the same bits on every machine. A
map walk is not even the same twice on one machine.

The grid never hands out a map. `FieldOfView` returns a `Region`:

```go
seen := g.FieldOfView(scout, 6, opaque) // a Region of 61 cells

seen.Elements()[:3] // [(0,4) (1,4) (2,1)]
seen.Elements()[:3] // [(0,4) (1,4) (2,1)]
```

A `Region` is a sorted set of cells, a `container.Set[Index]` of
[`gravitton/container`](https://github.com/gravitton/container#readme). **It is sorted by column and then by row,
holds each cell once, and never changes after it is made.** The same cells come in the same order, every time.

![The level with the 61 cells the scout sees, each numbered in the order the region walks them: down the leftmost column first, then each column to the right in turn](order-light.svg "The scout's view, numbered in the order `seen.All()` walks it.")
{.plain}

## Regions

Then a shell hits the wall at `(8,3)`, and everything within three steps of it is caught in the blast:

```go
blast := g.Range(geom.Pt(8, 3), 3) // a Region of 25 cells

seen.Intersection(blast) // 17 cells
seen.Union(blast)        // 69 cells
seen.Difference(blast)   // 44 cells
seen.Intersects(blast)   // true, without building the intersection
```

The intersection is the part of the view that goes up in smoke, and the difference is the part that stays clear.

Every operation returns a new set and leaves both sides as they were: `seen` is still 61 cells, `blast` still 25.

So you can hand a region around. Keep it as what a unit saw last turn, share it between the renderer and the AI,
send it down a channel. Nothing can change it behind your back. The zero value is the empty set, ready to use.

![The level three times, the scout's view and the blast of the shell overlapping: the cells of the intersection, of the union and of the difference filled, the rest of both shaded](operations-light.svg "The view and the blast, drawn from what `Intersection`, `Union` and `Difference` return.")
{.plain}

## Adjacency

A region is cells and nothing else. Which of them are at its edge?

The fog of war asks that. It draws an outline around what the scout sees, and shows the cells one step beyond
dimly. The AI asks something close to it: which walls hang together, so it can walk around one piece of them:

```go
g.Grow(seen, 1) // 81 cells, within one step of a cell seen
g.Border(seen)  // 25 cells, with a neighbor outside

walls := g.Select(opaque) // 12 cells
g.Components(walls)       // 4 pieces
```

None of these is a method of the region. A region does not know which grid it came from, so it cannot know which
cells are neighbors. The grid does, so you ask the grid.

That way one kind of set works for every layout of the [layouts post](../grid-layouts/). `Border` looks at six
neighbors on a hexagonal grid and at four or eight on a square one. `Union` is the same code on both.

![The level three times: the view grown by one step, its border, and the walls split into their four pieces](adjacency-light.svg "The view grown by one step and its border, and the walls in pieces, drawn from what `Grow`, `Border` and `Components` return.")
{.plain}

## Maps

The region has replaced the map. What does that cost?

First, allocations. Both sides are sorted, so a set operation walks them once, side by side, as a merge does. It
allocates its result once, at its final size. Take one more region, the cells within two steps of the scout:

```go
near := g.Range(scout, 2) // 13 cells, all of them in seen
```

| | Allocations |
|---|---|
| `seen.Intersection(blast)` | 1 |
| `seen.Intersects(blast)` | 0 |
| `seen.Union(near)`, where `seen` already holds all of `near` | 0 |

The last row allocates nothing, because the answer is `seen` itself. When a result would equal one of the sides,
you get that side back, uncopied.

Then time, against the map. Two overlapping squares of 1 681 cells each, as regions and as maps:

| | Region | Map |
|---|---|---|
| Intersection | 14.6 µs | 55.3 µs |
| `Contains` of one cell | 31.5 ns | 5.9 ns |
| Built from a slice of 1 681 cells | 27 264 bytes | about 55 000 bytes |

The map is faster at a single lookup, five times by the ratio of the two. A hash beats a binary search over 1 681
sorted cells.

The region wins the other two rows. An intersection is one pass over two slices, where the map looks up every cell
and builds a new map for the result. And the region takes half the memory: sixteen bytes a cell and nothing else.

**To look cells up, use a map. To combine them, walk them in order, compare or store them, use a region.** And
where every cell has a value, there is something better than either, an array.

## Arrays

Then the fog gets a memory: a cell once seen stays revealed. That is no longer a set of cells. It is a yes or no
for every cell of the map.

`Layer` gives you one, a second grid over the same cells, with the same indices:

```go
fog := g.Layer[bool]()
for index := range seen.All() {
	fog.Cell(index).Set(true) // 61 of the 135 cells revealed
}
```

Under every grid is an `Array[T, S]` of `container`: one value for every cell, row by row in one slice. `S` is the
integer type of the indices, so a map with short sides can use a smaller one:

```go
small := container.Arr[uint8](geom.Sz[int16](320, 200)) // 64 000 values, indexed by geom.Point[int16]
```

An array is copied as a slice is: the copy shares its values, and `Clone` gives you values of your own. It writes
itself as JSON, its size and then its values row by row, which is what a save file of a map is.

Mind the order, though. An array walks row by row, and a region column by column. Both orders are fixed, and they
are not the same.

![The level with every cell numbered in the order the fog layer walks it, row by row, and the 61 cells the scout has seen filled](fog-light.svg "The fog layer, numbered in the order `fog.All()` walks it.")
{.plain}

## Deques

The map is stored and the scout has seen it. Next it has to cross it, and a search needs a container of its own.

A search from the scout to the goal keeps the cells it has reached and not yet looked past. They are called its
frontier. A breadth-first search takes them from the front and adds new ones at the back, so its frontier is a
queue.

In the searches of the [pathfinding post](../grid-pathfinding/#allocations) that queue is a `Deque[E]`. It takes
and adds at both ends, and goes around in a ring that grows when it is full:

```go
var frontier container.Deque[grid.Index]

frontier.PushBack(scout)
for !frontier.IsEmpty() {
	current, _ := frontier.PopFront()
	// push the neighbors of current not reached yet
}
frontier.Clear() // keeps the ring for the next search
```

The usual queue in Go is a slice: `append` at the back, `queue = queue[1:]` at the front. The room of what was
taken is never used again, so the slice is reallocated as the search goes on.

Compare the two. Ten thousand cells are pushed, and three of every four popped again, after a first search has
grown the storage:

| | Time | Allocations | Bytes |
|---|---|---|---|
| `container.Deque` | 11.7 µs | 0 | 0 |
| `append` and `s[1:]` | 53.4 µs | 10 | 371 328 |

That is why only the first search allocates its queue. Unlike the set and the array, a deque changes in place. Use
it through a pointer and never copy it; `go vet` reports a copy.

The search ends with a path, a list of cells. But a unit should not walk in right angles from cell to cell. Turning
the path into a route it can follow is {{< post "curves" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/11-regions/code), pinned to
`container v1.2.0`, `grid v1.9.0` and `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5. Each timing is
the median of five runs, taken at `container v1.1.1` and `grid v1.7.0`.

