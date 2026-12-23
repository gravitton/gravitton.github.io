---
title: "Pathfinding on grids in Go"
date: 2027-01-12
lastmod: 2027-01-12
slug: grid-pathfinding
draft: true
description: "A scout on a tile map and a goal across it. The fewest steps cost 19, the cheapest path costs 15, and A* finds it in a quarter of the time of Dijkstra, until a cheap tile makes it wrong by 40%."
repository: grid
series: libraries
keywords: ["Go", "pathfinding", "A*", "A star", "Dijkstra", "breadth-first search", "flow field", "grid", "heuristic", "admissible", "game AI"]
---

A scout stands on a tile map, and the goal is across it. Which way does it go?

The map is a grid of tiles, with [`gravitton/grid`](https://github.com/gravitton/grid#readme). `#` is a wall,
`~` rough ground, `S` the scout and `G` the goal:

```go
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
```

Every cell holds a `Tile`, and the grid never learns what a wall is. A search asks a function of yours which cells
it may step on:

```go
type Tile struct {
	Wall bool
	Cost float64
}

walkable := func(cell grid.Cell[Tile]) bool {
	return !cell.Value().Wall
}

g := grid.NewRect[Tile](geom.Sz(15, 9), grid.RectCellScale(17))
scout, goal := paint(g) // (4,4) and (13,2)
```

`paint` is a loop over the rows that sets each tile. Start with the simplest question there is, the fewest steps:

```go
g.PathBreadthFirst(scout, goal, walkable) // 12 cells
```

Twelve cells, both ends included, straight across. Pathfinding is done.

Then the rough ground gets slow. Stepping onto it costs five, and a cost is a second callback:

```go
cost := func(_, next grid.Cell[Tile]) float64 {
	return next.Value().Cost
}
```

The twelve cells go straight through the rough ground, and now they cost 19. The scout wants the cheapest way, not
the shortest:

```go
g.PathUniformCost(scout, goal, walkable, cost) // 16 cells, a cost of 15
```

Four cells longer and four cheaper. The cheapest path climbs around the rough ground, not through it.

**Both are right answers, to different questions**, and the method names the question.

![The map twice, the scout left and the goal right: the path of the fewest steps runs straight through the rough ground, the cheapest path climbs around it](searches-light.svg "The two calls above on the map: 12 cells at a cost of 19 through the rough ground, or 16 cells at a cost of 15 around it.")
{.plain}

## Searches

The cheapest path took 5.4 µs, more than three times as long as the fewest steps. A game asks for one for every
unit. Where does the time go?

Every search spreads out from the start. For each cell it reaches, it keeps where it came from and what it cost to
get there. The searches differ in one thing, which cell they take next:

- **Breadth-first** takes the one the fewest steps away. It ignores cost, so it finds the fewest steps.
- **Uniform cost**, Dijkstra's algorithm, takes the cheapest so far. It finds the cheapest path, and spreads in
  every direction until it has.
- **Greedy best-first** takes the one nearest the goal. It is fast, and its path is not always the shortest.
- **A\*** takes the cost so far and adds a guess at the rest, the distance to the goal. It picks the lowest sum.

A* is the one called `Path`:

```go
g.Path(scout, goal, walkable, cost) // 16 cells, a cost of 15
```

The same cost, by a different path of 16 cells. Where several paths are the cheapest, you get any one of them.

All four on this map, the median of five runs:

| Search | Cells | Cost | µs |
|---|---|---|---|
| `PathBreadthFirst` | 12 | 19 | 1.6 |
| `PathGreedyBestFirst` | 12 | 19 | 0.6 |
| `PathUniformCost` | 16 | 15 | 5.4 |
| `Path` | 16 | 15 | 1.4 |

The guess pulls A* toward the goal, so it does not spread everywhere. It finds the cheapest path in a quarter of
the time of Dijkstra.

That is why `Path` is A*. The cheapest path, found quickly, is what a game wants almost every time. The others have
their own names, for the times it is not.

The guess is what makes A* fast. It is also what can make it wrong.

## Heuristic

Then the game gets roads. A bigger map, `roads`, 40 by 40, where a third of the tiles are road and cost 0.1 a
step:

```go
corner, far := geom.Pt(0, 0), geom.Pt(39, 39)

roads.PathUniformCost(corner, far, walkable, cost) // a cost of 28.7
roads.Path(corner, far, walkable, cost)            // a cost of 40.2
```

A* returns a path 40% costlier than the cheapest. Nothing panics and nothing warns. The answer is a path, and it
is the wrong one.

Why? The guess is the number of steps to the goal, and it must never be higher than what the rest really costs.
While every step costs at least one, it never is.

On a road a step costs a tenth of that. Now the guess is far too high along the roads, and A* gives up on them too
early.

The documentation of `Path` says so in one sentence: a cost below one per step can make the path costlier than the
cheapest.

The fix is yours to make, and it costs nothing. Scale the costs so the cheapest step is one:

```go
tenfold := func(current, next grid.Cell[Tile]) float64 {
	return 10 * cost(current, next)
}

roads.Path(corner, far, walkable, tenfold) // a cost of 287, which is 28.7 at the old costs
```

Every path now costs ten times as much, so the cheapest is still the cheapest, and the guess is low enough again.
Or call `PathUniformCost`, which guesses nothing.

![The 40 by 40 map with its road cells darker and two paths from corner to corner: the path of A* cuts toward the right edge and runs down it, the path of Dijkstra winds down the middle along the roads](cheap-steps-light.svg "The roads above, darker, and what each search returns: `Path` in orange at a cost of 40.2, `PathUniformCost` in blue at 28.7.")
{.plain}

## No path

Then the player clicks a wall. There is no way there, and the search says so with nothing:

```go
wall, outside := geom.Pt(2, 1), geom.Pt(-1, 4)

g.Path(scout, wall, walkable, cost)    // nil, the goal is not walkable
g.Path(scout, outside, walkable, cost) // nil, the goal is not on the grid
```

A goal nothing reaches is `nil` too. A nil callback is no constraint: every cell walkable, every step costing one.

```go
g.Path(scout, goal, nil, nil) // 12 cells
```

A cost can say "never" as well. A step that costs `+Inf` is never taken, so with the rough ground at `+Inf` the
scout still gets its 16 cells, around it.

A negative cost or a NaN has no meaning. With one, a search could go on improving its path and never finish. So it
panics, with an error that `errors.Is` matches to `grid.ErrInvalidCost`.

That is one of [the rules](../gravitton-libraries/#rules) all the libraries share: a degenerate input answers,
and only an argument with no meaning panics.

## Flow fields

Then the game gets thirty units, all heading for the goal. Thirty calls of `Path` are thirty searches of the same
map, mostly over the same cells.

So turn the search around. Search once, from the goal, and keep for every cell the next step toward it. That is a
flow field:

```go
flow := g.Field(goal, walkable, cost) // every cell with a way to the goal

for _, unit := range units {
	next, ok := flow.Next(unit) // the step to take toward the goal
}
```

`Next` is a lookup, so thirty units cost one search and thirty lookups:

| | µs |
|---|---|
| A `Path` per unit | 26.0 |
| One `Field` and a `Next` per unit | 6.2 |

There is a catch. The field was searched from the goal outward, and the units walk toward it. They take every step
backwards. Is their path still the cheapest?

Here it is. The cost is read off the tile stepped onto, so a path adds up the same tiles in either direction, all
but its two ends. The cheapest one way is the cheapest the other way. All thirty units walk a path as cheap as
their own `PathUniformCost`.

It is not when a cost depends on the direction, as on a slope that is cheap downhill. Then the callback has to be
turned around too, and answer for the step from `next` to `current`.

A field knows more than the next step. You can ask it for the `CostTo` a cell, the whole `PathTo` it, or the
`Region` it reached. Every search fills one on the way to its path.

![The map with an arrow in every cell pointing one step toward the goal](flow-light.svg "The field searched from the goal: in every cell, the step `Next` gives.")
{.plain}

## Budgets

A turn-based game asks the other way round. Not how the scout gets to the goal, but where it gets this turn.

`Reachable` stops the search at a budget and returns the field of what it reached:

```go
rough, beyond := scout.Add(geom.Vec(1, 0)), scout.Add(geom.Vec(2, 0))

reach := g.Reachable(scout, 6, walkable, cost) // 56 cells for a cost of 6 or less
reach.CostTo(rough)                           // 5, true: onto the rough ground
reach.CostTo(beyond)                          // false: one cell further costs 10
```

Without a cost, the budget counts steps:

```go
g.Reachable(scout, 6, walkable, nil) // 66 cells, by steps alone
```

The rough ground costs the scout ten cells, by the two counts. A step onto it spends five of the six.

![The map with the cells the scout reaches on a budget of 6, each labelled with its cost, and shaded the cells only a budget of steps reaches, with the rough ground outlined](reach-light.svg "`Reachable` from the scout on a budget of 6. The rough ground is outlined: stepping onto it costs 5, and one cell further is out of reach.")
{.plain}

## Allocations

Then the game pathfinds every frame. What does a search leave behind?

A search needs room to work in: a queue or a heap of the cells to look at next, and a field of what it reached.

The queue is borrowed from a pool, so searches on several goroutines never share one, and only the first search
allocates it. A search that returns a path reuses its field as well, once a search as large has run:

| Map | Path | Allocations |
|---|---|---|
| 15 by 15 | 29 cells | 1 |
| 50 by 50 | 99 cells | 1 |
| 200 by 200 | 399 cells | 1 |

**One allocation, whatever the size of the map: the path itself.** A search that returns its field has to allocate
that field, for the part of the grid it touched.

How does that compare with the other grid pathfinders of Go? The grid has its own
[benchmarks](https://github.com/gravitton/grid/tree/main/docs/benchmarks#readme) of A* against them, on the same
maps, with tests that check every library finds a path as long. Corner to corner on 300 by 300 cells:

| Library | Open | Maze |
|---|---|---|
| `gravitton/grid` | 19 µs, 1 allocation | 747 µs, 1 allocation |
| `anaseto/gruid` | 48 µs, 12 allocations | 896 µs, 20 allocations |
| `kelindar/tile` | 196 µs, 5 allocations | 811 µs, 13 allocations |
| `s0rg/grid` | 31 ms, 359 000 allocations | 2.9 ms, 47 000 allocations |

On short paths another library wins. On maps of 50 by 50 with a wall in the way, `quasilyte/pathing` is the
fastest, and `grid` takes 38 to 65% longer.

It allocates nothing, because it sets limits: a path of at most 56 steps, and a map of at most eight kinds of cell.

The cells a field reached come back as a `Region`, a sorted set that never changes, as from every area query of the
grid. What that set is, and what it costs against a Go map, is {{< post "regions" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/10-grid-pathfinding/code), pinned to
`grid v1.9.0` and `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5. Each timing is the median of five
runs, taken at `grid v1.7.0`. The comparison with the other libraries is from the grid's benchmarks at v1.9.0.

