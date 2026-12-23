---
title: "Grid layouts in Go"
date: 2027-01-05
lastmod: 2027-01-05
slug: grid-layouts
draft: true
description: "One map on a square, an isometric and a hexagonal grid: the same sight and path code on each, the cell under the mouse, and the order to paint the tiles in."
repository: grid
series: libraries
keywords: ["Go", "tile map", "tile picking", "draw order", "isometric grid", "hexagonal grid", "rectangular grid", "field of view", "pathfinding", "generic grid", "game map", "grid"]
---

A scout stands on a small map, and the game asks two things about it. What does the scout see? And how does it
reach the goal?

## Map

The map is fifteen cells by nine, written as text:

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

`#` blocks the way and the view, `~` costs five to cross, `S` is the scout and `G` the goal.

Start with the simplest grid there is, squares.
[`gravitton/grid`](https://github.com/gravitton/grid#readme) stores one value per cell, of any type, and here it is
a tile:

```go
type Tile struct {
	Wall bool
	Cost float64
}

size := geom.Sz(15, 9)
squares := grid.NewRect[Tile](size, grid.RectCellScale(17)) // 17 pixels a cell
scout, goal := paint(squares)                              // (4,4) and (13,2)
```

`paint` is a loop over the rows that sets each tile.

The grid never learns what a wall is. Every question takes a small function that reads the tile, so the game
decides what blocks sight, what blocks walking and what a step costs:

```go
opaque := func(cell grid.Cell[Tile]) bool {
	return cell.Value().Wall
}

walkable := func(cell grid.Cell[Tile]) bool {
	return !cell.Value().Wall
}

cost := func(_, next grid.Cell[Tile]) float64 {
	return next.Value().Cost
}
```

Now both questions:

```go
squares.FieldOfView(scout, 6, opaque)     // 61 cells
squares.Path(scout, goal, walkable, cost) // 16 cells, at a cost of 15
```

The scout sees 61 cells within six, and its path goes around the rough ground rather than through it. The map
works. Grids are done.

![The map on a grid of squares: walls, the rough ground, the cells the scout sees within six shaded, and its cheapest path to the goal around the rough ground](square-light.svg "The map on squares: what the scout sees within six cells, and its path of 16 cells around the rough ground.")
{.plain}

## Layouts

Then the game wants a look. Isometric tiles, the walls drawn as blocks.

Only the constructor changes:

```go
iso := grid.NewIsometric[Tile](size, grid.IsometricPixelCellScale(28))
paint(iso)

iso.FieldOfView(scout, 6, opaque)     // 61 cells
iso.Path(scout, goal, walkable, cost) // 16 cells, at a cost of 15
```

The same answers, and that is not a coincidence. An isometric grid is the same square lattice drawn as diamonds:
the same neighbors, the same distances, the same sight. Only where a cell is drawn differs, so a game can switch
between the two views without touching its rules.

Then the game wants hexagons:

```go
hexes := grid.NewHexPointyTop[Tile](size, grid.HexPointyTopCellScale(17))
paint(hexes)

hexes.FieldOfView(scout, 6, opaque)     // 66 cells
hexes.Path(scout, goal, walkable, cost) // 13 cells, at a cost of 12
```

The scout sees more and walks shorter. Six neighbors cut the corners that four cannot, so the path is three cells
shorter and costs 12 instead of 15.

Sight follows one rule on all three. It runs in a straight line between the centers of two cells, and a wall the
line passes through blocks it. Where the line passes exactly through a corner, it takes both cells beside the
corner to block.

So on squares, a diagonal row of walls hides what is behind it, and the corner of a single wall does not. On hexes
it is the rule of [line of sight on hex grids](../hex-line-of-sight/#rule), unchanged.

**If the scout sees a cell, that cell sees the scout.** The map has 15 006 pairs of open cells, counted in both
directions, and it holds for every one of them on all three layouts.

![The map on an isometric and a pointy-top grid: on each, the cells the scout sees within six shaded and its cheapest path to the goal around the rough ground](layouts-light.svg "The same map, rules and calls on diamonds and on hexagons: what the scout sees, and its path to the goal.")
{.plain}

## Picking

Then the player clicks. Which cell is under the mouse?

```go
mouse := geom.Pt(120.0, 60.0) // in pixels

iso.IndexAt(mouse) // (4,4)
```

That is the scout's cell. `CellAt` gives the cell itself, with the polygon to outline and the center to draw a unit
at:

```go
cell := iso.CellAt(mouse)

cell.Polygon().Contains(mouse) // true
cell.Center()                  // (126,63)
```

On squares this is a division. On diamonds and hexagons it is where hand-written code goes wrong, by one cell along
every slanted edge.

So check it. Take the box around each grid, and ask about every point in it, a unit apart:

| Layout | Bounds | Points in a cell | In none | Outside the polygon of their cell |
|---|---|---|---|---|
| `grid.NewRect` | 255 by 153 | 39 015 | 0 | 0 |
| `grid.NewIsometric` | 336 by 168 | 26 460 | 29 988 | 0 |
| `grid.NewHexPointyTop` | 264 by 137 | 33 776 | 2 255 | 0 |

**The cell `IndexAt` names is always the cell whose polygon holds the point.** So the cell you click is the cell
you see.

A point exactly on an edge goes to the same side in every cell, so the cells leave no gap and never overlap. And
the center of each of the 135 cells picks that cell.

And the points in no cell? More than half the box around an isometric map is its empty corners. There `IndexAt`
gives an index off the grid, which `Contains` rejects. It does not give the nearest cell.

One call costs three nanoseconds on squares and diamonds and five on hexagons.

![The isometric and the pointy-top grid with a dot at regular points of the box around each, coloured by the cell IndexAt names for it, every dot inside the polygon of its cell and none in the empty corners of the isometric box; the cell under the mouse outlined](picking-light.svg "Points across each grid, coloured by the cell `IndexAt` names: every point inside that cell's polygon, and the corners of the isometric box in no cell.")
{.plain}

## Draw order

Then the walls get height. A wall drawn as a block covers part of the cell behind it, so the cell behind has to be
painted first. Which cell is behind depends on the layout, and the grid knows:

```go
viewport := geom.BoxFromMin(geom.Pt(0.0, 0.0), geom.Sz(168.0, 84.0)) // the top-left quarter

for cell := range iso.DrawOrder(viewport) { // a zero box is the whole grid
	draw(cell.Polygon(), cell.Value())
}
```

| Layout | Order | First four cells | In view of the top-left quarter |
|---|---|---|---|
| `grid.NewRect` | row by row | `(0,0) (1,0) (2,0) (3,0)` | 40 of 135 |
| `grid.NewIsometric` | by depth, column plus row | `(0,0) (0,1) (1,0) (0,2)` | 56 of 135 |
| `grid.NewHexPointyTop` | row by row | `(0,0) (1,0) (2,0) (3,0)` | 40 of 135 |

You get only the cells in view, those partly in view included. So a map of a million tiles costs what the screen
shows. A walk allocates three times, however many cells it yields.

This is the one place where the rectangular and the isometric grid part: the same cells and the same rules, painted
in a different order.

![The rectangular and the isometric grid, the cells DrawOrder yields for the top-left quarter of each shaded and the first four numbered in the order they are drawn](order-light.svg "`DrawOrder` on the top-left quarter: row by row on squares, by depth on diamonds, with the first four cells numbered.")
{.plain}

## Cost

Then the map fills with scouts, and each asks its two questions every frame. What do they cost, on the map above?

| Layout | `FieldOfView` | `FieldOfViewSeq` | `Path` |
|---|---|---|---|
| `grid.NewRect` | 1.9 µs, 2 allocations | 2.0 µs, 1 allocation | 1.4 µs, 1 allocation |
| `grid.NewIsometric` | 1.9 µs, 2 allocations | 2.0 µs, 1 allocation | 1.4 µs, 1 allocation |
| `grid.NewHexPointyTop` | 3.1 µs, 3 allocations | 2.2 µs, 1 allocation | 1.6 µs, 1 allocation |

`FieldOfView` returns a `Region`, a sorted set of cells, and has to allocate it. The `Seq` form yields the cells
one by one as it finds them. It allocates only a buffer to work in, and not even that where no cell can block.

Three layouts, and the rows barely differ. They are not three types behind an interface, and that is on purpose.

An interface would be the easy way: a `Layout` with `Neighbors`, `Distance` and `Center`, and a type for each
layout. But every search visits the neighbors of a cell through a callback. A callback passed through an interface
goes on the heap, on every call.

So the grid keeps its layout as a plain value and switches on it. Everything built on the neighbors is written
once, for all three.

How does that compare with the other grids of Go? The grid has its own
[benchmarks](https://github.com/gravitton/grid/tree/main/docs/benchmarks#readme) against them. They time the field
of view sixteen steps around a cell, on a map of 300 by 300. A test beside them checks that all of them see the
same cells in the open:

| Library | Open | Maze |
|---|---|---|
| `gravitton/grid` | 13 µs, 1 allocation | 21 µs, 2 allocations |
| `gravitton/grid`, `FieldOfViewSeq` | 13 µs, 1 allocation | 16 µs, 1 allocation |
| `anaseto/gruid` | 15 µs, none | 1.5 µs, none |
| `s0rg/grid` | 16 µs, none | 9.9 µs, none |

In the open, `grid` is the fastest. In a maze, `anaseto/gruid` is fourteen times faster. It walks only what is in
sight, and in a maze that is one corridor. `grid` is not that cheap where nearly everything is hidden.

`Path` allocates once, for the path it returns. Everything else a search needs, it borrows from a pool and gives
back. What a `Region` is, and what it costs against a Go map, is {{< post "regions" "a post of its own" >}}.

A few microseconds a scout, on any of the three. But not every map is one grid.

## Hexagons

Then the map grows without end. A grid needs a size, and this world has none. Its hexes are kept [in
chunks](../hexagonal-grids/#chunks), a slice of tiles for each, with no grid around them.

It still has to be drawn. The hexes come from their own library,
[`gravitton/hexagon`](https://github.com/gravitton/hexagon#readme). A `hex.Hex` knows its neighbors, its distances
and its line of sight, and nothing about where it is on the screen.

`grid` can say where, without storing anything. A `HexLayout` gives the place of a hex, and the hex at a place.
Take a hex far off the map above, twenty columns out:

```go
far := hex.Pt(20, 5)
layout := grid.NewHexPointyTopLayout(grid.HexPointyTopCellScale(17), hex.Axial)

layout.Center(far.Point())                           // (382.5,73.61)
hex.Axial.From(layout.IndexAt(geom.Pt(380.0, 75.0))) // (20,5), the hex under the mouse
```

It is the same layout `hexes` has inside. Give it the scale and the coordinate system of that grid, move it to the
center of the first cell, and it places all 135 cells where the grid does.

The scout now sees and walks on any of the three layouts. But `Path` is one of four searches, and it is right only
as long as no step costs less than one. {{< post "grid-pathfinding" "The next post" >}} is about the four, and the
case where A* is wrong.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/09-grid-layouts/code), pinned to
`grid v1.9.0`, `geometry v1.27.0` and `hexagon v1.10.0`, run on an Apple M3 with Go 1.27.5. Each timing is the
median of five runs, taken at `grid v1.7.0` and `hexagon v1.9.2`. The comparison with the other libraries is from
the grid's benchmarks at v1.9.0.

