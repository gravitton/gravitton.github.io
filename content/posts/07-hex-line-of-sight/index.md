---
title: "Line of sight and field of view on hex grids in Go"
date: 2026-12-15
lastmod: 2026-12-15
slug: hex-line-of-sight
draft: false
description: "Everyone who builds a hex grid starts from the same guide. Here is what turned up when it became a library: sight that walking a line gets wrong one time in thirty, and a field of view twenty times faster than asking."
repository: hexagon
keywords: ["Go", "hexagonal grid", "hex grid", "line of sight", "field of view", "shadowcasting", "axial coordinates", "offset coordinates", "Red Blob Games", "hexagon"]
---

Anyone who has written hex grid code has read Amit Patel's
[Hexagonal Grids](https://www.redblobgames.com/grids/hexagons/) on Red Blob Games. It is the canonical reference,
and this post does not retell it: coordinates, neighbors, distances, rings and line drawing are all there, explained
better than I could. [`gravitton/hexagon`](https://github.com/gravitton/hexagon) started as that guide written in
Go. This post is about what turned up after, when the formulas became a library other code depends on.

## Seven coordinate systems, and the way back

The guide describes axial, cube, offset and doubled coordinates and gives the formula from each to each. A library
has to give the way back too, for every system, and promise it loses nothing. `hexagon` stores axial `q` and `r`,
derives `s`, and converts through one type:

```go
index := hex.OffsetOddR.To(h)   // the column and row in a grid stored as rows
h = hex.OffsetOddR.From(index)  // and back
```

The promise is a test, not a comment. Out of the 7 651 hexes within 50 of the origin, through every system and
back:

| System | Hexes lost |
|---|---|
| `Axial` | 0 |
| `OffsetOddR`, `OffsetEvenR` | 0 |
| `OffsetOddQ`, `OffsetEvenQ` | 0 |
| `DoubleWidth`, `DoubleHeight` | 0 |

The more interesting test derives every table of neighbor offsets from the directions and the conversion, instead
of trusting the six hand-written ones. If someone reorders the directions, the tables cannot drift out of sync
with them, because the test rebuilds them.

## Sight is not a line drawing

The usual way to ask whether one hex sees another is to draw the line between them, the way the guide draws lines,
and check whether any hex on it is a wall. It is short and it looks right. It is also a different question: a line
drawing picks one hex per step by rounding, and sight is about the segment between the two centers.

They disagree. On a map with walls on a fifth of the hexes, out of 153 272 ordered pairs, the two answers differ for
5 344, one pair in thirty. Both directions happen:

| | Pairs |
|---|---|
| Seen by walking the line, hidden by the segment | 3 420 |
| Hidden by walking the line, seen by the segment | 1 924 |

The first kind is a wall the drawing steps around. From `(0,0)` to `(3,1)` the line is
`(0,0) (1,0) (1,1) (2,1) (3,1)`, and it never visits `(2,0)`, but the segment between the centers clips that hex.
A wall there hides the target, and the line walk sees straight through it.

The second kind is worse, because it breaks a symmetry nobody would think to test. From `(0,0)` to `(2,2)` the
segment runs exactly along the edge between `(1,0)` and `(0,1)`. The line drawing is nudged off that edge, as the
guide recommends, so it has to pick one of the two:

```go
// one wall at a time, from (0,0) to (2,2)
wall at (1,1): walking the line false, HasLineOfSight false
wall at (1,0): walking the line true,  HasLineOfSight true
wall at (0,1): walking the line false, HasLineOfSight true
```

Two walls that are mirror images of each other across the line give different answers. A player standing behind
one sees the target; behind the other, they do not.

![Three maps with one wall each: a wall the line steps past hides the target from the segment but not from the walk along the line, and of two walls beside the edge the segment runs along, the wall the line walks into hides the target from the walk but not from the segment](walk-light.svg "A wall at `(2,0)` toward `(3,1)`, then walls at `(1,0)` and `(0,1)` toward `(2,2)`, drawn from what `LineTo` and `HasLineOfSight` return.")
{.plain}

`HasLineOfSight` tests the segment itself, in integers: a wall it passes through blocks it, a wall it only touches
at a corner does not, and along an edge it takes both hexes beside the edge to block. The rule reads the same from
either end, so two hexes always see each other or neither does, and nothing in it depends on which way a tie was
nudged.

![Three cases of a line of sight from the same hex: through a blocking hex is hidden, along an edge beside one blocking hex is seen, along an edge between two blocking hexes is hidden](sight-light.svg "The three cases of the rule, drawn from `HasLineOfSight`. The third map has walls at both `(1,0)` and `(0,1)`, which the single-wall list above does not.")
{.plain}

The corner is the same one the [spatial hash](../spatial-hash/) of the previous post meets when it walks a segment
through its cells, and the two take opposite choices: the hash visits a grazed cell, because a candidate it skips
is a collision missed, and sight ignores a grazed wall, because a wall touched at one point hides nothing behind
it. Each choice is the one its question needs, and each is written down where a caller looks.

## A field of view in one sweep

A field of view is every hex within a radius that the center sees. The obvious implementation asks
`HasLineOfSight` once per hex, and each question walks a line, so for a radius of 40 behind scattered walls:

| | Time on an Apple M3 |
|---|---|
| `HasLineOfSight` for each of the 4 921 hexes | about 1 000 µs |
| `FieldOfViewSeq`, one sweep | 48 µs |

`FieldOfView` is a shadow cast. It sweeps outward ring by ring, a wedge between two axes at a time, and keeps the
shadows of the rings before as sorted arcs. A hex whose arc lies inside a shadow is never asked about; every other
hex is asked once. The arcs are pairs of integer vectors compared by their cross product, so the sweep needs no
floating point.

The part that took the most work is that it agrees with `HasLineOfSight` exactly, not approximately. On the map
above, the sweep and the hex-by-hex answer find the same 1 098 hexes. Three rules keep it that way: an arc is open,
so two arcs that only meet at a point stay apart; two hexes of one ring beside an edge join their shadows only when
both block; and a hex on an axis is hidden only by another on the same axis. A fuzz target checks the sweep against
the line of sight for every hex of random maps.

![The ten rings nearest the center of the map: walls scattered on one hex in twelve, and the hexes the sweep sees fanning out from the center between the shadows the walls cast](sweep-light.svg "The middle of the map of the table, drawn from what `FieldOfView(40, blocked)` returns: within ten rings of the center, 243 of 330 hexes are seen. The generator checks all 1 098 hexes the sweep sees out of 4 921 against `HasLineOfSight`, and stops if any disagrees.")
{.plain}

It allocates one buffer for its shadows per call, sized from the radius. Why that size is always enough is proven
in a comment above the code that makes it, and a test pins that it never needs a second one on maps built to be the
worst case.

## Cones that stay exact

A guard does not see all around. `Sector` is a cone of hexes, measured in sixth-turns rather than radians:

```go
cone := guard.Sector(6, hex.QPlus, 2) // two sixth-turns wide, one either side of the direction
```

Sixth-turns are not a limitation chosen for convenience. Only a multiple of 30° either side of a direction puts both
borders of the cone on lines through hex centers, so only then does the cone stay exact in integers and
symmetric about its axis. A caller with an angle rounds it to turns, where the rounding is visible.
`SectorContains` answers whether one hex is in the cone without walking it, and `FieldOfViewSector` sweeps only the
cone, so a guard facing one way does not pay for the hexes behind it.

![The cone of radius 6 two sixth-turns wide and the cone one sixth-turn wide, each with its two borders drawn as lines that pass through the centers of the hexes along them](cone-light.svg "The call above and its narrower sibling, drawn from what `Sector` returns. Both pairs of borders run through hex centers, which is what keeps the cone exact.")
{.plain}

## A world in chunks

A hexagon tiles the plane, and so does a hexagon of hexagons: the ranges of one radius, laid side by side, cover
every hex exactly once. That makes the range the natural chunk of a large map, and the chunks a hex grid of their
own:

```go
h.Chunk(8)       // the chunk holding h, as a hex of the coarser grid
h.ChunkIndex(8)  // its slot in a slice of hex.RangeLen(8), the same in every chunk
h.ChunkLocal(8)  // h from the center of its chunk
```

The 7 651 hexes within 50 of the origin fall into 43 chunks of radius 8, 25 of them whole, and take 7 651
different pairs of chunk and slot; every one is found again from its pair. All of it is integer arithmetic, with
no table and no search, so a world keeps a slice of 217 tiles per chunk in a `map[hex.Hex][]Tile` and reads any
hex in two steps.

The same three methods are a map that wraps around. A map of one radius is one chunk repeated over the plane: a
unit that steps off `(8,0)` to `(9,0)` is at `(-8,8)`, on the far side, and `ChunkIndex` reads its tile from the
one slice without the caller wrapping anything. Sight and distance across the seam are the caller's to define;
the storage is not.

## Built to be built on

Two smaller things, the kind that only matter once something is built on the library:

- **Walks allocate nothing.** Every traversal has an iterator form, `RangeSeq`, `RingSeq`, `SpiralSeq`,
  `LineToSeq`, `FieldOfViewSeq`. `Range(10)` allocates its slice once, at its exact size; ranging `RangeSeq(10)`
  allocates nothing.
- **Rounding is the same everywhere.** `FractionalHex.Round` compares differences and multiplies nothing, and
  interpolation goes through `geom.Lerp`, which rounds every product before adding it. A fractional hex rounds to
  the same hex on every machine, which is [the same bits](../fused-multiply-add/) applied to hexes.

## What it leaves out

The library is the coordinate math and nothing else. Where a hex is drawn, what it holds and how to path across a
map of them belong to [`gravitton/grid`](https://github.com/gravitton/grid), which uses `hexagon` for its hexagonal
layouts; {{< post "grid-layouts" "the next post" >}} shows them next to squares. Keeping them out keeps a
`hex.Hex` two integers that compare with `==` and work as a map key.

## What the guide leaves to you

The guide gets you to a working hex grid. What it cannot give you is the part that only shows at scale: a sight rule
that agrees with itself, and a field of view that agrees with the sight rule and costs one sweep. Both are in the
library, with tests that hold them to it.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/07-hex-line-of-sight/code), pinned to
`hexagon v1.9.2`, run on an Apple M3 with Go 1.27.5.
