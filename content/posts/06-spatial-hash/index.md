---
title: "A spatial hash for broad-phase collision in Go"
date: 2026-12-08
lastmod: 2026-12-08
slug: spatial-hash
draft: false
description: "Ten thousand entities have fifty million pairs. A scan tests them in 160 milliseconds a frame; a spatial hash finds the 20 622 that touch in 0.7."
repository: spatial
keywords: ["Go", "spatial hash", "broad phase", "collision detection", "spatial index", "uniform grid", "line of sight", "game physics", "spatial partitioning"]
---

The [previous post](../collisions/) tested two shapes in half a microsecond. A game has more than two. Every pair
of a thousand entities is half a million tests a frame, and ten thousand entities are fifty million. The broad
phase is the structure that answers which pairs are worth testing, and
[`gravitton/spatial`](https://github.com/gravitton/spatial) is the one the engine uses: a spatial hash, a plane of
square cells, each holding the keys whose boxes reach it.

Entities between 8 and 32 units across, scattered over a world of 2000 by 2000, their touching pairs found by a
scan over every pair and by the hash, on an Apple M3:

| Entities | Pairs | Scan | `Hash.Pairs` |
|---|---|---|---|
| 10 | 0 | 0.2 µs | 0.1 µs |
| 30 | 3 | 1.5 µs | 0.2 µs |
| 100 | 0 | 16.6 µs | 0.6 µs |
| 1 000 | 212 | 1 613 µs | 8.2 µs |
| 10 000 | 20 622 | 159 907 µs | 704 µs |

The scan grows with the square of the count and the hash with the count. At ten entities they are a tenth of a
microsecond apart, and from there on there is no contest.

## What an index holds

A key and a box, nothing else:

```go
index := spatial.NewHash[Entity](32.0) // cells about the size of an entity

index.Set(player, shapes[player].Bounds()) // insert, or move after the entity moved
index.Delete(bullet)
```

The index never sees a shape and never decides a collision. It answers which keys may touch a region, and the
shapes decide:

```go
var pairs []spatial.Pair[Entity] // reused every frame

pairs = index.AppendPairs(pairs[:0])
for _, pair := range pairs {
	if contact, ok := geom.Collide(shapes[pair.A], shapes[pair.B]); ok {
		resolve(pair.A, pair.B, contact)
	}
}
```

That split is the whole design. A broad phase that stored shapes would have to know every kind, and a broad phase
that stored values beside the key would be an entity store, which the engine already has. It is also the pass over
mixed shapes the previous post kept the `Shape` interface for: the loop does not know what `pair.A` is, so it calls
`geom.Collide` and not a method.

![Fourteen boxes over the cells of a hash of 32 units: the cells a camera box touches, shaded, with the four boxes QueryBox returns, and the cells around a cursor, shaded, with the one box QueryPoint returns; boxes in the shaded cells that are not returned are left to the narrow phase](queries-light.svg "QueryBox and QueryPoint on fourteen entities, drawn from what each call returns.")
{.plain}

## It never disagrees with the narrow phase

A broad phase that misses a pair the shapes would have collided is a bug the shapes cannot catch, and the boxes of
two shapes can touch across a cell border by less than a rounding error. The rule is that a key is a candidate
exactly when [`geometry`](https://github.com/gravitton/geometry) says its box touches the region, with the same
[tolerance](../closed-boundaries/) the shapes use. A box ending on a cell border and another starting `4e-7` past
it, in the next cell:

```go
left := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(32.0, 10.0))
right := geom.BoxFromMin(geom.Pt(32+4e-7, 0.0), geom.Sz(10.0, 10.0))

left.IntersectsBox(right) // true, within the tolerance
index.Pairs()             // [{1 2}]
```

The hash grows every box by a margin of the tolerance before taking its cells, so a touch `geometry` admits across
a border is never lost, and calls `IntersectsBox` as its last filter, so nothing it reports is a touch `geometry`
denies. Ten thousand random box queries against a scan of the same thousand boxes disagree on zero.

## Each key once, without writing

A key spread over several cells would be reported by each of them. The usual fix is a visited set or a stamp per
key, written during the query. The hash writes nothing: a key is reported in the first cell that both its own cells
and the query's share, which every cell can compute for itself. So a query is a read, any number can run at once,
and a game can test its sight lines from several goroutines over one index while nothing moves.

![A box spread over four cells and a query box covering the same four: the key is reported in the first of them and skipped in the other three](once-light.svg "A key in four of the cells a query covers, drawn from what QueryBox returns: the part in the first cell, filled, is where it is reported, and the other three skip it.")
{.plain}

Moving is cheap too. One frame of a thousand entities, every one moved and re-set, then the pairs:

| | |
|---|---|
| Time | 47.7 µs |
| Allocations | 6 |

A key that stays within the cells it already occupied allocates nothing, and a cell left empty gives its list back
to the hash for the next cell to fill. The six are cells no key had entered before: the entities here drift apart
without end. Let them bounce off the edges of the world instead, and after every cell has been entered once the
same frame allocates nothing.

## A bullet's box is its whole flight

The previous post opened with a bullet that is clear of a wall at both ends of a frame, and `Sweep` found the hit
between them. `Sweep` needs the pair first, and the broad phase tests boxes where they are:

```go
index.Set(bullet, shape.Bounds())
index.Pairs() // [], the bullet has not reached the wall

index.Set(bullet, shape.Bounds().Union(shape.Translate(flight).Bounds()))
index.Pairs() // [{1 2}], and geom.Sweep of that pair stops it at 0.49
```

A body that moves farther in a frame than it is wide is stored under the box of its whole flight, the union of
where it is and where it will be. The index then reports every key the flight passes, a few of them for nothing,
and the sweep decides. A slow body needs none of this: its box before and after overlap, and what it reaches this
frame it touched the frame before, within the tolerance.

## Casts stop early

A line of sight across the whole world, corner to corner, through the thousand entities:

```go
sight := geom.Seg(guard, target)
for key := range index.QuerySegment(sight) {
	if geom.Intersects(shapes[key], sight) {
		break
	}
}
```

`QuerySegment` and `QueryRay` are iterators, walked from the start of the cast, so stopping early pays:

| | |
|---|---|
| Stopped at the first key | 1.9 µs |
| Every key | 14.3 µs |
| A scan | 145.7 µs |

Every one of the 29 keys the walk yields is a box the segment crosses. What the walk does not promise is an order:
a key is yielded at the first of its cells the cast passes, and a key reached first can be hit farther along than
one reached later. Stopping at the first key is right for "is anything in the way", which is what a line of sight
asks, and wrong for "what is hit first", which needs every key and a comparison of fractions.

![A stretch of the line of sight across the world, the cells it walks shaded and the boxes it crosses numbered in the order QuerySegment yields them: key 13 lies nearer the start of the line than key 12, yet is yielded after it](sight-light.svg "The line of sight above, through the stretch with the most of its 29 keys, drawn from what QuerySegment yields. The line meets key 13 before key 12; the walk yields 12 first, because it reaches 12's cell first.")
{.plain}

The walk visits every cell the segment touches, a corner it only grazes included. The textbook traversal,
Amanatides and Woo, steps one cell at a time and skips the cell on the far side of a corner the line passes
exactly through; a broad phase cannot afford that, because the box in the skipped cell might be the one hit. Sight
on a hex grid faces the same corner and takes the opposite choice, for the opposite reason, in
{{< post "hex-line-of-sight" "the next post" >}}.

## Picking a cell size

The one parameter is the cell. The same thousand entities, their pairs by cell size:

| Cell | `Hash.Pairs` |
|---|---|
| 4 | 83.4 µs |
| 16 | 13.8 µs |
| 32 | 8.1 µs |
| 64 | 7.6 µs |
| 256 | 44.2 µs |
| 1 024 | 503.6 µs |

A cell smaller than the entities spreads each over many cells; a cell much larger puts entities that never touch
in the same list. The package documentation says to pick a cell about the size of a typical key, and the table
agrees: the entities are 8 to 32 units across, and the best cell is a little larger than the largest. A key over
more than 256 cells, a level's floor, is kept in one list every query tests, so one huge box does not fill the map.

## A world whose edges meet

A ship that flies off the right edge and comes back on the left is, for a moment, on both sides. A plain hash
sees two boxes sixteen hundred units apart:

```go
world := geom.BoxFromSize(geom.Sz(1600.0, 900.0))
index := spatial.NewWrappedHash[Entity](64.0, world)

index.Set(ship, shipBox) // reaching 10 past the right edge
index.Set(rock, rockBox) // 4 from the left edge
index.Pairs()            // [{1 2}]; a Hash of the same boxes gives none

shot := geom.Ry(geom.Pt(1600.0, 415.0), geom.Vec(1.0, 0.0))
index.QueryRay(shot)     // the ship and the rock; a Hash yields the ship alone
```

`WrappedHash` stores a box anywhere, moved by whole extents of the world, and pairs it with what lies past the
edge across from it, each pair once however many edges it crosses. Every query of `Hash` goes across the edges
too, and a ray, which on a world whose edges meet would never end, is cast as far as one full wrap: a shot along
an axis comes back to where it was fired, and stops there.

![The right edge of the world and the left edge side by side, joined at a dashed seam: the ship reaches past the right edge, the rock sits just inside the left one, the two boxes overlap across the seam, and a shot fired from the seam runs through both](wrapped-light.svg "The ship, the rock and the shot above, with the world's two edges drawn side by side, drawn from what Pairs and QueryRay return.")
{.plain}

## What it does not do yet

The hash, plain and wrapped, is the only kind of index. It is right for keys of about one size,
which is most of a 2D game, and wrong for keys of very different sizes, where a bounding volume tree with fattened
boxes is the usual answer. A tree is the planned second index, and with it an interface over both; until a second
one exists there is no interface, because an interface with one implementation is a guess about the second.

The module is at v0 for the same reason, and the [changelog](https://github.com/gravitton/spatial/blob/main/CHANGELOG.md)
says it will stay there until it has served a real game. What a v0 promises, and what tagging v1 too early cost
the other libraries, is {{< post "breaking-changes-after-v1" "the last post of the series" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/06-spatial-hash/code), pinned to
`spatial v0.2.0` and `geometry v1.25.0`, run on an Apple M3 with Go 1.27.4.
