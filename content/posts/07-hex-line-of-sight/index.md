---
title: "Line of sight on hex grids in Go"
date: 2026-12-15
lastmod: 2026-12-15
slug: hex-line-of-sight
draft: false
description: "A guard on a hex map, an intruder, and the question of whether one sees the other. Walking a line gets it wrong one time in thirty; a field of view as one sweep is twenty times faster than asking hex by hex."
repository: hexagon
keywords: ["Go", "hexagonal grid", "hex grid", "line of sight", "field of view", "shadowcasting", "axial coordinates", "offset coordinates", "Red Blob Games", "hexagon"]
---

A guard stands on a hex map, and an intruder is three hexes away. Does the guard see them?

The map is on hexagons, with [`gravitton/hexagon`](https://github.com/gravitton/hexagon#readme), built from Amit
Patel's guide [Hexagonal Grids](https://www.redblobgames.com/grids/hexagons/) at Red Blob Games. The guide has an
answer for this too.

## Sight

The guide answers with a line. Draw it from one hex to the other and look at what it crosses:

```go
guard, intruder := hex.Pt(0, 0), hex.Pt(3, 1)

guard.LineTo(intruder) // (0,0) (1,0) (1,1) (2,1) (3,1)
```

A wall is a hex that a `blocked` function says is one. If any hex between the two ends is a wall, the guard sees
nothing:

```go
func seenAlong(a, b hex.Hex, blocked func(hex.Hex) bool) bool {
	line := a.LineTo(b)
	for _, h := range line[1 : len(line)-1] {
		if blocked(h) {
			return false
		}
	}

	return true
}
```

Put a wall at `(1,1)` and the intruder is hidden. Take it away and they are seen:

```go
among := func(walls ...hex.Hex) func(hex.Hex) bool {
	return func(h hex.Hex) bool {
		return slices.Contains(walls, h)
	}
}

seenAlong(guard, intruder, among(hex.Pt(1, 1))) // false
seenAlong(guard, intruder, among())             // true
```

It is short, it looks right, and sight is done.

![Two copies of a small hex map with the guard and the intruder three hexes apart and the hexes of the line between them outlined: with a wall on the line the segment is dashed and the intruder hidden, without it the segment is solid and the intruder seen](line-light.svg "The guard, the intruder and the hexes `LineTo` walks between them, with the wall at `(1,1)` and without it.")
{.plain}

## Edges

But the line picks one hex per step by rounding, and sight is about the segment between the two centers. Are they
the same question?

Move the wall to `(2,0)`. The line never visits it, so the walk sees the intruder. The segment between the centers
clips that hex, so it should not:

```go
seenAlong(guard, intruder, among(hex.Pt(2, 0)))     // true
guard.HasLineOfSight(intruder, among(hex.Pt(2, 0))) // false
```

`HasLineOfSight` tests the segment itself. The line stepped around the wall, and the wall hides the target.

Then a line runs exactly between two hexes. From `(0,0)` to `(2,2)` the segment follows the edge that `(1,0)` and
`(0,1)` share.

The guide nudges its line off such an edge, so the line has to pick a side. It picks the same side on every
machine, since the interpolation under it [rounds every product](../fused-multiply-add/#rounding), but it still
picks one.

Put a wall on one side of that edge, then on the other, and ask both ways:

```go
target := hex.Pt(2, 2)

seenAlong(guard, target, among(hex.Pt(1, 0)))     // true
guard.HasLineOfSight(target, among(hex.Pt(1, 0))) // true

seenAlong(guard, target, among(hex.Pt(0, 1)))     // false
guard.HasLineOfSight(target, among(hex.Pt(0, 1))) // true
```

Two walls that are mirror images of each other across the line give the walk different answers. Behind one, the
guard sees the target; behind the other, not. The segment sees past either.

![Three maps with one wall each: a wall the line steps past hides the target from the segment but not from the walk along the line, and of two walls beside the edge the segment runs along, the wall the line walks into hides the target from the walk but not from the segment](walk-light.svg "A wall at `(2,0)` toward `(3,1)`, then walls at `(1,0)` and `(0,1)` toward `(2,2)`, drawn from what `LineTo` and `HasLineOfSight` return.")
{.plain}

## Rule

A game wants sight it can reason about. Mirror the walls and what is seen should mirror too.

`HasLineOfSight` keeps to a rule in integers, not to a walk:

- a wall the segment passes through blocks it;
- a wall it only touches at a corner does not;
- along an edge, it takes both hexes beside the edge to block.

So the target at `(2,2)` is seen past either wall beside the edge, and hidden behind both:

```go
guard.HasLineOfSight(target, among(hex.Pt(1, 0), hex.Pt(0, 1))) // false
```

**The rule has no side to pick, so mirrored walls give mirrored answers.**

The corner is the one the [spatial hash](../spatial-hash/#sight) of the previous post meets when it walks a segment
through its cells, and the two take opposite choices. The hash visits a grazed cell, because a candidate it skips is
a collision missed. Sight ignores a grazed wall, because a wall touched at one point hides nothing behind it.

![Three cases of a line of sight from the same hex: through a blocking hex is hidden, along an edge beside one blocking hex is seen, along an edge between two blocking hexes is hidden](sight-light.svg "The three cases of the rule, drawn from `HasLineOfSight`.")
{.plain}

How often does the rule matter? On a map with walls on a fifth of the hexes there are 153 272 ordered pairs of open
hexes. The two answers differ for 5 344 of them, one pair in 29.

They differ both ways: in 3 420 the walk sees what the segment hides, in 1 924 the segment sees what the walk
hides.

Seen from the other end, nothing changes:

```go
guard.HasLineOfSight(intruder, among(hex.Pt(2, 0))) // false
intruder.HasLineOfSight(guard, among(hex.Pt(2, 0))) // false
```

That much the walk keeps too. Of the 153 272 pairs, none sees one way and not the other, by either answer. What
the walk breaks is the mirror.

## View

Now the guard wants everything it sees at once. Give it a more open map to look across, walls on one hex in twelve,
kept in `walls`, a `map[hex.Hex]bool`, and ask `HasLineOfSight` once per hex:

```go
blocked := func(h hex.Hex) bool {
	return walls[h]
}

seen := 0
for h := range guard.SpiralSeq(40) {
	if guard.HasLineOfSight(h, blocked) {
		seen++
	}
}
```

Each question walks a line, and a radius of 40 is 4 921 questions. `FieldOfView` answers all of them in one call:

```go
guard.FieldOfView(40, blocked) // 1 098 hexes
```

The two ways by radius, the one call ranged as its iterator, `FieldOfViewSeq`:

| Radius | Hexes | Seen | `HasLineOfSight` per hex, µs | `FieldOfViewSeq`, µs |
|---|---|---|---|---|
| 5 | 91 | 80 | 4.0 | 1.6 |
| 10 | 331 | 256 | 27.5 | 5.6 |
| 20 | 1 261 | 666 | 194 | 18.4 |
| 40 | 4 921 | 1 098 | 1 160 | 50.8 |
| 80 | 19 441 | 1 181 | 5 230 | 133 |

Asking hex by hex pays for every hex in range, and each question walks a longer line the farther it reaches. The
sweep pays mostly for what it sees, and past forty rings the walls hide nearly everything new.

At a radius of 40 it is about twenty times faster, a ratio of the two columns, and at 80 about forty.

It is a shadow cast. It sweeps outward ring by ring, a wedge between two axes at a time, and keeps the shadows of
the rings before as sorted arcs. A hex whose arc lies inside a shadow is never asked about; every other hex is asked
once.

The arcs are pairs of integer vectors compared by their cross product, so the sweep needs no floating point.

Faster would be worth little if it were different. **The sweep and the hex-by-hex answer find the same 1 098
hexes.** Its shadows keep the rule of the line: two that meet only at a point stay apart, and two beside an edge
join only when both hexes block.

A fuzz target checks the sweep against the line of sight for every hex of random maps. The sweep allocates one
buffer for its shadows per call, sized from the radius, and a test pins that it never needs a second.

![The ten rings nearest the center of the map: walls scattered on one hex in twelve, and the hexes the sweep sees fanning out from the center between the shadows the walls cast](sweep-light.svg "The middle of the map above, drawn from what `FieldOfView(40, blocked)` returns: within ten rings of the guard, 243 of 330 hexes are seen. The generator checks all 1 098 hexes the sweep sees out of 4 921 against `HasLineOfSight`, and stops if any disagrees.")
{.plain}

## Cones

A guard does not see all around. It faces one way.

What lies in front of it is a cone of hexes, a `Sector`, measured in sixth-turns rather than radians:

```go
guard.Sector(6, hex.QPlus, 2) // 48 hexes, two sixth-turns wide, one either side of the direction
```

Why sixth-turns? Only a multiple of 30° either side of a direction puts both borders of the cone on lines through
hex centers. Only then does the cone stay exact in integers and symmetric about its axis. A cone you have in degrees
is yours to round to sixth-turns first, in your own code, where the rounding can be seen.

![The cone of radius 6 two sixth-turns wide and the cone one sixth-turn wide, each with its two borders drawn as lines that pass through the centers of the hexes along them](cone-light.svg "The call above and its narrower sibling, drawn from what `Sector` returns. Both pairs of borders run through hex centers, which is what keeps the cone exact.")
{.plain}

Is something in front of the guard at all? That is a question about one hex, and no reason to walk 48:

```go
ahead, behind := guard.Neighbor(hex.QPlus), guard.Neighbor(hex.QMinus)

guard.SectorContains(6, hex.QPlus, 2, ahead)  // true
guard.SectorContains(6, hex.QPlus, 2, behind) // false
```

And what does it see there? The sweep of the section before, over the cone alone, so a guard facing one way does
not pay for the hexes behind it:

```go
guard.FieldOfViewSector(6, hex.QPlus, 2, among(ahead)) // 31 of the 48 hexes, past a wall straight ahead
```

## Chunks

Then the intruder flees, and the map grows past one screen. A large world is stored in pieces.

A hexagon tiles the plane, and so does a hexagon of hexagons: the ranges of one radius, laid side by side, cover
every hex exactly once. That makes the range the natural chunk, and the chunks a hex grid of their own:

```go
fled := hex.Pt(20, 5)

fled.Chunk(8)      // (1,1), the chunk holding it, as a hex of the coarser grid
fled.ChunkIndex(8) // 91, its slot in a slice of hex.RangeLen(8), the same in every chunk
fled.ChunkLocal(8) // (-5,4), from the center of its chunk
```

The 7 651 hexes within 50 of the origin fall into 43 chunks of radius 8, 25 of them whole. They take 7 651
different pairs of chunk and slot, and every one is found again from its pair.

All of it is integer arithmetic, with no table and no search. A world keeps a slice of 217 tiles per chunk, the
`RangeLen(8)`, in a `map[hex.Hex][]Tile`, and reads any hex in two steps.

The same three methods are a map that wraps around. A map of one radius is one chunk repeated over the plane:

```go
edge := hex.Pt(8, 0)
step := edge.Add(hex.Pt(1, 0)) // (9,0)

step.ChunkLocal(8) // (-8,8), on the far side
step.ChunkIndex(8) // 17
```

A unit that steps off the edge is on the far side, and `ChunkIndex` reads its tile from the one slice without you
wrapping anything. Sight and distance across the seam are yours to define; the storage is not.

![A stretch of the map tiled with hexagonal chunks of radius 8, the chunk holding the fled intruder outlined with the intruder and the center of the chunk marked, and beside it one chunk as a map that wraps, with a step past its edge landing on the far side](chunks-light.svg "The fled intruder in its chunk, `(-5,4)` from the center, and a map of radius 8 that wraps: the step past `(8,0)` is read at `(-8,8)`, drawn from what `Chunk` and `ChunkLocal` return.")
{.plain}

## Not included

Sight is done, this time by a rule and not by a walk, and the world is stored. There the library stops, at the
coordinate math. Where a hex is drawn, what it holds and how to path across a map of them belong to
[`gravitton/grid`](https://github.com/gravitton/grid#readme), which uses `hexagon` for its hexagonal layouts.

Keeping them out keeps a `hex.Hex` two integers that compare with `==` and work as a map key.

The map the guard stands on is a grid, and it can be drawn as squares, isometric tiles or these hexes.
{{< post "grid-layouts" "The next post" >}} shows them side by side.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/07-hex-line-of-sight/code),
pinned to `hexagon v1.9.2`, run on an Apple M3 with Go 1.27.5; each timing is the median of five runs.
