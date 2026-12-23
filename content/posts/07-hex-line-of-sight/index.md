---
title: "Line of sight on hex grids in Go"
date: 2026-12-15
lastmod: 2026-12-23
slug: hex-line-of-sight
draft: false
description: "A guard on a hex map, an intruder, and the question of whether one sees the other. Walking a line gets it wrong one time in thirty; a field of view as one sweep is twenty times faster than asking hex by hex."
repository: hexagon
series: libraries
keywords: ["Go", "hexagonal grid", "hex grid", "line of sight", "field of view", "shadowcasting", "symmetric field of view", "axial coordinates", "Red Blob Games", "hexagon"]
---

A guard stands on a hex map, and an intruder is four steps away. Does the guard see them?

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

![Two copies of a small hex map with the guard and the intruder four steps apart and the hexes of the line between them outlined: with a wall on the line the segment is dashed and the intruder hidden, without it the segment is solid and the intruder seen](line-light.svg "The guard, the intruder and the hexes `LineTo` walks between them, with the wall at `(1,1)` and without it.")
{.plain}

## Edges

But the line picks one hex per step, by rounding. Sight is about the straight segment between the two centers. Are
they the same question?

Move the wall to `(2,0)`. The line never visits that hex, so the walk sees the intruder. But the segment between
the centers cuts through it, so the intruder should be hidden:

```go
seenAlong(guard, intruder, among(hex.Pt(2, 0)))     // true
guard.HasLineOfSight(intruder, among(hex.Pt(2, 0))) // false
```

`HasLineOfSight` tests the segment itself. The line stepped around the wall, and the wall hides the target.

Then a line runs exactly between two hexes. From `(0,0)` to `(2,2)` the segment follows the edge that `(1,0)` and
`(0,1)` share.

A line of hexes has to pick a side, and the guide nudges it off the edge so that it does. It picks the same side on
every machine, since the math under it [rounds every product](../fused-multiply-add/#rounding). But it still picks
one.

Put a wall on one side of that edge, then on the other, and ask both ways:

```go
target := hex.Pt(2, 2)

seenAlong(guard, target, among(hex.Pt(1, 0)))     // true
guard.HasLineOfSight(target, among(hex.Pt(1, 0))) // true

seenAlong(guard, target, among(hex.Pt(0, 1)))     // false
guard.HasLineOfSight(target, among(hex.Pt(0, 1))) // true
```

The two walls mirror each other across the line, and the walk treats them differently. Behind one the guard sees
the target, behind the other not. The segment sees past either.

![Three maps with one wall each: a wall the line steps past hides the target from the segment but not from the walk along the line, and of two walls beside the edge the segment runs along, the wall the line walks into hides the target from the walk but not from the segment](walk-light.svg "A wall at `(2,0)` toward `(3,1)`, then walls at `(1,0)` and `(0,1)` toward `(2,2)`, drawn from what `LineTo` and `HasLineOfSight` return.")
{.plain}

## Rule

A game wants sight it can reason about. Mirror the walls and what is seen should mirror too.

`HasLineOfSight` does not walk. It follows a rule, computed in integers:

- a wall the segment passes through blocks it;
- a wall it only touches at a corner does not;
- along an edge, it takes both hexes beside the edge to block.

So the target at `(2,2)` is seen past either wall beside the edge, and hidden behind both:

```go
guard.HasLineOfSight(target, among(hex.Pt(1, 0), hex.Pt(0, 1))) // false
```

**The rule has no side to pick, so mirrored walls give mirrored answers.**

The [spatial hash](../spatial-hash/#sight) of the previous post meets the same corner when it walks a line through
its cells, and does the opposite. It visits a cell the line only grazes, because skipping it could miss a
collision. Sight ignores a wall the line only grazes, because a wall touched at one point hides nothing behind it.

![Three cases of a line of sight from the same hex: through a blocking hex is hidden, along an edge beside one blocking hex is seen, along an edge between two blocking hexes is hidden](sight-light.svg "The three cases of the rule, drawn from `HasLineOfSight`.")
{.plain}

## Symmetry

How often does the rule matter? Take a map with walls on a fifth of the hexes, and ask about every pair of open
hexes, in both directions. That is 153 272 questions. The walk and the segment differ on 5 344 of them, one in 29.

In 3 420 the walk sees what the segment hides. In 1 924 it is the other way around.

And if the intruder asks about the guard? Nothing changes:

```go
guard.HasLineOfSight(intruder, among(hex.Pt(2, 0))) // false
intruder.HasLineOfSight(guard, among(hex.Pt(2, 0))) // false
```

The walk gets that much right too. By either answer, whoever sees is also seen, in all 153 272. What the walk
breaks is the mirror.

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

Here are the two ways, by radius. The one call is timed in its iterator form, `FieldOfViewSeq`:

| Radius | Hexes | Seen | `HasLineOfSight` per hex, µs | `FieldOfViewSeq`, µs |
|---|---|---|---|---|
| 5 | 91 | 80 | 4.1 | 1.7 |
| 10 | 331 | 256 | 26.9 | 5.5 |
| 20 | 1 261 | 666 | 191 | 17.9 |
| 40 | 4 921 | 1 098 | 1 130 | 49.2 |
| 80 | 19 441 | 1 181 | 5 190 | 130 |

Hex by hex, you pay for every hex in range, and the farther the hex, the longer its line. The one call pays mostly
for what the guard sees, and past forty rings the walls hide nearly everything new.

At a radius of 40 it is about twenty times faster, by the two columns, and at 80 about forty.

How? It casts shadows. It goes outward ring by ring, and a wall throws a shadow over the rings behind it. A hex
wholly in shadow is hidden and never asked about. Every other hex is asked once whether it blocks.

The borders of a shadow are integers too, compared by their cross product, so there is no floating point anywhere.

Faster would be worth little if the answer were different. **Both ways find the same 1 098 hexes.**

That is because the shadows keep the rule of the line. Two shadows that meet only at a point stay apart, and light
passes between them. Two beside an edge join only when both hexes block.

A fuzz target checks this for every hex of random maps. The sweep allocates one buffer for its shadows, sized from
the radius, and a test makes sure it never needs a second.

![The ten rings nearest the center of the map: walls scattered on one hex in twelve, and the hexes the sweep sees fanning out from the center between the shadows the walls cast](sweep-light.svg "The middle of the map above, drawn from what `FieldOfView(40, blocked)` returns: within ten rings of the guard, 243 of 330 hexes are seen. The generator checks all 1 098 hexes the sweep sees out of 4 921 against `HasLineOfSight`, and stops if any disagrees.")
{.plain}

## Cones

A guard does not see all around. It faces one way.

What lies in front of it is a cone of hexes, a `Sector`, measured in sixth-turns rather than radians:

```go
guard.Sector(6, hex.QPlus, 2) // 48 hexes, two sixth-turns wide, one either side of the direction
```

Why sixth-turns and not degrees? Because the borders of the cone then lie a multiple of 30° either side of its
direction, and only there do they run through the centers of hexes. That keeps the cone exact in integers, and the
same on both sides.

If your cone is in degrees, round it to sixth-turns first, in your own code, where the rounding can be seen.

![The cone of radius 6 two sixth-turns wide and the cone one sixth-turn wide, each with its two borders drawn as lines that pass through the centers of the hexes along them](cone-light.svg "The call above and its narrower sibling, drawn from what `Sector` returns. Both pairs of borders run through hex centers, which is what keeps the cone exact.")
{.plain}

Is something in front of the guard at all? That is a question about one hex, and no reason to walk 48:

```go
ahead, behind := guard.Neighbor(hex.QPlus), guard.Neighbor(hex.QMinus)

guard.SectorContains(6, hex.QPlus, 2, ahead)  // true
guard.SectorContains(6, hex.QPlus, 2, behind) // false
```

And what does it see there? It is the same sweep as before, over the cone alone, so a guard facing one way does not
pay for the hexes behind it:

```go
guard.FieldOfViewSector(6, hex.QPlus, 2, among(ahead)) // 31 of the 48 hexes, past a wall straight ahead
```

## Not included

Sight is done, this time by a rule and not by a walk. There the library stops, at the coordinate math. Where a hex
is drawn, what it holds and how to path across a map of them belong to
[`gravitton/grid`](https://github.com/gravitton/grid#readme), which uses `hexagon` for its hexagonal layouts.

Keeping them out keeps a `hex.Hex` two integers that compare with `==` and work as a map key.

The guard sees across the map. The map itself, its two axes, the hex under the mouse and a world kept in chunks, is
{{< post "hexagonal-grids" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/07-hex-line-of-sight/code),
pinned to `hexagon v1.10.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of five runs.



