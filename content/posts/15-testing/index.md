---
title: "Testing libraries in Go"
date: 2027-02-16
lastmod: 2027-02-16
slug: testing
draft: true
description: "A test of a room's corner fails on a correct answer. From there to properties, fuzzing against a reference, pinned allocations and full coverage: 2 114 tests across eight Go libraries, and what each kind catches."
repository: assert
series: libraries
keywords: ["Go testing", "test coverage", "100% test coverage", "pinned allocations", "property-based testing", "fuzzing", "AllocsPerRun", "test assertions", "testify alternative", "table-driven tests", "CI", "assert"]
---

Every post in this series has quoted what a library returns: a contact, a field of view, a path. The game takes
those answers every frame, without checking them. Something has to check them first.

It starts with the simplest test there is. The scout moves one cell diagonally, and the test says where it lands:

```go
scout := geom.Pt(4, 4)

assert.Equal(t, scout.Add(geom.Vec(1, 1)), geom.Pt(5, 5)) // passes
```

One call, one answer, checked. Testing is done.

Then the same question in floats. A room is built from two corners, and the test asks for one of them back:

```go
room := geom.RectangleFromMinMax(geom.Pt(851.43, 30.29), geom.Pt(1274.32, 989.16))

assert.Equal(t, room.TopLeft(), geom.Pt(851.43, 30.29)) // fails
```

The failure prints both sides:

```
Should be equal
  actual: geom.Point[float64]{X:851.4300000000001, Y:30.29000000000002}
expected: geom.Point[float64]{X:851.43, Y:30.29}
```

Is the library wrong? No. A rectangle keeps its center and its size, not its corners, and the
[corner comes back](../closed-boundaries/#corners) one rounding away. The answer is right. The test is wrong.

## Assertions

The test compared bits. The library promises an answer within its tolerance, so the test has to use the same
tolerance:

```go
geomtest.AssertPoint(t, room.TopLeft(), geom.Pt(851.43, 30.29)) // passes
```

[`geomtest`](https://pkg.go.dev/github.com/gravitton/geometry/geomtest) has one assertion like it for every type of
[`gravitton/geometry`](https://github.com/gravitton/geometry#readme).

Under it is [`gravitton/assert`](https://github.com/gravitton/assert#readme), which every module of the series
tests with. It has no dependencies and one rule: when it cannot check an argument, the assertion fails. It does not
pass, and it does not panic.

Why not testify, which most Go tests are written with? Ask both the same thing, whether a distance is five:

```go
distance := geom.Pt(0.0, 0.0).DistanceTo(geom.Pt(3.0, 4.0)) // 5

assert.Equal(t, distance, 5)  // passes
testify.Equal(t, 5, distance) // fails
```

```
Not equal:
expected: int(5)
actual  : float64(5)
```

Testify takes both sides as `any`, so the 5 arrives as an `int` and is compared with a `float64` when the test
runs.

Here both sides have the same type parameter, so the 5 becomes a `float64`, the type of the value under test. A
real mismatch, an `int` against an `int64`, does not compile.

The value under test comes first and the expected one second, the order the failure prints them in. A message
goes in front of the failure:

```go
assert.Equal(t, geom.Pt(1, 2), geom.Pt(1, 3), "after the move: ")
// after the move: Should be equal
```

Messages are joined in the order given, so helpers can build a path. A helper for a box checks each corner, and
adds `"Min: "` or `"Max: "` to the message it was given:

```go
assertBox(t, geom.Bx(geom.Pt(1, 2), geom.Pt(3, 4)), geom.Bx(geom.Pt(1, 3), geom.Pt(3, 4)), "the cell: ")
// the cell: Min: Should be equal
```

The failure names the corner, and the helper printed nothing itself.

An assertion takes anything with `Helper` and `Errorf`. That is how the code of this post prints these failures
from a `main` function.

Now the test asks what the library promises. But it asks about one room, and the game builds thousands.

## Properties

An example says what one call returns. A property says what every call must satisfy.

The [closed boundary](../closed-boundaries/) gives one: a point is inside a shape exactly when its distance to the
shape is zero. So the test asks that of a thousand points around the room, its corners among them:

```go
for _, p := range points {
	assert.Equal(t, room.DistanceTo(p) == 0, room.Contains(p))
}
// 1 000 points, no failure
```

Two methods that must agree check each other, and neither needs an expected value written by hand. Every shape of
`geometry` runs the same loop.

A round-trip is another. Every hex within fifty of the origin goes into each of the
[seven coordinate systems](../hexagonal-grids/#storage) and back:

```go
origin := hex.Pt(0, 0)
systems := hex.CoordinateSystems()

for h := range origin.RangeSeq(50) {
	for _, system := range systems {
		assert.Equal(t, system.From(system.To(h)), h)
	}
}
// 7 651 hexes, 53 557 assertions, no failure
```

The rest are of a few kinds:

- **A rule reads the same from either end.** Sight from `a` to `b` is sight from `b` to `a`; two shapes intersect
  in either order.
- **A count holds.** `Range(10)` has `RangeLen(10)` hexes, and `RangeSeq(10)` yields the same ones.
- **A structure answers as a scan does.** The [spatial hash](../spatial-hash/) finds exactly the pairs a loop over
  all of them finds.

A property that several types share is written once, against a private interface they all implement. So one
function tests `DistanceTo` against `Contains` on every shape.

But somebody chose these points and these hexes. The input that breaks a rule is the one nobody chose.

## Fuzzing

Line of sight on a hex grid has two answers in the library. `FieldOfView` sweeps every hex in a radius at once.
`HasLineOfSight` answers for one pair at a time, along the segment between them, and is much slower. They share no
code, so each can check the other.

The fuzz target builds a map from six numbers: a source, a radius, and three that lay the walls out in parallel
lines:

```go
source := hex.Pt(q, r)
blocked := func(h hex.Hex) bool {
	return geom.FloorMod(h.Q*factorQ+h.R*factorR, modulus) == 0
}
```

Then it asks both answers and wants the same hexes, in the same order:

```go
var expected []hex.Hex
for distance := range radius + 1 {
	for h := range source.RingSeq(distance) {
		if source.HasLineOfSight(h, blocked) {
			expected = append(expected, h)
		}
	}
}
assert.Equal(t, source.FieldOfView(radius, blocked), expected)
```

Over a thousand maps, its four seeds and random ones, the two find the same 206 090 hexes. That holds the sweep to
the three rules of [the line of sight](../hex-line-of-sight/#rule). Break one, and the fuzzer finds a map where the
two answers part.

The seeds run with every `go test`. The fuzzer looks for more: three seconds for each target in CI, and as long as
a machine is free with `go test -fuzz`. The libraries have 58 targets, one for every rule that can also be answered
a second, slower way.

Right answers, then. But a frame has sixteen milliseconds, and a right answer that allocates on every call eats
them.

## Allocations

`RangeSeq` promises to allocate nothing, and `Range` to allocate its slice once. A promise in a comment is broken
the day someone adds a closure. So the promise is a test:

```go
assert.Allocates(t, func() {
	for h := range origin.RangeSeq(10) {
		sinkHex = h
	}
}, 0) // passes

assert.Allocates(t, func() {
	sinkHexes = origin.Range(10)
}, 1) // passes
```

The result is stored in a package-level variable, so the compiler cannot skip the work. The count is the average of
a hundred runs, taken by `testing.AllocsPerRun`, and it has to match exactly. Pin `Range` at none, and the test
says what changed:

```
Should allocate
  actual: 1
expected: 0
```

The race detector allocates on its own, so under it the assertion passes without counting, and the same tests run
in both modes.

The libraries hold 475 of these pins. The allocation columns of the posts are the same counts, with a benchmark
around them.

Right and allocation-free, on this machine. The game also runs on another one. So CI runs every test on amd64 and
on arm64, and [scans](../fused-multiply-add/#scan) both builds for the instruction that makes them differ.

But a test only checks the code it reaches. Which code is that?

## Coverage

All of it. Every module is covered to 100% of its statements.

The tests use the exported API alone. So a statement no test reaches is one no caller can reach either. It is dead
code, or a branch for a case that cannot happen. **Full coverage is a design check, not a badge.**

The printed percentage rounds, though. One missed statement of 2 000 still prints `100.0%`, and `geometry` has
6 026. The check that finds it is one line:

```shell
go test -coverprofile=c.out ./... && grep ' 0$' c.out
```

A line of the profile that ends in `0` is a block no test ran. The grep prints nothing when there is none.

Counted from the tagged source, by the code of this post:

| Module | Tests | Sections | Fuzz | Benchmarks | Examples | Pins | Statements | Missed |
|---|---|---|---|---|---|---|---|---|
| `geometry` | 1 406 | 4 852 | 19 | 32 | 34 | 193 | 6 026 | 0 |
| `hexagon` | 105 | 477 | 11 | 35 | 38 | 44 | 561 | 0 |
| `grid` | 171 | 682 | 14 | 50 | 31 | 90 | 1 528 | 0 |
| `spatial` | 39 | 134 | 2 | 8 | 7 | 14 | 396 | 0 |
| `container` | 50 | 179 | 10 | 10 | 4 | 24 | 209 | 0 |
| `ecs` | 277 | 1 143 | 2 | 50 | 24 | 107 | 2 641 | 0 |
| `errors` | 35 | 115 | 0 | 0 | 16 | 3 | 202 | 0 |
| `assert` | 31 | 104 | 0 | 0 | 41 | 0 | 430 | 0 |

A test is a `Test` function, a section a `t.Run` inside one, and a pin a call of `assert.Allocates`,
`AllocatesRuns` or `testing.AllocsPerRun`.

Each kind finds what the others cannot:

- coverage, the code nothing reaches;
- a property, the rule two methods disagree on;
- fuzzing, the input nobody thought of;
- a pin, the allocation that crept in;
- CI, the bit that differs between two machines.

None of them says whether your game still compiles after an upgrade. The libraries changed a lot after v1, and
{{< post "breaking-changes-after-v1" "the next post" >}} is about what that cost their callers.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/15-testing/code), which
counts and runs the tests of `geometry v1.27.0`, `hexagon v1.10.0`, `grid v1.9.0`, `spatial v0.2.0`,
`container v1.2.0`, `ecs v0.2.0`, `errors v1.6.0` and `assert v1.9.0` from the module cache, with Go 1.27.5 on an
Apple M3. The comparison is with `testify v1.12.1`, its failure shortened to the three lines that say why.



