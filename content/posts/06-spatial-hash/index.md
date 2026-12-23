---
title: "Spatial hash in Go"
date: 2026-12-08
lastmod: 2026-12-23
slug: spatial-hash
draft: false
description: "Ten thousand entities have fifty million pairs. A scan tests them in 148 milliseconds a frame; a spatial hash, the broad phase of a game, finds the 19 960 that touch in 0.6 milliseconds."
repository: spatial
series: libraries
keywords: ["Go", "spatial hash", "broad phase", "broad-phase collision detection", "collision detection", "spatial index", "uniform grid", "line of sight", "game physics", "spatial partitioning"]
---

The game of the [previous post](../collisions/) has grown. Enemies, crates and bullets, a thousand entities in all,
and every frame the game asks which of them touch.

The answer it has is `Collide`. Say the entities are boxes, 8 to 32 units across, scattered over a world of 2000 by
2000. Try every pair:

```go
for i := range boxes {
	for j := i + 1; j < len(boxes); j++ {
		if contact, ok := geom.Collide[float64](boxes[i], boxes[j]); ok {
			resolve(Entity(i), Entity(j), contact)
		}
	}
}
```

A thousand entities have 499 500 pairs. The loop takes 13 ms, 26 ns a pair, and a frame at sixty a second has 16.7 ms.
The collisions alone eat it, and nothing is drawn yet.

So make the test cheaper. Before asking how two boxes touch, ask whether they touch at all:

```go
if boxes[i].IntersectsBox(boxes[j]) {
	touching++
}
```

Three nanoseconds a pair, 1.5 ms for the thousand. Better. But the pairs grow with the square of the entities, and
ten thousand have fifty million. The same loop takes 148 ms.

No test is cheap enough for that. Most of those pairs are nowhere near each other, and the loop tests them anyway.

## Cells

Do not test them. Lay a grid of squares over the world, and let every entity write down the squares its box
reaches. Two entities can touch only in a square they share.

That is a spatial hash: a grid of square cells, each with a list of what reaches into it.
[`gravitton/spatial`](https://github.com/gravitton/spatial#readme) has one. It knows an entity by a key and a box,
and nothing more. Six entities, in cells of 32:

```go
yard := spatial.NewHash[Entity](32.0)

yard.Set(1, geom.BoxFromMin(geom.Pt(8.0, 8.0), geom.Sz(20.0, 16.0)))
yard.Set(2, geom.BoxFromMin(geom.Pt(24.0, 16.0), geom.Sz(20.0, 20.0)))
yard.Set(3, geom.BoxFromMin(geom.Pt(60.0, 10.0), geom.Sz(16.0, 14.0)))
yard.Set(4, geom.BoxFromMin(geom.Pt(100.0, 12.0), geom.Sz(24.0, 24.0)))
yard.Set(5, geom.BoxFromMin(geom.Pt(112.0, 30.0), geom.Sz(20.0, 22.0)))
yard.Set(6, geom.BoxFromMin(geom.Pt(20.0, 60.0), geom.Sz(26.0, 20.0)))

yard.Pairs() // [{1 2} {4 5}]
```

`Set` puts a key into every cell its box reaches. Set the key again, and it moves. `Pairs` returns the keys that
share a cell and whose boxes touch.

Key 2 shares a cell with 3, and another with 6. Their boxes do not touch, so neither pair is reported. **The cells
choose which pairs are worth a look, and the boxes decide which of them are.**

![Six boxes over the cells of a hash of 32 units: the cells that hold two keys shaded, and the two pairs of boxes that touch, 1 with 2 and 4 with 5, filled](cells-light.svg "The six entities above, drawn from what Pairs returns: key 2 shares cells with 3 and with 6 and touches neither.")
{.plain}

## Pairs

Six entities show the idea. The same hash, filled from the thousand boxes:

```go
crowd := spatial.NewHash[Entity](32.0) // cells about the size of an entity

for key, box := range boxes {
	crowd.Set(Entity(key), box)
}

var pairs []spatial.Pair[Entity] // reused every frame

pairs = crowd.AppendPairs(pairs[:0])
```

`AppendPairs` fills a slice you keep from frame to frame, so once it has room it allocates nothing.

Here it is against the scan of boxes from above. Both find the same touching pairs, among 10 to 10 000 entities:

| Entities | Pairs | Scan, µs | `AppendPairs`, µs |
|---|---|---|---|
| 10 | 0 | 0.1 | 0.1 |
| 30 | 1 | 1.4 | 0.2 |
| 100 | 4 | 15.1 | 0.6 |
| 1 000 | 179 | 1 490 | 8.0 |
| 10 000 | 19 960 | 147 000 | 626 |

The scan pays for every pair there is. The hash pays only for those near each other. With ten entities it does not
matter which you use, and from there on there is no contest.

Finding the pairs worth a look is called the broad phase. The exact answer is the narrow phase, and that is still
`Collide`:

```go
for _, pair := range pairs {
	if contact, ok := geom.Collide[float64](boxes[pair.A], boxes[pair.B]); ok {
		resolve(pair.A, pair.B, contact)
	}
}
```

The hash never sees a shape and never decides a collision. A circle or a capsule goes in as the box around it, its
`Bounds()`, and `Collide` takes any two shapes.

That split is the whole design. A broad phase that stored shapes would have to know every kind of them. One that
stored your data beside the key would be a second place to keep entities, and the engine already has one.

But when the hash misses a pair, no shape can bring it back.

## Borders

Then two crates stand side by side. One ends exactly on the border of a cell. The other starts a rounding error
past it, in the next cell. They share no cell. Do they touch?

[`gravitton/geometry`](https://github.com/gravitton/geometry#readme) says they do, within its
[tolerance](../closed-boundaries/#tolerance). The hash has to agree:

```go
border := spatial.NewHash[Entity](32.0)

left := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(32.0, 10.0))
right := geom.BoxFromMin(geom.Pt(32+4e-7, 0.0), geom.Sz(10.0, 10.0))
border.Set(1, left)
border.Set(2, right)

left.IntersectsBox(right) // true, within the tolerance
border.Pairs()            // [{1 2}]
```

The hash makes every box larger by that tolerance before it picks the cells, so a touch across a border is never
lost. As its last step it calls `IntersectsBox`, so it never reports a touch that `geometry` denies.

**A key is reported exactly when `geometry` says its box touches.** Ten thousand random box queries, checked
against a scan of the same thousand boxes, never disagree.

Missing a pair loses a collision. Reporting one twice does the work twice.

Then the player drags a selection box over the yard. Key 2 is in four cells, and a query covering all four could
report it four times:

```go
query := geom.BoxFromMin(geom.Pt(30.0, 18.0), geom.Sz(24.0, 20.0))

yard.QueryBox(query) // [2], once
```

The usual fix is to write down, during the query, which keys were already reported. The hash writes nothing. It
reports a key only in the first cell that the key and the query share, and every cell can work out for itself
whether it is the first.

So a query only reads. While nothing moves, any number of goroutines can test their sight lines against one hash at
once.

![A box spread over four cells and a query box covering the same four: the key is reported in the first of them and skipped in the other three](once-light.svg "Key 2 in four of the cells the query covers, drawn from what QueryBox returns: the part in the first cell, filled, is where it is reported, and the other three skip it.")
{.plain}

## Moving

Then everything moves. Every entity takes a step each frame, and the hash follows. One frame of the thousand, every
entity moved and set again, then the pairs:

```go
for key := range boxes {
	boxes[key] = boxes[key].Translate(velocities[key])
	crowd.Set(Entity(key), boxes[key])
}

pairs = crowd.AppendPairs(pairs[:0])
```

The whole frame takes 47.8 µs and allocates six times. A key that stays within its cells allocates nothing, and a
cell left empty gives its list back for the next cell to use.

So where do the six come from? The entities here drift apart without end, and keep entering cells nobody has been
in. Let them bounce off the edges of the world instead, and once every cell has been entered, a frame allocates
nothing.

An enemy that dies leaves the same way it came, by its key: `crowd.Delete(7)`.

Every step so far was short. Not every body moves that slowly.

## Flights

Then a faster gun. The bullet of [the previous post](../collisions/) flew `⟨41.6,6.4⟩` a frame, clear of a
wall two units thick at both ends of it, and `Sweep` found the hit between them.

But `Sweep` needs the pair first, and the hash looks only at where the boxes are now. The wall is key 1, the bullet
key 2:

```go
wall := geom.Bx(geom.Pt(20.0, 0.0), geom.Pt(22.0, 10.0))
bullet := geom.Circ(geom.Pt(0.0, 3.0), 0.5)
flight := geom.Vec(41.6, 6.4)

lane := spatial.NewHash[Entity](32.0)
lane.Set(1, wall)

lane.Set(2, bullet.Bounds())
lane.Pairs() // [], the bullet has not reached the wall
```

The box of the bullet never reaches the wall, so the pair never reaches `Sweep`. Store the bullet under its whole
flight instead:

```go
lane.Set(2, bullet.Bounds().Union(bullet.Translate(flight).Bounds()))
lane.Pairs() // [{1 2}], and geom.Sweep of that pair stops it at 0.47
```

**A body that moves farther in a frame than it is wide is stored under the box of its whole flight**, from where it
is to where it will be. The hash then reports every key the flight might touch. A few of them are for nothing, and
the sweep decides.

A slow body needs none of this. Its boxes before and after a step overlap, so there is no gap between them for a
wall to slip through.

![The cells of a hash of 32 units with a wall, and the box of a bullet's whole flight reaching it, the bullet drawn where the frame starts and where it ends](flight-light.svg "The wall and the fast bullet above, drawn from what Pairs returns: the box of the whole flight pairs with the wall, and the box of the bullet where it starts does not.")
{.plain}

## Sight

Then the guards need to see. A line of sight across the whole world, corner to corner, through the thousand
entities:

```go
sight := geom.Seg(geom.Pt(10.0, 10.0), geom.Pt(1990.0, 1990.0))
blocked := false

for range crowd.QuerySegment(sight) {
	blocked = true

	break
}
```

Every key the query yields is a box the line crosses, so the first one settles it.

`QuerySegment` and `QueryRay` are iterators. They walk the cells from the start of the line, so you can stop early,
and that pays:

| Entities | Keys | Scan, µs | Every key, µs | Stopped at the first key, µs |
|---|---|---|---|---|
| 10 | 1 | 1.4 | 1.6 | 1.5 |
| 30 | 1 | 4.2 | 2.4 | 2.2 |
| 100 | 3 | 14.9 | 3.3 | 1.1 |
| 1 000 | 29 | 148 | 14.6 | 2.0 |
| 10 000 | 199 | 1 470 | 99.9 | 0.3 |

The scan pays for every entity. The walk pays for the cells along the line and what is in them. At ten entities the
two are level, from thirty the walk wins, and by more each row.

Stopping at the first key costs only the way to the first box. In a crowded world, that is near the start.

What if the line passes exactly through a corner between cells? The textbook walk, by Amanatides and Woo, steps one
cell at a time and skips a cell the line only grazes there. This walk visits it, because the box in the skipped
cell might be the one that is hit.

The walk does not promise an order, though. It reports a key at the first of its cells the line enters, and the
line may reach the box itself only much later. So of two keys, the one reported first can be the one hit second.

So stop at the first key when the question is whether anything is in the way, as a line of sight asks. When the
question is what is hit first, take every key and compare how far along the line each one is hit.

![A stretch of the line of sight across the world, the cells it walks shaded and the boxes it crosses numbered in the order QuerySegment yields them: key 13 lies nearer the start of the line than key 12, yet is yielded after it](sight-light.svg "The line of sight above, through the stretch with the most of its 29 keys, drawn from what QuerySegment yields. The line meets key 13 before key 12; the walk yields 12 first, because it reaches 12's cell first.")
{.plain}

## Cell size

The cells have been 32 units wide all along, and that is the one thing you choose. The same thousand entities, by
cell size:

| Cell size | `AppendPairs`, µs |
|---|---|
| 4 | 84.5 |
| 16 | 13.8 |
| 32 | 8.0 |
| 64 | 7.8 |
| 256 | 44.5 |
| 1 024 | 510 |

Cells that are too small spread each entity over many of them. Cells that are too large put entities that never
touch in the same list.

**Pick a cell about the size of a typical entity.** These are 8 to 32 units across, and the best cells are 32 and
64, the size of the largest and twice that.

The cell fits a world with edges. Some worlds have none.

## Wrapping

A ship that flies off the right edge and comes back on the left is, for a moment, on both sides. A plain hash sees
two boxes sixteen hundred units apart:

```go
world := geom.BoxFromSize(geom.Sz(1600.0, 900.0))
ship := geom.BoxFromMin(geom.Pt(1590.0, 400.0), geom.Sz(20.0, 20.0)) // reaching 10 past the right edge
rock := geom.BoxFromMin(geom.Pt(4.0, 410.0), geom.Sz(30.0, 30.0))    // 4 from the left edge

around := spatial.NewWrappedHash[Entity](64.0, world)
around.Set(1, ship)
around.Set(2, rock)

around.Pairs() // [{1 2}]; a Hash of the same boxes gives none
```

`WrappedHash` knows that the edges of the world meet, and pairs a box with what lies across them. A box may be
stored anywhere, even whole worlds away. Each pair comes once, however many edges it crosses.

Then the ship fires, straight out of the right edge:

```go
shot := geom.Ry(geom.Pt(1600.0, 415.0), geom.Vec(1.0, 0.0))

around.QueryRay(shot) // the ship and the rock; a Hash yields the ship alone
```

Every query of `Hash` works across the edges too. In a world whose edges meet a ray would never end, so it stops
after one full trip around. A shot along an axis comes back to where it was fired, and ends there.

![The right edge of the world and the left edge side by side, joined at a dashed seam: the ship reaches past the right edge, the rock sits just inside the left one, the two boxes overlap across the seam, and a shot fired from the seam runs through both](wrapped-light.svg "The ship, the rock and the shot above, with the world's two edges drawn side by side, drawn from what Pairs and QueryRay return.")
{.plain}

## Limits

The hash, plain and wrapped, is the only kind of index so far. It is right when everything is about one size, which
is most of a 2D game.

It is wrong when sizes differ a lot. The usual answer there is a tree of boxes inside boxes, a bounding volume
tree.

One huge key does no harm, such as the floor of a level. A key that covers more than 256 cells is kept in a list of
its own that every query tests, so it does not fill the cells.

A tree is the planned second index, and an interface over both comes with it. Until then there is none, because an
interface with one implementation is a guess about the second.

The module is at v0 for the same reason, and it will stay there until it has served a real game. What a v0
promises, and what tagging v1 too early cost the other libraries, is
{{< post "breaking-changes-after-v1" "the last post of the series" >}}.

Everything here is squares. On hexes, a line of sight meets the same corner between cells, and there the right
answer is the opposite one. Why is in {{< post "hex-line-of-sight" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/06-spatial-hash/code),
pinned to `spatial v0.2.0` and `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of
five runs.

