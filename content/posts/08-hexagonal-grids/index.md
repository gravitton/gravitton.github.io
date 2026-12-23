---
title: "Hexagonal grids in Go"
date: 2026-12-22
lastmod: 2026-12-23
slug: hexagonal-grids
draft: false
description: "A step northeast on a hex map kept as rows is one of two steps, by the row it starts on. Two axes at sixty degrees make it one, and the rest of a hex map follows: areas, the hex under the mouse, storage, turns and chunks."
repository: hexagon
series: libraries
keywords: ["Go", "hexagonal grid", "hex grid", "axial coordinates", "cube coordinates", "offset coordinates", "pixel to hex", "hex rounding", "hex chunks", "wraparound map", "Red Blob Games", "hexagon"]
---

The guard of the [previous post](../hex-line-of-sight/) stood on a hex map and looked across it. This post is the
map under the guard, from its first step.

A game on hexagons starts as a game on squares does: a unit takes a step.

On squares a tile is a column and a row, and a step is one more or one less of either. Hexagons do not line up
both ways, so the usual hex map shifts every second row half a hex to the right. A tile is still a column and a
row. Step northeast:

```go
func northEast(column, row int) (int, int) {
	if row%2 != 0 {
		return column + 1, row - 1
	}

	return column, row - 1
}

northEast(2, 2) // (2,1)
northEast(2, 3) // (3,2)
```

From row 2 the step keeps its column. From row 3 it moves one over. The unit goes northeast both times, and
movement is done.

## Axes

Then the unit wants more than a step. How far is the intruder? What is within two steps? Each answer is built from
steps, and every step asks whether its row is odd. The `if` spreads into every rule of the game.

It goes away when the map is counted another way. A hex has two axes at sixty degrees, not ninety. Count steps
along those two, and every hex is a pair of whole numbers:

```go
type Hex struct {
	Q int
	R int
}
```

The two tiles of the first snippet are the hexes (1,2) and (1,3), and northeast is one step from both:

```go
hex.Pt(1, 2).Neighbor(hex.QPlus) // (2,1)
hex.Pt(1, 3).Neighbor(hex.QPlus) // (2,2)
```

One more `q`, one less `r`, from any hex of the map. **A step is the same step everywhere.**

This is the axial system of Amit Patel's [Hexagonal Grids](https://www.redblobgames.com/grids/hexagons/) at Red
Blob Games, the guide every hex library starts from.
[`gravitton/hexagon`](https://github.com/gravitton/hexagon#readme) is built from it.

There is a third axis, `s`. It is always the other two added up and negated, so it is worked out when needed and
never stored. That way no hex can hold three numbers that disagree.

The six directions are named for the coordinate a step raises or lowers, from `QPlus` to `SMinus`. Each orientation
has compass names for them too, such as `hex.PointyTopNorthEast`.

On these axes, none of the questions needs a special case:

```go
guard, intruder := hex.Pt(0, 0), hex.Pt(3, 1)

guard.Neighbors()          // six hexes, by increasing angle
guard.DistanceTo(intruder) // 4
```

The distance is half the sum of the three differences, here 3, 1 and 4. No rows, and no `if`.

And a `Hex` is two integers and nothing else. It compares with `==` and is the key of a map, so `map[hex.Hex]Tile`
is a hex map.

![A patch of a hex map drawn twice, with a step northeast from two hexes in neighboring rows: numbered by column and row the two steps are different, numbered along the two axes they are the same](steps-light.svg "The two steps of the first snippet. In columns and rows they are `(0,-1)` and `(+1,-1)`; along the two axes both are `(+1,-1)`.")
{.plain}

## Areas

Then the guard raises the alarm. Every unit within two steps hears it, and the reinforcements arrive two steps out:

```go
guard.Range(2) // 19 hexes, everything within two steps
guard.Ring(2)  // 12 hexes, exactly two steps away
```

Then a unit spawns beside the guard, on the nearest free hex. Nearest first is a spiral: the center, then ring by
ring outward, in one unbroken line.

```go
var spawn hex.Hex

for h := range guard.SpiralSeq(8) {
	if !taken[h] {
		spawn = h // (0,2)

		break
	}
}
```

`taken` is the game's own set of occupied hexes. The guard's hex is in it, the six around it, and the first hex of
the second ring. So the loop stops at the ninth hex of 217.

`SpiralSeq` is an iterator, so a search that stops at the ninth hex pays for nine. Every walk comes in both forms.
`Spiral` returns a slice, allocated once at its final size. `SpiralSeq` gives the same hexes in the same order and
allocates nothing.

Then a grenade. A blast does not walk, and steps are the wrong measure for it:

```go
guard.Range(3)    // 37 hexes
guard.Circle(3.5) // 43 hexes
```

`Range` counts steps, so its edge is a hexagon. `Circle` measures the distance between centers, in units where
neighbors are one apart, so its edge is round.

The six hexes the circle adds are (2,2) and its turns. Each is four steps from the guard, and 3.46 away. The hex
(4,0) is four steps too, and 4 away, outside the blast.

**Steps say how far a unit walks. Distance says how far a hex is.**

![The hexes around the guard twice: the nineteen within two steps numbered along the line a spiral walks through them, the taken ones shaded and the first free one outlined; and a circle of radius 3.5 over the hexes within three steps, with the six hexes it adds beyond them](areas-light.svg "Left, `Spiral(2)` in its order, with the first free hex, the ninth, outlined. Right, `Circle(3.5)`: the 37 hexes of `Range(3)` and the six it adds.")
{.plain}

## Cursor

Then the player clicks. The mouse is in pixels, a hex is two whole numbers, and the way between them has two
halves.

The first is geometry. Draw the hexes pointy side up, 20 pixels from center to corner, and a pixel is two numbers
on the same two axes. They are just no longer whole:

```go
const size = 20.0

mouse := geom.Pt(30.0, 18.0)

q := (float64(math.Sqrt(3)*mouse.X) - mouse.Y) / (3 * size) // 0.57
r := 2 * mouse.Y / (3 * size)                               // 0.60
```

The product is rounded before the subtraction, so the click lands on the same hex on
[every machine](../fused-multiply-add/#rounding).

The second half is which hex that is. Round the two numbers, surely:

```go
hex.Pt(int(math.Round(q)), int(math.Round(r))) // (1,1)
```

That is the wrong hex. Measure it: the center of (1,1) is 25 pixels from the mouse, and no point of a hexagon is
farther than 20 from its center, the distance to a corner. The mouse is outside the hex the rounding named.

Two rounded numbers pick a cell of a slanted checkerboard, not a hexagon. The two agree in the middle of a hex and
part near its corners.

That is not rare. Of a million points across the map, rounding each number alone names the wrong hex for 170 793,
one click in six.

Rounding to a hex needs the third axis, the hidden one. So a place between centers is a type of its own. Its
`Round` rounds all three numbers. If they no longer add up to zero, it works out the one that moved farthest from
the other two:

```go
hex.FracPt(q, r).Round() // (0,1), whose center is 17.5 pixels away
```

A point exactly on an edge goes to the same side on every hex of the map. So the hexes tile the plane with no gap
between them, and no click belongs to two.

![Hexes with the mouse near a corner between three of them, drawn twice: once with the hex that rounding each coordinate alone names, which the mouse lies outside of, and once with the hex Round names, which contains it](picked-light.svg "The mouse and the two answers. The dashed cell is everything that rounding each number alone sends to (1,1): a slanted square, not a hexagon.")
{.plain}

## Storage

Then the level is saved. A level is seven hexes wide and five high, a file of rows and columns, an array.

That is where this post started, and the two axes do not fit it. Hexes counted along them fill a slanted block, not
a rectangle.

The seven columns of the level run from `q` of -2 to 6. That would take nine columns of storage for seven, with the
corners empty.

So a map is stored in one system and reasoned about in another. The array keeps columns and rows. Every question
crosses over to the axes, and the answer crosses back:

```go
hex.OffsetOddR.From(geom.Pt(6, 4)) // the last tile of the level is the hex (4,4)
hex.OffsetOddR.To(hex.Pt(4, 4))    // and back: (6,4)
```

`OffsetOddR` is the layout of the first snippet, odd rows shifted right. It is one of seven:

- **`Axial`**, the hex's own two numbers.
- **`OffsetOddR`** and **`OffsetEvenR`**, rows of pointy-top hexes, the odd or the even ones shifted right.
- **`OffsetOddQ`** and **`OffsetEvenQ`**, columns of flat-top hexes, the odd or the even ones shifted down.
- **`DoubleWidth`** and **`DoubleHeight`**, rows or columns with one coordinate doubled, so every tile has the same
  six steps again. The price is that only half of the pairs name a tile.

The conversions lose nothing. Take the 7 651 hexes within fifty of the guard, and send each into every system and
back. That is 53 557 round trips, and every one ends at the hex it started from.

And the `if` on the odd row? It is still there, written once:

```go
hex.OffsetOddR.Neighbor(geom.Pt(2, 2), hex.PointyTopNorthEast) // (2,1)
hex.OffsetOddR.Neighbor(geom.Pt(2, 3), hex.PointyTopNorthEast) // (3,2)
```

The same two answers as `northEast`, for code that works on the stored array and never leaves it.

![The level of seven by five hexes drawn twice: numbered along the two axes its rows slant, and the block that would store them is nine columns wide, its unused corners shaded; numbered by column and row it is the array](rows-light.svg "The level in both systems. The last tile is `(4,4)` along the axes and `(6,4)` in the array; the shaded hexes are the storage the axes would need and the level never fills.")
{.plain}

## Turns

Then the player builds. A watchtower takes four hexes in the shape of an L, and the player turns it before putting
it down:

```go
tower := []hex.Hex{hex.Pt(0, 0), hex.Pt(1, 0), hex.Pt(2, 0), hex.Pt(2, -1)}

for i, h := range tower {
	turned[i] = h.Turn(1) // (0,0) (0,1) (0,2) (1,1)
}
```

That is a sixth of a turn about the origin, and on a hex map it is exact. The three coordinates only change places
and signs, so there is no angle and nothing to round. Six turns give the tower back, and a negative count turns the
other way.

The turn goes by increasing angle, as the directions are numbered. On a screen, where Y points down, that looks
clockwise.

A tower is not built at the origin. Moved to its site, it turns about any hex:

```go
site := hex.Pt(4, 2)

for i, h := range tower {
	placed[i] = h.Add(site).TurnAround(site, 2) // (4,2) (3,3) (2,4) (3,4)
}
```

An L has a twin that no turn reaches, its mirror image. A reflection keeps one coordinate and swaps the other two:

```go
for i, h := range tower {
	mirrored[i] = h.ReflectQ() // (0,0) (1,-1) (2,-2) (2,-1)
}
```

![The L-shaped tower of four hexes three times, each with its outline before: turned a sixth about the origin, moved to its site and turned two sixths about it, and reflected across the q-axis](turned-light.svg "The tower above, dashed where it was: `Turn(1)`, `TurnAround(site, 2)` and `ReflectQ`, drawn from what each returns.")
{.plain}

## Chunks

Then the intruder flees, and the map grows past one screen. A large world is stored in pieces.

Hexagons cover the plane with no gaps, and so do hexagons made of hexagons. Lay ranges of one radius side by side,
and they cover every hex exactly once.

So a range is a natural chunk, and the chunks form a hex grid of their own:

```go
fled := hex.Pt(20, 5)

fled.Chunk(8)      // (1,1), the chunk holding it, as a hex of the coarser grid
fled.ChunkIndex(8) // 91, its slot in a slice of hex.RangeLen(8), the same in every chunk
fled.ChunkLocal(8) // (-5,4), from the center of its chunk
```

The 7 651 hexes within fifty of the guard fall into 43 chunks of radius 8, 25 of them whole. No two hexes share
both a chunk and a slot, and every hex is found again from its pair.

All of it is integer arithmetic, with no table and no search. A world keeps its tiles in a `map[hex.Hex][]Tile`, a
slice of 217 for each chunk, the `RangeLen(8)`. Reading any hex takes two steps: find the chunk, then the slot.

The same methods also give you a map that wraps around. It is one chunk, repeated over the plane:

```go
edge := hex.Pt(8, 0)
step := edge.Add(hex.Pt(1, 0)) // (9,0)

step.ChunkLocal(8) // (-8,8), on the far side
step.ChunkIndex(8) // 17
```

A unit that steps off the edge is on the far side, and `ChunkIndex` finds its tile in the one slice. You wrap
nothing yourself. Sight and distance across the seam, though, are yours to define.

![A stretch of the map tiled with hexagonal chunks of radius 8, the chunk holding the fled intruder outlined with the intruder and the center of the chunk marked, and beside it one chunk as a map that wraps, with a step past its edge landing on the far side](chunks-light.svg "The fled intruder in its chunk, `(-5,4)` from the center, and a map of radius 8 that wraps: the step past `(8,0)` is read at `(-8,8)`, drawn from what `Chunk` and `ChunkLocal` return.")
{.plain}

## Cost

Then the map is asked all of this every frame, for every unit. What does an answer cost?

| | ns | allocations |
|---|---|---|
| `guard.DistanceTo(fled)` | 1.9 | 0 |
| `fled.Turn(1)` | 2.0 | 0 |
| `hex.OffsetOddR.To(fled)` | 1.9 | 0 |
| `fled.ChunkIndex(8)` | 2.0 | 0 |
| `hex.FracPt(q, r).Round()` | 3.0 | 0 |
| `fled.Chunk(8)` | 4.4 | 0 |
| `guard.Neighbors()` | 15 | 0 |
| `guard.Range(8)`, 217 hexes | 330 | 1 |
| `guard.RangeSeq(8)`, ranged over | 85 | 0 |

A few nanoseconds for anything about one hex, the six neighbors included. They come back as an array, not a slice,
so there is nothing to allocate.

The last two rows are the same 217 hexes. The slice costs four times the iterator, by their two rows. **A loop that only
reads the hexes ranges over the `Seq` form.**

## Not included

One snippet of this post is not from the library: the two lines that turn a pixel into `q` and `r`. That is on
purpose. `hexagon` is the arithmetic of the coordinates and nothing else. It knows no pixels, no sizes and no
orientation, and it stores nothing.

Keeping them out keeps a `hex.Hex` two integers that compare with `==` and work as a map key.

Where a hex is drawn, what it holds and how to path across a map of them belong to
[`gravitton/grid`](https://github.com/gravitton/grid#readme), which uses `hexagon` for its hexagonal layouts.

Its layout is those two lines, for both orientations and every coordinate system. Over the million points above, it
names the same hex as the conversion by hand, every time.

The map the guard stands on is a grid, and it can be drawn as squares, isometric tiles or these hexes.
{{< post "grid-layouts" "The next post" >}} shows them side by side.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/08-hexagonal-grids/code),
pinned to `hexagon v1.10.0`, with `grid v1.9.0` for the check of the conversion, run on an Apple M3 with Go 1.27.5;
each timing is the median of five runs.

