---
title: "Fused multiply-add in Go"
date: 2026-11-24
lastmod: 2026-12-16
slug: fused-multiply-add
draft: false
description: "Cross a vector with itself. On an Apple Silicon Mac, Go says the answer is not zero for 999 of every 1 000 vectors. The same float bits on amd64 and arm64 take one rule: round every product before it is added."
repository: geometry
keywords: ["Go", "fused multiply-add", "FMA", "floating point determinism", "arm64", "amd64", "GOAMD64", "cross-platform", "replay", "lockstep", "same float bits on amd64 and arm64"]
---

Say the game gets replays, so a player can watch a match again. Storing where every unit stood in every frame is
a lot of data. Storing what the players pressed is a few bytes a frame, and the game plays the match again from
them. Multiplayer can work the same way, in lockstep: every machine runs the whole game, and only the inputs
travel.

Both rest on one promise. The same inputs give the same game.

On the laptop it holds. Nothing in the game is random, so the match plays back the same, every time. Replays are
done.

Then the recording goes to a server, and a unit that stood at one point stands at another.

The difference is one bit, in one expression, the sum of two products:

```go
//go:noinline
func dot(a, x, b, y float64) float64 {
	return a*x + b*y
}

dot(0.1, 0.1, 0.3, 0.3) // 0.09999999999999999 on arm64
```

That is the squared length of the vector (0.1, 0.3), and it is not 0.1 but the float64 just below it. The directive
only keeps the compiler from folding the numbers at build time, which it does with exact arithmetic. A game's
numbers arrive at run time.

Round each product before the sum and it is 0.1:

```go
float64(a*x) + float64(b*y) // 0.1
```

The two are one bit apart, `0x3fb9999999999999` and `0x3fb999999999999a`.

Which one is right? Neither. The Go specification allows both.

## Fusing

The [Go specification](https://go.dev/ref/spec#Arithmetic_operators) says it in one sentence that is easy to read past:

> An implementation may combine multiple floating-point operations into a single fused operation, possibly across
> statements, and produce a result that differs from the value obtained by executing and rounding the instructions
> individually.

A fused multiply-add computes `x*y + z` with one rounding at the end instead of one after the product and one after
the sum. The arithmetic instructions the compiler emits for `dot` on each target:

```text
arm64     FMULD FMADDD
amd64 v1  MULSD MULSD ADDSD
amd64 v3  MULSD VFMADD231SD
```

On arm64 the second product goes into `FMADDD` exact, and only the first is rounded. amd64 fuses too, when the
binary is built with `GOAMD64=v3`. The default, `v1`, has no such instruction, so most servers and CI runners never
see it.

So the laptop and the server run the same source and different arithmetic. Where does it hurt most? Where the answer
should be exactly zero.

## Rounding

A unit walks along a wall, its velocity copied from the wall's direction. Is it moving along the wall? Cross the
two, and a vector crossed with itself is `x*y - y*x`, a number subtracted from itself:

```go
//go:noinline
func cross(x, y float64) float64 {
	return x*y - y*x
}

cross(13.5, 1.9) // -2.220446049250313e-16 on arm64
```

Not zero. Out of a million vectors crossed with themselves on arm64, it is not zero for 998 919. On an amd64
server the same code prints zero every time.

The cross product is the side-of-line test. Every point-in-polygon test, every segment crossing and every winding
order rests on its sign. So a sign that depends on the CPU is a collision that depends on the CPU: a replay that
diverges, a lockstep match that desyncs, a test that passes on CI and fails on a Mac.

Why is it not zero? One product goes into the instruction exact and the other is rounded first. The two are no
longer the same number, and their difference is the rounding error of one of them.

The next sentence of the specification gives the fix:

> An explicit floating-point type conversion rounds to the precision of the target type, preventing fusion that
> would discard that rounding.

So say where to round:

```go
float64(x*y) - float64(y*x) // 0 on every architecture
```

All million vectors now cross to zero. The conversion looks like a no-op, a `float64` converted to `float64`, and
that is exactly why it reads as a mistake to the next person editing the code. It is the only portable way to say
"round here".

That is the rule of [`gravitton/geometry`](https://github.com/gravitton/geometry#readme): **every product is
rounded before it is added.** It did not always follow it.

![A number line magnified around the product of 13.5 and 1.9: the exact product lies a little right of the nearest float64. Rounded twice, both products land on that float and their difference is zero; fused, one stays exact and the difference is the gap between them](rounding-light.svg "The product of the example, magnified until the gap between the exact `x·y` and the nearest `float64` is visible. Two roundings subtract a number from itself; one rounding subtracts it from its own exact value.")
{.plain}

## Lerp

Then the camera follows the player, easing toward it a fraction each frame. That is an interpolation, and until
v1.15 the library wrote `Lerp` the way everyone writes it:

```go
//go:noinline
func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

a, b, t := 848.0157632475306, 168.28576753700364, 0.8943908746796574

lerp(a, b, t)      // 240.0714578379926
geom.Lerp(a, b, t) // 240.07145783799263
```

One bit, and the camera stands somewhere else on another machine. The plain expression differs from today's
rounded `geom.Lerp` in 136 634 of a million calls, one in seven. Here the product lands in the add, and the same
line is a single `VFMADD231SD` on amd64 v3.

In v1.15 the library wrapped every product that feeds a sum: `Lerp`, squared distances, matrix products, the
circle intersections. It is one line of the
[changelog](https://github.com/gravitton/geometry/blob/main/CHANGELOG.md#v1150-2026-10-04).

Wrapped, and done? The specification said one more thing: possibly across statements.

## Statements

"Across statements" is not a figure of speech. Test the library's interpolation against one of your own, with inputs
drawn from a random generator:

```go
a, b, t = random.Float64()*1000, random.Float64()*1000, random.Float64()
geom.Lerp(a, b, t) != a+float64((b-a)*t) // true one time in five
```

It fails one time in five, against a library that rounds every product.

Why? `b` is a product itself, made one line up. In the test's own expression the compiler fused that product into
the subtraction `b-a`, so that `b` was never rounded. The `b` that `Lerp` got was.

Round the inputs and the two agree:

```go
a, b, t = float64(random.Float64()*1000), float64(random.Float64()*1000), random.Float64()
```

**Every product feeding a sum has to be wrapped, including the ones in the statement before.**

The product need not even be yours.

## Math

Then a ship turns toward its target. `Rotate` takes a sine and a cosine, `Length` the root of a sum of squares,
`Angle` an arctangent, and until v1.23 they came from `math.Sincos`, `math.Hypot` and `math.Atan2`.

The math package is compiled under the same specification as everything else, and most of it is plain Go, so on
arm64 its polynomials fuse too:

```go
angle := 382.8909147898785
math.Sincos(angle)           // -0.37406552961598544, 0.9274022749341907
geom.Vec(1, 0).Rotate(angle) // 0.9274022749341907, -0.37406552961598538
```

Over a million calls, `math.Sincos` differs from the rotation in 20 310, `math.Hypot` from `Length` in 42 920
and `math.Atan2` from `Angle` in 11 950. Each is a last bit, and each is a point placed from an angle that lands
somewhere else on another machine.

So the rule goes one level down: v1.23 carries
[its own copies of the three](https://github.com/gravitton/geometry/blob/main/std.go), ported from the Go source with
every product wrapped, and `hypot` written as amd64 computes it in assembly. The package documentation makes the
promise without an exception: the same inputs give the same bits on every architecture, angles and lengths included.

![Three horizontal bars of the calls out of a million in which the math package gives another last bit than geom: Sincos from Rotate, Hypot from Length and Atan2 from Angle](drift-light.svg "The calls of the million in which the math package and geom part.")
{.plain}

## Cost

Copies of the math package, with every product rounded. What does that cost? For a product, nothing measurable. For
the copies, a few nanoseconds:

| | ns |
|---|---|
| `lerp(a, b, t)`, fused | 1.87 |
| `geom.Lerp(a, b, t)`, rounded | 1.91 |
| `Rotate` by hand, through `math.Sincos` | 5.56 |
| `Rotate`, rounded | 9.19 |

Nothing here allocates. The fused `Lerp` saves one instruction, and one instruction is not what a 2D game is
waiting for. A rotation costs about four nanoseconds more, a difference of the two rows, which a game turning a few
thousand sprites a frame pays in microseconds.

A rule this cheap is easy to break by accident.

## Scan

A rule nobody can see erodes. The next contributor writes `x*x + y*y`, the tests pass on their machine, and the
bits drift again. So the rule is checked, not remembered.

The [shared CI workflow](https://github.com/gravitton/.github/blob/main/.github/workflows/go.yml) compiles every
package twice, for arm64 and for amd64 v3, with `-gcflags=-S`, and keeps every fused instruction that lands in the
library's own functions:

```shell
GOARCH=arm64 go test -c -o /dev/null -gcflags=-S "$pkg" 2>&1 | grep -E 'FN?M(ADD|SUB)[DS]'
GOARCH=amd64 GOAMD64=v3 go test -c -o /dev/null -gcflags=-S "$pkg" 2>&1 | grep -E 'VFN?M(ADD|SUB)[0-9]+S[DS]'
```

The first line finds the fused instructions of arm64, the second those of amd64. The workflow's own step also
drops what lands in the code of other packages.

The list of source lines is diffed against `.github/fused.txt`, a short file of the fusions that are harmless,
such as a halving or a sum of integers, keyed by the source text so it survives edits elsewhere in the file. A
pull request that adds one fused line fails the build, and the line it names is the one to wrap. The step lives in
the shared workflow, so every library gets it.

Record on the laptop, play back on the server: the same inputs give the same bits, angles and lengths included.
With [closed boundaries](../closed-boundaries/), it makes an answer that depends neither on how you ask the
question nor on where.

The replay holds. What it replays, every frame, is whether two things touch, which is
{{< post "collisions" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/04-fused-multiply-add/code),
pinned to `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of five runs. CI runs it
on amd64, where every count is zero.
