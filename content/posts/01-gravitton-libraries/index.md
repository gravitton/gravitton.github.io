---
title: "What a 2D game needs in Go"
date: 2026-11-03
lastmod: 2026-12-22
slug: gravitton-libraries
draft: false
description: "You set out to write a game and find out what you need along the way: points and vectors, shapes that turn, hexes, a grid, and a path across it. The Go libraries that came out of it."
repository: [geometry, hexagon, grid]
series: libraries
keywords: ["Go", "2D game library", "geometry", "hexagon", "hexagonal grid", "grid", "pathfinding", "field of view", "collision detection", "game engine"]
---

You want to write your own game.

You find a good tutorial, like
[Making Games in Go for Absolute Beginners](https://threedots.tech/post/making-games-in-go/). It uses
[Ebitengine](https://ebitengine.org), so now you do too. A window opens, a sprite moves, and for a while that is
all you need.

Then the doubts come. You did not choose Ebitengine, the tutorial did. Maybe you do not like part of its API.
Maybe you will want [Pixel](https://github.com/gopxl/pixel) one day, or
[raylib-go](https://github.com/gen2brain/raylib-go). You cannot say which is good or bad, because you have only
used one.

So you put a thin layer of your own between the game and the backend. Partly for safety, so no library owns your
game. Partly as an exercise: you want to understand what an engine does, not just call one.

The layer does not stay thin. It turns out to be the engine.

But not all of it belongs in an engine. Some parts are whole subjects of their own, and they need nothing from a
window or a game loop. I like libraries that stand by themselves, so those parts grow up apart, each one built to
serve the game and the engine and usable without either.

[Gravitton](https://github.com/gravitton) is where both live: the libraries now, and the engine built on them
once it is ready. Each library started as something the game needed, and this post walks the same road, one need
at a time.

## Geometry

Something has to move. That takes a position, and a velocity to add to it every frame. Two numbers each.

The obvious type is one struct of two floats. Most math libraries have exactly that, a `Vec2`, and use it for
places and for directions alike. Two things are wrong with it for a game.

It is two ideas in one type. A point is a place, and a vector is a way to get from one place to another. You
can add a vector to a point. Adding two points means nothing, and a `Vec2` lets you. So here each idea has its
own type. A `Vector` carries the math: length, dot, cross, rotation. A `Point` carries the geometry of a place:
the distance to another, the midpoint, the angle between them.

And it is one kind of number. A game has two from its first day. A tile on a map is counted in whole steps, a
position on the screen is not. That would be every type twice, with every method written twice. So the types are
generic over the number: a `Point[int]` is a tile, a `Point[float64]` is a position, and the methods are written
once. What that costs is {{< post "generic-numbers" "the next post" >}}.

Which gives the first two types:

```go
type Point[T Number] struct {
	X T
	Y T
}

type Vector[T Number] struct {
	X T
	Y T
}
```

`Number` is every signed integer and float type, and any type of your own built on one:

```go
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Float interface {
	~float32 | ~float64
}

type Number interface {
	Integer | Float
}
```

And the first frame:

```go
position := geom.Pt(2.0, 7.0)
velocity := geom.Vec(3.0, -2.0)

position = position.Add(velocity) // (5,5)
```

Two numbers and an addition. You could write those types yourself in a minute.

A point is hard to see and harder to hit, so the player becomes a circle. A circle is a center and a radius:

```go
type Circle[T Number] struct {
	Center Point[T]
	Radius T
}
```

Moving it moves one point:

```go
player := geom.Circ(geom.Pt(2.0, 7.0), 1.5)

player = player.Translate(velocity) // center (5,5)
```

Still easy. Then the game gets crates, and a crate is a rectangle.

Most libraries keep a rectangle as two corners, the least and the greatest. That is fine for a rectangle that
stays put. A crate does not. Try to turn two corners, or to move and draw a crate from one point whatever its
size, and the corners are in the way every time.

So a rectangle here is what the circle already was, a center and something around it. The something is a size,
a third idea with a type of its own: a width and a height are neither a place nor a direction.

```go
type Size[T Number] struct {
	Width  T
	Height T
}

type Rectangle[T Number] struct {
	Center Point[T]
	Size   Size[T]
	Angle  float64
}
```

A center, a size and an angle, three exported fields and nothing kept beside them. No corners computed ahead and
stored, nothing to go stale: a plain Go struct you can write as a literal.

Then a crate falls over. A circle turned is the same circle, so this never came up before. Now it is one field:

```go
crate := geom.Rect(geom.Pt(5.0, 5.0), geom.Sz(6.0, 3.0), 0)

crate = crate.Rotate(math.Pi / 6) // corners (3.15,2.2), (8.35,5.2), (6.85,7.8), (1.65,4.8)
```

**Everything is held by its center.** That, and types that are plain structs, was a large part of why this became
a library of its own.

Everything but one. The screen is a rectangle too, and none of this holds for it. It never turns. Its corners are
whole pixels and have to be exact, and a center with a size cannot promise that: half of an odd width is not a
whole number. So the two-corner rectangle stays, under its own name, for what never turns:

```go
type Box[T Number] struct {
	Min Point[T]
	Max Point[T]
}

screen := geom.Bx(geom.Pt(0, 0), geom.Pt(640, 360))
```

A `Box` is the simple case: a screen, a tile, a camera's view, the bounds around any other shape.

```go
crate.Bounds() // the box around the turned crate, (1.65,2.2) to (8.35,7.8)
```

Then a ship: a triangle drawn once around the origin, to be scaled, turned and put somewhere, every frame. Three
operations in a fixed order is one matrix:

```go
ship := geom.Pol([]geom.Point[float64]{{X: 0, Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}})
place := geom.TRSMatrix(5.0, 5.0, math.Pi/2, 2.0, 3.0)

ship.Transform(place) // (8,5), (2,7), (2,3)
```

A circle, a rectangle and a polygon. The game wants to know which of them touch, and it does not want a function
for every pair of kinds. It wants to ask any two shapes. So what is a shape?

```go
type Shape[T Number] interface {
	Bounds() Box[T]
	DistanceTo(point Point[T]) float64
	DistanceSquaredTo(point Point[T]) float64
	Nearest(point Point[T]) Point[T]
	Contains(point Point[T]) bool
	Support(direction Vector[float64]) Point[float64]
}
```

Six questions every kind can answer: the box around it, how far a point is, plain and squared, the nearest point
of it, whether a point is inside, and the farthest point of it in a direction. That is enough to hold them in one
slice and to test any two:

```go
shapes := []geom.Shape[float64]{player, crate, ship.Transform(place)}

geom.Intersects(shapes[0], shapes[1]) // true
```

Look back at the list: points, vectors, three kinds of shape, a rotation, a matrix, an interface over all of it,
and the collisions have only started. **This is the part you did not set out to write.**

You look for a math library. Or you write one, and it keeps growing.
[`gravitton/geometry`](https://github.com/gravitton/geometry#readme) is that library: nine kinds of shape, rays,
lines and curves, and the collisions between them, generic over the number type from its first struct.

It has more posts than any other library here. Three are about the rules it keeps:
{{< post "generic-numbers" "generics over number types" >}},
{{< post "closed-boundaries" "closed boundaries" >}} and
{{< post "fused-multiply-add" "fused multiply-add" >}}. Two are about what a game does with it:
{{< post "collisions" "collision detection" >}} and {{< post "curves" "curves" >}}. All of them are under
[the rules](#rules) and in [the series](#series) below.

![A circle moved by a vector, a rectangle turned about its center, and a triangle scaled, turned and moved by one matrix, each drawn before and after](moving-light.svg "The player moved, the crate turned and the ship placed: each call above, before and after.")
{.plain}

## Hexagons

With the geometry in hand, the game wants a map. A hexagonal one, because
[hexagons are the bestagons](https://www.youtube.com/watch?v=thOifuHs6eY).

It looks like more geometry. It is not. A hexagon on a map is a coordinate, and the questions are about
coordinates: who are my neighbors, how far is that, what is within two steps?

The trick is that a hex has two axes at sixty degrees, not ninety. Count steps along those two and every hex is a
pair of whole numbers. A third axis exists, but it is always the other two negated and summed, so it is worked
out and never kept:

```go
type Hex struct {
	Q int
	R int
}
```

No `T` this time. A step on a map is a whole step, and two plain integers make a struct that compares with `==`
and keys a map. With that, the questions are a call each:

```go
center := hex.Pt(0, 0)

center.Neighbors()                // six of them
center.Range(2)                   // 19 hexes
hex.Pt(3, -1).DistanceTo(center)  // 3
hex.Pt(3, -1).Turn(1)             // (1,2), a sixth of a turn about the center
```

Each of those is a few lines once you know the trick. Finding the trick is the afternoon, unless you read Amit
Patel's [Hexagonal Grids](https://www.redblobgames.com/grids/hexagons/) at Red Blob Games first, the guide every
hex library starts from. This one did too, and it is on the guide's
[list of implementations](https://www.redblobgames.com/grids/hexagons/implementation.html#third-party-other),
under Go.

Then the player points at the map. On squares this is nothing: divide the cursor by the size of a tile, drop the
fraction, and that is the tile. Try it on hexagons. There is no size to divide by that gives a hexagon, and
nothing to floor.

A cursor is not on the center of a hex. It is somewhere between centers, two floats on the same two axes. Which
hex is it in? If dividing and flooring is out, round the two numbers, surely:

```go
cursor := geom.Pt(0.48, 0.3)

hex.Pt(int(math.Round(cursor.X)), int(math.Round(cursor.Y))) // (0,0)
```

That is the wrong hex. Measure it: the cursor is 1.18 from the center of (0,0), and no point of a hexagon is
farther than 1 from its center, the distance to a corner. The cursor is outside the hex the rounding named.

Two rounded numbers pick a cell of a slanted checkerboard, not a hexagon, and near the corners the two disagree.
Rounding to a hex needs the third axis, the hidden one, so a point between centers is a type of its own:

```go
type FractionalHex struct {
	Q float64
	R float64
}
```

Its `Round` rounds all three axes and repairs the one that moved farthest:

```go
hex.FracPt(cursor.X, cursor.Y).Round() // (1,0), whose center is 0.78 away
```

A few lines, and easy to get wrong the first time.

![Seven hexes with a cursor near a corner between three of them, drawn twice: once with the hex that rounding each coordinate alone names, which the cursor lies outside of, and once with the hex Round names, which contains it](cursor-light.svg "The same cursor and the two answers. The dashed cell is everything that rounding each coordinate alone sends to (0,0): a slanted square, not a hexagon.")
{.plain}

Then you try to store the map. A level is rows and columns, an array. Hexes counted along their two axes do not
fill rows and columns. They fill a slanted block.

So the map is stored in one coordinate system and reasoned about in another. Which system is a choice with a
name, pointy tops or flat tops, odd rows shifted or even ones:

```go
type CoordinateSystem int

const (
	Axial CoordinateSystem = iota
	OffsetOddR
	OffsetEvenR
	OffsetOddQ
	OffsetEvenQ
	DoubleWidth
	DoubleHeight
)
```

A game picks one, and everything crosses between it and the axial hex:

```go
hex.OffsetOddR.From(geom.Pt(4, 3)) // column 4 of row 3 is the hex (3,3)
hex.OffsetOddR.To(hex.Pt(3, 3))    // and back: (4,3)
```

![A block of hexes numbered in axial coordinates, which slants, beside the same numbering laid over the columns and rows of an array, which does not](storage-light.svg "The same hex, (3,3), in a block counted along the two axes and in the last column of the last row of an array.")
{.plain}

And a map wants sight. Put walls on a small level, kept in `walls`, a set of hexes, with a scout in the middle and
a goal across it. What can the scout see, six hexes around?

```go
blocked := func(h hex.Hex) bool {
	return walls[h]
}

scout.FieldOfView(6, blocked)       // 66 hexes of the map
scout.HasLineOfSight(goal, blocked) // false: the goal is behind a wall
```

The game says what blocks sight, and the library asks it. Line of sight is computed in integers, so it is exact and
symmetric: if the scout sees a hex, that hex sees the scout.

[`gravitton/hexagon`](https://github.com/gravitton/hexagon#readme) is this arithmetic and nothing else. It knows no
pixels and stores nothing.

It has two posts. {{< post "hex-line-of-sight" "Line of sight on hex grids" >}} is about the last of these
questions, the line that runs exactly between two hexes and a guard who looks one way.
{{< post "hexagonal-grids" "Hexagonal grids" >}} goes back over the rest, from the two axes to a world kept in
chunks. Both are in [the series](#series) below.

![The level laid out in hexes, with its walls, the scout and the goal: the hexes the scout sees within six steps are shaded, the ones behind the walls are not, and the line from the scout to the goal is cut by a wall](seen-light.svg "The level in hexes: the 66 hexes of the map the scout sees within six steps, and the goal behind a wall.")
{.plain}

## Grids

No pixels and no storage: `hexagon` leaves out the two things a map needs most.

Go back to squares for a moment. A grid of squares is easy.

It needs somewhere to keep the map, and what a map keeps is the game's business: a wall, a cost, a unit, a
height. So the type of a tile is the game's, and the grid is generic over it. Not over a number this time, over
anything.

A cell is named by its column and row, and that is a type the game already has:

```go
type Index = geom.Point[int]
```

Not a new struct, the same `Point[int]` that was a tile at the top of this post. Now the level, the same one
the scout stood on, fifteen cells by nine:

```go
type Tile struct {
	wall bool
	cost float64
}

size := geom.Sz(15, 9)
g := grid.NewRect[Tile](size, grid.RectCellScale(17))
```

The cell under the mouse is the division from before, and the grid does it:

```go
mouse := geom.Pt(120.0, 60.0) // in pixels

g.IndexAt(mouse) // (7,3)
```

A path across it is harder, but the algorithm is well known and has been written a thousand times. With some help
you write it in an afternoon:

```go
path := g.Path(scout, goal, walkable, cost) // 16 cells, at a cost of 15
```

`walkable` and `cost` are two small functions of the game's own. Each is handed a `Cell`, a handle on one cell of
the grid with its index, its value and its place in the world:

```go
func walkable(cell grid.Cell[Tile]) bool {
	return !cell.Value().wall
}

func cost(_, next grid.Cell[Tile]) float64 {
	return next.Value().cost
}
```

They read the tile, so the grid never learns what a wall is. Here a step costs one and a step onto rough ground
five, and the path goes around.

![A small level on a grid of squares, with walls and a patch of rough ground, the cell under the mouse outlined and the cheapest path from the scout to the goal going around the rough ground](squares-light.svg "The level on squares: the cell under the mouse, and the path of 16 cells around the rough ground.")
{.plain}

Then you want it on hexes. The cell under the mouse is not a division any more. Neighbors are six, not four or
eight. The storage is the slanted block from above. Most of what you wrote, you write again.

Then flat tops beside pointy ones: a third time. Then an isometric view: a fourth.

But look at what stays the same. The questions do. Which cell is under the mouse, what does it hold, what is next
to it, what can be seen from it, how do I get from here to there. **Four layouts, one set of questions.** That is
one API, and one type:

```go
type Grid[T any] struct {
	cells    container.Array[T, int]
	layout   layout
	topology topology
}
```

Three fields. The cells are the values, one flat array of them. The layout says where a cell is in the world and
which cell is under a point. The topology says which cells are neighbors.

They are private, unlike everything in `geometry`. A point is two numbers and any two numbers are a point. A
grid is state that has to agree with itself, so it is built by a constructor and asked through methods.

And the constructor is the only thing that changes:

```go
grid.NewIsometric[Tile](size, grid.IsometricCellScale(17))
grid.NewHexFlatTop[Tile](size, grid.HexFlatTopCellScale(17))
grid.NewHexPointyTop[Tile](size, grid.HexPointyTopCellScale(17))
```

All three return the same `*Grid[Tile]` that `NewRect` did. There is no hexagonal grid type and no isometric one. A
constructor picks the layout and the topology, and those two fields are the whole difference between a grid of
squares and a grid of hexagons. Every method is written once.

The same mouse is over (8,3) on the isometric grid, (9,3) on the flat-top one and (6,3) on the pointy-top one.
The isometric path is the rectangular one, 16 cells. The flat-top path has 12 cells at a cost of 11 and the
pointy-top one 13 cells at a cost of 12. On the pointy-top grid the scout sees 66 cells, the same hexes
`hexagon` gave above, because the grid uses its sight unchanged.

[`gravitton/grid`](https://github.com/gravitton/grid#readme) is that API. It stores one value of any type per cell,
in one flat array, and builds on `geometry` for its points and shapes and on `hexagon` for its hexagonal
coordinates.

Three posts go further into it: {{< post "grid-layouts" "the layouts" >}}, with the cell under the mouse and
the order to paint the tiles in, {{< post "grid-pathfinding" "pathfinding" >}}, with four searches and the
case where A* is wrong, and {{< post "regions" "regions" >}}, the sets of cells every area query returns. All
of them are in [the series](#series) below.

![The same level on an isometric, a flat-top hexagonal and a pointy-top hexagonal grid, each with the cell under the same mouse outlined and the cheapest path from the scout to the goal](layouts-light.svg "The same level, mouse and call to Path on the three other layouts. Only the constructor differs.")
{.plain}

## Ecosystem

Three libraries for the three big needs. Smaller ones turned up on the way to them.

**Too many pairs.** Testing two shapes is fast. A thousand entities are half a million pairs, every frame. Which
pairs are worth testing is a question for a different structure, and
[`gravitton/spatial`](https://github.com/gravitton/spatial#readme) is the one: {{< post "spatial-hash" "a spatial hash" >}}.

**Sets of cells.** Everything a grid answers about an area, what is seen, what is in reach, is a set of cells, and
the searches under it need a queue. [`gravitton/container`](https://github.com/gravitton/container#readme) holds
the ones the standard library leaves out, and {{< post "regions" "regions" >}} are built on it.

**Tests.** Libraries like these need a great many of them, and a small library wants a small dependency to write
them with. [`gravitton/assert`](https://github.com/gravitton/assert#readme) is generic and strict, and it is what
{{< post "testing" "every test here" >}} is written in.

**Errors.** The standard library has grown here: `%w` in `fmt.Errorf`, then joined errors. What it leaves to you
is one consistent way to put data on an error and get it back out.
[`gravitton/errors`](https://github.com/gravitton/errors#readme) is {{< post "errors" "that way" >}}.

**Entities.** A game is things that move, shoot and disappear, hundreds of them, each with some of the same data
and none with all of it. Where they are kept, and how a system walks only the ones it cares about, is an entity
component system. [`gravitton/ecs`](https://github.com/gravitton/ecs#readme) is one, built on archetypes, and
{{< post "ecs" "it has a post" >}} of its own.

So much for what each library does. Written apart, they are meant to be read together. What do they have in
common?

## Rules

The libraries share a handful of rules. Not every rule fits every library, a set of cells has no floats to round,
but where one applies it is kept the same way everywhere. Each names the posts of this series that measure it:

- **Generic over number types**: one set of `geometry` methods for every integer and float type; `hexagon` and
  `grid` index their cells with integers. What that costs, and the profile that takes it back, is
  {{< post "generic-numbers" "what generics over number types cost in Go" >}}.
- **Closed boundaries within a tolerance**: in `geometry`, a point on the edge of a shape is inside it, and two
  shapes that touch collide. Why, and where the rule is still wrong, is
  {{< post "closed-boundaries" "closed boundaries within a tolerance" >}}.
- **Deterministic across platforms**: the same inputs give the same bits on amd64 and arm64, in `geometry`,
  angles and lengths included, and in the fractional hexes of `hexagon`. So a replay recorded on one machine plays
  the same on another. The instruction that breaks it is {{< post "fused-multiply-add" "fused multiply-add" >}}.
- **No hidden allocations**: the first thing said against Go for games is its garbage collector, and the answer
  is to give it little to collect. A slice result allocates once, at its final size, the documentation states every
  allocation beyond that, and a `Seq` form allocates nothing. The counts are in the posts on
  {{< post "grid-pathfinding" "pathfinding" >}} and {{< post "regions" "regions" >}}, and
  {{< post "testing" "the post on testing" >}} shows the test that pins each of them.
- **Degenerate inputs answer**: a zero-length segment or an empty polygon gives an answer, never a panic. A panic is
  only for an argument with no meaning, and it is an error that `errors.Is` matches, as
  {{< post "errors" "the post on structured errors" >}} shows.

Each library is tested to full coverage, with property checks and fuzz targets, on amd64 and arm64; how is
{{< post "testing" "a post of its own" >}}.

The rules are what the libraries promise. A game cares about what they do every frame.

## Series

After the rules come the parts a game calls every frame, then the map it plays on, the entities that live on it,
and last the libraries all of it is built and tested with:

- {{< post "collisions" "2D collision detection" >}}: contacts, sweeps and raycasts in `geometry`, and why a
  bullet never tunnels through a wall.
- {{< post "spatial-hash" "Spatial hash" >}}: the broad phase, which pairs are worth testing, measured against a
  scan, and a world whose edges meet.
- {{< post "hex-line-of-sight" "Line of sight on hex grids" >}}: what `hexagon` adds to the classic guide, a rule
  of sight with no side to pick.
- {{< post "hexagonal-grids" "Hexagonal grids" >}}: the two axes, the hex under the cursor, seven ways to store
  a map, and a world in chunks.
- {{< post "grid-layouts" "Grid layouts" >}}: how the map above runs on rectangular, isometric and hexagonal
  layouts, the cell under the mouse and the order to paint the tiles in.
- {{< post "grid-pathfinding" "Pathfinding on grids" >}}: A*, Dijkstra, breadth-first and flow fields, and the one
  case where A* is wrong.
- {{< post "regions" "Immutable sorted sets" >}}: the regions under every area query, against a Go map.
- {{< post "curves" "Polylines and Bézier curves" >}}: the route a unit follows along the path above, in
  `geometry`.
- {{< post "ecs" "Entity component system" >}}: where a game keeps everything that moves, in archetypes, and what
  a query over them costs.
- {{< post "errors" "Structured errors" >}} and {{< post "testing" "Testing libraries" >}}: the two smaller
  libraries the rest are built and tested with.
- {{< post "breaking-changes-after-v1" "Breaking changes after v1" >}}: what tagging v1 too early cost, and what
  the engine does instead.

The engine built on all of them gets {{< post "snake" "a series of its own" >}} after this one.

## Installation

```shell
go get github.com/gravitton/geometry
go get github.com/gravitton/hexagon
go get github.com/gravitton/grid
go get github.com/gravitton/spatial
go get github.com/gravitton/container
go get github.com/gravitton/ecs
go get github.com/gravitton/errors
go get github.com/gravitton/assert
```

Each README has the full usage, with figures drawn from what the calls return, and the package documentation is
the reference, for [geometry](https://pkg.go.dev/github.com/gravitton/geometry#section-readme),
[hexagon](https://pkg.go.dev/github.com/gravitton/hexagon#section-readme), [grid](https://pkg.go.dev/github.com/gravitton/grid#section-readme) and
the rest alike.

{{< post "generic-numbers" "The next post" >}} takes the first of the shared rules and measures what generics over
number types cost in Go.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/01-gravitton-libraries/code),
pinned to `geometry v1.27.0`, `hexagon v1.10.0` and `grid v1.9.0`, run on an Apple M3 with Go 1.27.5.
