---
title: "Spatial hash in Go"
date: 2026-12-08
lastmod: 2026-12-15
slug: spatial-hash
draft: false
description: "Ten thousand entities have fifty million pairs. A scan tests them in 148 milliseconds a frame; a spatial hash, the broad phase of a game, finds the 20 622 that touch in 0.9 milliseconds."
repository: spatial
keywords: ["Go", "spatial hash", "broad phase", "broad-phase collision detection", "collision detection", "spatial index", "uniform grid", "line of sight", "game physics", "spatial partitioning"]
---

The game of the [previous post](../collisions/) has grown. Enemies, crates and bullets, a thousand entities in all,
and every frame the game asks which of them touch.

The answer it has is `Collide`. Say the entities are boxes, 8 to 32 units across, scattered over a world of 2000 by
2000. Collide every pair:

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

The test is the cost, so make it cheaper. Before any contact comes a smaller question, whether the boxes touch at
all:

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

That is a spatial hash: a plane of square cells, each holding the keys whose boxes reach it.
[`gravitton/spatial`](https://github.com/gravitton/spatial#readme) has it. Six entities, in cells of 32:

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

`Set` puts a key into every cell its box reaches, and a key set again moves. `Pairs` gives the keys that share a
cell and whose boxes touch.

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

`AppendPairs` fills a slice the caller keeps, so a frame that reuses it allocates nothing once it has room. The
touching pairs of 10 to 10 000 such entities, each count scattered anew, found by the scan of boxes above and by
the hash:

| Entities | Pairs | Scan, µs | `AppendPairs`, µs |
|---|---|---|---|
| 10 | 0 | 0.1 | 0.1 |
| 30 | 3 | 1.5 | 0.2 |
| 100 | 0 | 15.5 | 0.6 |
| 1 000 | 212 | 1 490 | 8.2 |
| 10 000 | 20 622 | 148 000 | 892 |

The scan grows with the square of the count and the hash with the count. At ten entities there is nothing to choose
between them, and from there on there is no contest.

What the pairs are for stays in the narrow phase:

```go
for _, pair := range pairs {
	if contact, ok := geom.Collide[float64](boxes[pair.A], boxes[pair.B]); ok {
		resolve(pair.A, pair.B, contact)
	}
}
```

The hash holds a key and a box, nothing else. It never sees a shape and never decides a collision: it answers which
keys may touch, and the shapes decide. A circle or a capsule goes in under its `Bounds()`, and `Collide` takes any
two shapes.

That split is the whole design. A broad phase that stored shapes would have to know every kind, and one that
stored values beside the key would be an entity store, which the engine already has.

A hash that drops a pair, though, is a bug the shapes cannot catch.

## Borders

Then two crates stand side by side, one ending on a cell border and the other starting a rounding error past it, in
the next cell. They share no cell. Do they touch?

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

The hash grows every box by a margin of the tolerance before taking its cells, so a touch `geometry` admits across
a border is never lost. It calls `IntersectsBox` as its last filter, so nothing it reports is a touch `geometry`
denies.

**A key is a candidate exactly when `geometry` says its box touches.** Ten thousand random box queries against a
scan of the same thousand boxes disagree on zero.

A hash that reports too little misses a collision. One that reports too much does the narrow phase twice.

Then the player drags a selection box over the yard. Key 2 is in four cells, and a query covering all four could
report it four times:

```go
query := geom.BoxFromMin(geom.Pt(30.0, 18.0), geom.Sz(24.0, 20.0))

yard.QueryBox(query) // [2], once
```

The usual fix is a visited set, or a stamp on each key, written during the query. The hash writes nothing: a key is
reported in the first cell that both its own cells and the query's share, which every cell can compute for itself.

So a query is a read. Any number can run at once, and a game can test its sight lines from several goroutines over
one index while nothing moves.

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

The frame takes 47.8 µs and allocates six times. A key that stays within the cells it already occupied allocates
nothing, and a cell left empty gives its list back to the hash for the next cell to fill.

The six are cells no key had entered before: the entities here drift apart without end. Let them bounce off the
edges of the world instead, and after every cell has been entered once the same frame allocates nothing.

Then an enemy dies, and leaves by its key: `crowd.Delete(7)`.

Every step so far was short. Not every body moves that slowly.

Then a faster gun. The bullet of [the previous post](../collisions/) flew `⟨41.6,6.4⟩` a frame, clear of a
wall two units thick at both ends of it, and `Sweep` found the hit between them.

`Sweep` needs the pair first, and the hash tests boxes where they are. The wall is key 1, the bullet key 2:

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

**A body that moves farther in a frame than it is wide is stored under the box of its whole flight**, the union of
where it is and where it will be. The index then reports every key the flight passes, a few of them for nothing,
and the sweep decides.

A slow body needs none of this. Its boxes before and after overlap, and what it reaches this frame it touched the
frame before, within the tolerance.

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

Every key the query yields is a box the segment crosses, so the first one settles it. `QuerySegment` and `QueryRay`
are iterators, walked from the start of the cast, so stopping early pays:

| Entities | Keys | Scan, µs | Every key, µs | Stopped at the first key, µs |
|---|---|---|---|---|
| 10 | 1 | 1.4 | 1.6 | 1.5 |
| 30 | 1 | 4.2 | 2.4 | 2.2 |
| 100 | 3 | 14.9 | 3.3 | 1.1 |
| 1 000 | 29 | 148 | 14.6 | 2.0 |
| 10 000 | 199 | 1 470 | 99.9 | 0.3 |

The walk pays for the cells the line crosses and the keys in them, the scan for every entity. At ten entities the
scan is as fast; from thirty the walk wins, and by more each row. Stopped at the first key, the walk costs only as
far as the first box along the line, which in a crowded world is near the start.

The walk visits every cell the segment touches, a corner it only grazes included. The textbook traversal,
Amanatides and Woo, steps one cell at a time and skips the cell on the far side of a corner the line passes exactly
through. A broad phase cannot afford that, because the box in the skipped cell might be the one hit.

What the walk does not promise is an order. A key is yielded at the first of its cells the cast passes, so a key
reached first can be hit farther along than one reached later.

Stopping at the first key is right for "is anything in the way", which is what a line of sight asks. It is wrong
for "what is hit first", which needs every key and a comparison of fractions.

![A stretch of the line of sight across the world, the cells it walks shaded and the boxes it crosses numbered in the order QuerySegment yields them: key 13 lies nearer the start of the line than key 12, yet is yielded after it](sight-light.svg "The line of sight above, through the stretch with the most of its 29 keys, drawn from what QuerySegment yields. The line meets key 13 before key 12; the walk yields 12 first, because it reaches 12's cell first.")
{.plain}

## Cell size

The cell has been 32 all along, and it is the hash's one parameter. A thousand entities again, another scatter
than the table's above, and their pairs by cell size:

| Cell size | `AppendPairs`, µs |
|---|---|
| 4 | 84.5 |
| 16 | 13.8 |
| 32 | 8.1 |
| 64 | 7.8 |
| 256 | 44.5 |
| 1 024 | 510 |

A cell smaller than the entities spreads each over many cells; a cell much larger puts entities that never touch in
the same list. The package documentation says to pick a cell about the size of a typical key, and the table agrees.
The entities are 8 to 32 units across, and the best cells are 32 and 64, the largest entity and twice it.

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

`WrappedHash` stores a box anywhere, moved by whole extents of the world, and pairs it with what lies past the edge
across from it. Each pair comes once, however many edges it crosses.

Then the ship fires, straight out of the right edge:

```go
shot := geom.Ry(geom.Pt(1600.0, 415.0), geom.Vec(1.0, 0.0))

around.QueryRay(shot) // the ship and the rock; a Hash yields the ship alone
```

`WrappedHash` has every query `Hash` has, and each goes across the edges too. On a world whose edges meet a ray
would never end, so it is cast as far as one full wrap. A shot along an axis comes back to where it was fired, and
stops there.

![The right edge of the world and the left edge side by side, joined at a dashed seam: the ship reaches past the right edge, the rock sits just inside the left one, the two boxes overlap across the seam, and a shot fired from the seam runs through both](wrapped-light.svg "The ship, the rock and the shot above, with the world's two edges drawn side by side, drawn from what Pairs and QueryRay return.")
{.plain}

## Limits

The hash, plain and wrapped, is the only kind of index. It is right for keys of about one size, which is most of a
2D game.

It is wrong for keys of very different sizes, where a bounding volume tree with fattened boxes is the usual answer.
One huge key does no harm: a key over more than 256 cells, a level's floor, is kept in one list every query tests,
so it does not fill the map.

A tree is the planned second index, and with it an interface over both. Until a second one exists there is no
interface, because an interface with one implementation is a guess about the second.

The module is at v0 for the same reason, and it will stay there until it has served a real game. What a v0
promises, and what tagging v1 too early cost the other libraries, is
{{< post "breaking-changes-after-v1" "the last post of the series" >}}.

Everything here is squares. Sight on a hex grid faces the same corner and takes the opposite choice, for the
opposite reason, in {{< post "hex-line-of-sight" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/06-spatial-hash/code),
pinned to `spatial v0.2.0` and `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of
five runs.
