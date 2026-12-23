---
title: "Polylines and Bézier curves in Go"
date: 2027-01-26
lastmod: 2027-01-26
slug: curves
draft: true
description: "A* returns sixteen cells and four right-angle turns. Rounding the corners saves two cells of walking and clips a wall; here is how to measure both before a unit takes the route."
repository: geometry
series: libraries
keywords: ["Go", "Bézier curve", "polyline", "path smoothing", "curve flattening", "arc length", "path following", "tile path", "geometry"]
---

The scout has a path. The [pathfinding post](../grid-pathfinding/) found it: sixteen cells to the goal, the cheapest
way around the rough ground. Now the scout has to walk it.

The map is the grid of that post, fifteen cells by nine, with [`gravitton/grid`](https://github.com/gravitton/grid#readme).
Here a cell is one unit across, so every length below is in cells:

```go
g := grid.NewRect[Tile](geom.Sz(15, 9), grid.RectCellScale(1))
scout, goal, walls := paint(g) // the two cells, and a box for every wall

path := g.Path(scout, goal, walkable, cost) // 16 cells
```

`paint` fills the grid from the rows of the map and keeps the box of every wall cell. `walkable` and `cost` read the
tile: a wall is not stepped on, and rough ground costs five.

The simplest walk goes from the center of one cell to the center of the next. Those centers are a route:

```go
centers := make([]geom.Point[float64], len(path))
for i, index := range path {
	centers[i] = g.Cell(index).Center()
}

route := geom.PolLn(centers) // 16 points, length 15
```

A `Polyline` from [`gravitton/geometry`](https://github.com/gravitton/geometry#readme) is points in order and
nothing else. It has a length, and a point at any distance along it.

The scout moves at a constant speed, a quarter of a cell a frame:

```go
for at := range route.Every(0.25) { // 61 points, a quarter of a cell apart
	place(at)
}
```

`Every` counts each point from the start of the route, not from the point before, so rounding errors never add up.
The scout reaches the goal on the last frame. Walking is done.

![The series map with the path of cells as a line from the scout to the goal, dotted every quarter of a cell](walk-light.svg "The route through the centers of the cells, and the 61 points `Every(0.25)` places along it.")
{.plain}

## Corners

Then you watch it walk. The scout turns on the spot four times, a right angle each, and looks like a piece on a
board.

The turns are where the route bends. But a route of cells has a point in every cell, most of them on straight
runs. Which are the corners?

```go
corners := route.Simplify(0) // 6 points, length 15
```

`Simplify` drops the points the route can do without: those within a tolerance of the line through the others. At a
tolerance of zero, those are exactly the points on a straight run. Sixteen points become six, the two ends and the
four corners, and the length stays the same.

The classic way to smooth a path of cells is to cut each corner with a small curve. Take the first corner. Start
the turn halfway down the edge before it and end it halfway along the edge after:

```go
corner := corners.Points[1]                    // (4.5,2.5)
before := corner.Lerp(corners.Points[0], 0.5) // (4.5,3.5)
after := corner.Lerp(corners.Points[2], 0.5)  // (6,2.5)

bend := geom.QuadBez(before, corner, after)
```

That is a quadratic Bézier curve. It leaves `before` heading for the corner, and arrives at `after` as if it came
from the corner. In between it bends, and never reaches the corner itself.

But `Every` walks a polyline, not a curve. So the curve is flattened, which means it is replaced by short straight
edges:

```go
bend.Polyline(0.01) // 9 points, within a hundredth of a cell of the curve
```

It gets more points where it bends, and fewer where it is nearly straight.

Now do that at every corner, and join it all into one route. `reach` is how far along each edge a turn starts, and
`AppendPolyline` adds the flattened curve to the points so far:

```go
func rounded(corners geom.Polyline[float64], reach float64) geom.Polyline[float64] {
	points := []geom.Point[float64]{corners.Points[0]}
	for i := 1; i < len(corners.Points)-1; i++ {
		before := corners.Points[i].Lerp(corners.Points[i-1], reach)
		after := corners.Points[i].Lerp(corners.Points[i+1], reach)
		points = geom.QuadBez(before, corners.Points[i], after).AppendPolyline(points, 0.01)
	}
	points = append(points, corners.Points[len(corners.Points)-1])

	return geom.PolLn(points).Simplify(0)
}

wide := rounded(corners, 0.5) // 42 points, length 12.90
```

Two cells shorter, and not a right angle left in it.

![The series map twice: the path simplified to its ends and four ringed corners, and the same path with every corner rounded from half an edge, over the dashed path it cuts short](corners-light.svg "The six points of `Simplify(0)`, and the route rounded from half of each edge, two cells shorter.")
{.plain}

## Clearance

Then the scout gets a body, with a radius of a third of a cell. The pathfinder promised it clear cells. It promised
nothing about a shortcut across a corner. How near does the rounded route come to a wall?

```go
nearest := math.Inf(1)
for at := range wide.Every(0.01) {
	for _, wall := range walls {
		nearest = min(nearest, wall.DistanceTo(at))
	}
}
// 0.13
```

0.13, closer than the scout's own radius. The scout would clip the corner the path was built to go around.

So turn later. Reach from a fifth of each edge instead:

```go
tight := rounded(corners, 0.2) // 34 points, length 14.16, 0.44 from the nearest wall
```

**The tight rounding leaves the scout more room than it needs, and still looks like a turn.** If a route has to be
exact, `Sweep` the body along each edge, and the hit says where it would first touch.

![The series map with the corners rounded from half an edge, dashed, with a ring where it comes nearest a wall, and rounded from a fifth of an edge](clearance-light.svg "The two roundings: from half an edge, dashed, with the point where it comes nearest a wall ringed, and from a fifth.")
{.plain}

## Béziers

The rounded route still follows the cells, because the scout has to. Not everything does.

Then the scout gets a drone, and sends it to the goal. It flies, so rough ground does not slow it down. It flies
low, so a wall still stops it.

Why not one curve straight there? A cubic Bézier runs from the first center to the last with two handles, as a
designer would draw it:

```go
start, end := centers[0], centers[len(centers)-1]
first := geom.CubBez(start, geom.Pt(6.67, 1.33), geom.Pt(10.67, 1.78), end)

for _, wall := range walls {
	for edge := range wall.Edges() {
		first.IntersectionSegment(edge) // (9,2.02) and (8,2.17): through a wall
	}
}
```

The first try crosses a wall twice, and the library says where. Move the handles:

```go
curve := geom.CubBez(start, geom.Pt(9.33, 5.78), geom.Pt(10.67, 3.11), end) // crosses nothing
```

The second curve stays 0.47 from the nearest wall and is 9.51 long, a quarter shorter than even the generous
rounding.

For the scout it would be the wrong route, in a way no intersection reports. 2.02 units of it lie on the rough
ground, which the pathfinder went around on purpose. A curve is geometry. It does not know what a step costs.

**Use a curve where the ground does not matter**: a drone, a projectile, a camera move. Where it does, use the
rounded path.

![The series map with two cubic curves from the scout to the goal: the first dashed, crossing a wall at two dots, the second clear of the walls but over the rough ground](curve-light.svg "The two curves: the first try, dashed, with its two crossings, and the second, clear of the walls and across the rough ground.")
{.plain}

## Parameter

The drone still has to fly at a constant speed, and on a curve that hides a trap.

A Bézier curve is followed by a parameter from zero to one. Half the parameter should be half the way:

```go
curve.PointAt(0.5) // (9.75,4.21), which is 0.565 of the way along
```

It is not. The parameter is not a distance. A drone moved by it speeds up where the handles pull the curve long,
and slows down where they hold it short.

So the curve is flattened first, and the drone follows the polyline:

```go
flat := curve.Polyline(0.01) // 20 edges

flat.PointAt(0.5) // (9.18,4.44), half the length
```

On a polyline, `PointAt` takes a fraction of the length, so half is half. How fine should the curve be flattened?
Measure it:

| Tolerance | Edges | Length |
|---|---|---|
| 0.5 | 3 | 9.4684 |
| 0.1 | 7 | 9.5000 |
| 0.01 | 20 | 9.5077 |
| 0.001 | 54 | 9.5088 |
| `1e-9` | 1 024 | 9.5090 |

A hundredth of a cell is twenty edges, and a length right to the fourth digit. The last row is the limit. A curve
is halved at most ten times, so it never has more than 1 024 edges, however small the tolerance.

![The second curve on the series map twice: with the point at half its parameter and, ringed, the point at half its length, and with the three edges it flattens to within half a cell](parameter-light.svg "Left, `curve.PointAt(0.5)` and, ringed, `flat.PointAt(0.5)`, half the length. Right, `curve.Polyline(0.5)` over the curve.")
{.plain}

## Nearest

The drone follows the flat route at a constant speed, until something knocks it off.

At 0.4 of the way, a collision pushes the drone off the route. It needs to know where to rejoin it:

```go
position := flat.PointAt(0.4).AddXY(0.3, -0.6) // (8.56,4.10)

fraction := flat.NearestFraction(position) // 0.445
flat.PointAt(fraction)                     // (8.68,4.60), 0.51 away
```

`NearestFraction` is `PointAt` the other way around: you give it a point, and it says how far along the route comes
nearest to it. The drone carries on from 0.445, not from where it was hit.

A route can come back the way it went, and then two places are equally near. The first one wins, so a unit on the
way out never jumps to the way back.

## Cost

Then the map fills with units, each with a route. What does a route cost?

| | ns | allocations |
|---|---|---|
| `curve.Polyline(0.01)`, twenty edges | 2 638 | 1 |
| `curve.AppendPolyline(buffer, 0.01)` | 2 586 | 0 |
| The curve against the forty-eight edges of twelve walls | 2 743 | 0 |
| `route.Simplify(0)`, sixteen points | 312 | 1 |
| `flat.PointAt` for each of thirty-eight points | 4 479 | 0 |
| `flat.Every(0.25)`, the same points in one walk | 146 | 0 |

A route is built once, when the path is found, and walked for seconds after. Three microseconds to build it is
nothing.

The last two rows are the ones you pay every frame. `PointAt` walks the route from its start on every call. `Every`
walks it once for all the points, and is thirty times faster.

The third row is why you do not test a curve against ten thousand walls. Ask a [spatial hash](../spatial-hash/)
first, with the box around the curve, `curve.Bounds()`. It gives back the few walls worth the test.

## Not included

There are no splines through a list of points, no Catmull-Rom, no curve fitted to a path automatically, and no
steering.

The library gives the pieces that have one right answer: the flattening, the length, the point at a distance, the
crossing, the nearest fraction. How round a corner should be is up to the game. Only the game knows how wide its
units are.

The scout has its route, and the map is done. But one scout is not a game. A game has hundreds of things that
move, shoot and disappear, and where it keeps them all is {{< post "ecs" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/12-curves/code), pinned to
`geometry v1.27.0` and `grid v1.9.0`, run on an Apple M3 with Go 1.27.5. Each timing is the median of five
runs, taken at `grid v1.7.0`.



