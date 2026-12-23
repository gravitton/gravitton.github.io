---
title: "Fused multiply-add in Go"
date: 2026-11-24
lastmod: 2026-12-23
slug: fused-multiply-add
draft: false
description: "Cross a vector with itself. On an Apple Silicon Mac, Go says the answer is not zero for 999 of every 1 000 vectors. The same float bits on amd64 and arm64 take one rule: round every product before it is added."
repository: geometry
series: libraries
keywords: ["Go", "fused multiply-add", "FMA", "floating point determinism", "arm64", "amd64", "GOAMD64", "cross-platform", "replay", "lockstep", "same float bits on amd64 and arm64"]
---

Say the game gets replays, so a player can watch a match again. Storing where every unit stood in every frame is a
lot of data. Storing what the players pressed is a few bytes a frame, and the game plays the match again from that.

Multiplayer can work the same way. Every machine runs the whole game, and only the inputs travel. That is called
lockstep.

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

That is the squared length of the vector (0.1, 0.3). It should be 0.1, and it is the float just below.

The `noinline` line only stops the compiler from working out the sum at build time, which it does exactly. A game's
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

A fused multiply-add computes `x*y + z` in one instruction and rounds once, at the end. In two steps it would round
twice, after the product and after the sum.

These are the instructions the compiler emits for `dot`:

```text
arm64     FMULD FMADDD
amd64 v1  MULSD MULSD ADDSD
amd64 v3  MULSD VFMADD231SD
```

On arm64 the first product is rounded, and the second goes into `FMADDD` exact, with no rounding.

amd64 can fuse too, but only when the binary is built with `GOAMD64=v3`. The default, `v1`, has no such
instruction, so most servers and CI runners never see it.

So the laptop and the server run the same code and do different arithmetic. Where does it hurt most? Where the
answer should be exactly zero.

## Rounding

A unit walks along a wall, its velocity copied from the wall's direction. Is it moving along the wall?

The cross product answers that: it is zero for two vectors along the same line. A vector crossed with itself is
`x*y - y*x`, a number minus itself:

```go
//go:noinline
func cross(x, y float64) float64 {
	return x*y - y*x
}

cross(13.5, 1.9) // -2.220446049250313e-16 on arm64
```

Not zero. Cross a million vectors with themselves on arm64, and 998 919 of the answers are not zero. On an amd64
server the same code gives zero every time.

It matters because the sign of a cross product says which side of a line a point is on. Every point-in-polygon
test, every segment crossing and every winding order rests on that sign.

If the sign depends on the CPU, so does the collision. A replay takes another course, a lockstep match falls out of
step, a test passes on CI and fails on a Mac.

Why is it not zero? The two products are the same number. But one is rounded first, and the other goes into the
instruction exact. Subtract them, and the rounding error is what is left.

The next sentence of the specification gives the fix:

> An explicit floating-point type conversion rounds to the precision of the target type, preventing fusion that
> would discard that rounding.

So say where to round:

```go
float64(x*y) - float64(y*x) // 0 on every architecture
```

All million vectors now cross to zero.

Converting a `float64` to a `float64` looks like it does nothing, and the next person to edit the code may well
remove it as a mistake. It is the only portable way to say "round here".

That is the rule of [`gravitton/geometry`](https://github.com/gravitton/geometry#readme): **every product is
rounded before it is added.** It did not always follow it.

![A number line magnified around the product of 13.5 and 1.9: the exact product lies a little right of the nearest float64. Rounded twice, both products land on that float and their difference is zero; fused, one stays exact and the difference is the gap between them](rounding-light.svg "The product of the example, magnified until the gap between the exact `x·y` and the nearest `float64` is visible. Two roundings subtract a number from itself; one rounding subtracts it from its own exact value.")
{.plain}

## Lerp

Then the camera follows the player, and moves a fraction of the way toward it each frame. That is an interpolation,
and until v1.15 the library wrote `Lerp` the way everyone writes it:

```go
//go:noinline
func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

a, b, t := 848.0157632475306, 168.28576753700364, 0.8943908746796574

lerp(a, b, t)      // 240.0714578379926
geom.Lerp(a, b, t) // 240.07145783799263
```

One bit, and the camera stands somewhere else on another machine. Over a million calls, the plain version differs
from today's `geom.Lerp` in 136 634, one in seven.

This one is not only a Mac's problem. Built for amd64 v3, the same line is a single `VFMADD231SD`.

In v1.15 the library began to round every product that goes into a sum: in `Lerp`, squared distances, matrix
products and circle intersections. It is one line of the
[changelog](https://github.com/gravitton/geometry/blob/main/CHANGELOG.md#v1150-2026-10-04).

Rounded, and done? The specification said one more thing: possibly across statements.

## Statements

It means that literally. Test the library's interpolation against one of your own, with random inputs:

```go
a, b, t = random.Float64()*1000, random.Float64()*1000, random.Float64()
geom.Lerp(a, b, t) != a+float64((b-a)*t) // true one time in five
```

The two differ one time in five, although both round the product before the sum.

Why? Look one line up. `b` is a product too, a random number times 1000. In the test's own expression, the compiler
fused that product into the subtraction `b-a`, so there `b` was never rounded. The `b` that `Lerp` got was.

Round the inputs and the two agree:

```go
a, b, t = float64(random.Float64()*1000), float64(random.Float64()*1000), random.Float64()
```

**Every product that goes into a sum has to be rounded, even one made in the statement before.**

The product need not even be yours.

## Math

Then a ship turns toward its target. `Rotate` needs a sine and a cosine, `Length` a square root, and `Angle` an
arctangent. Until v1.23 they came from `math.Sincos`, `math.Hypot` and `math.Atan2`.

Most of the `math` package is plain Go, compiled by the same rules as your own code. So on arm64 its products fuse
too:

```go
angle := 382.8909147898785
math.Sincos(angle)           // -0.37406552961598544, 0.9274022749341907
geom.Vec(1, 0).Rotate(angle) // 0.9274022749341907, -0.37406552961598538
```

How often? Over a million calls, `math.Sincos` differs from `Rotate` in 20 310, `math.Hypot` from `Length` in
42 920, and `math.Atan2` from `Angle` in 11 950. It is only ever the last bit, and each time a point lands
somewhere else on another machine.

So v1.23 carries [its own copies of the three](https://github.com/gravitton/geometry/blob/main/std.go). They are
the Go source with every product rounded, and `hypot` is written the way amd64 computes it in assembly.

Now the package documentation can promise it without an exception: the same inputs give the same bits on every
architecture, angles and lengths included.

![Three horizontal bars of the calls out of a million in which the math package gives another last bit than geom: Sincos from Rotate, Hypot from Length and Atan2 from Angle](drift-light.svg "The calls of the million in which the math package and geom part.")
{.plain}

## Cost

Every product rounded, and three functions of `math` copied. What does that cost?

| | ns |
|---|---|
| `lerp(a, b, t)`, fused | 1.87 |
| `geom.Lerp(a, b, t)`, rounded | 1.91 |
| `Rotate` by hand, through `math.Sincos` | 5.56 |
| `Rotate`, rounded | 9.19 |

For `Lerp`, nothing a 2D game would notice: the fused version saves one instruction. A rotation costs about four
nanoseconds more, by the last two rows. A game that turns a few thousand sprites a frame pays that in microseconds.
Nothing here allocates.

The rule is cheap to keep. It is just as easy to break by accident.

## Scan

Someone writes `x*x + y*y`, the tests pass on their machine, and the bits drift again. So nobody has to remember
the rule. CI checks it.

The [shared CI workflow](https://github.com/gravitton/.github/blob/main/.github/workflows/go.yml) compiles every
package twice, for arm64 and for amd64 v3. It prints the assembly with `-gcflags=-S` and searches it for fused
instructions:

```shell
GOARCH=arm64 go test -c -o /dev/null -gcflags=-S "$pkg" 2>&1 | grep -E 'FN?M(ADD|SUB)[DS]'
GOARCH=amd64 GOAMD64=v3 go test -c -o /dev/null -gcflags=-S "$pkg" 2>&1 | grep -E 'VFN?M(ADD|SUB)[0-9]+S[DS]'
```

The first line finds those of arm64, the second those of amd64. The real step also drops the ones that belong to
other packages.

Some fusions are harmless, such as a halving or a sum of integers. Those are listed in a short file,
`.github/fused.txt`, by the text of their line, so the list survives edits elsewhere.

Any other fused line fails the build, and the build names the line to fix. The step is part of the shared workflow,
so every library gets it.

Record on the laptop, play back on the server, and every unit stands where it stood. With [closed
boundaries](../closed-boundaries/), an answer now depends neither on how you ask the question nor on where.

The replay holds. What it replays, every frame, is whether two things touch, which is
{{< post "collisions" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/04-fused-multiply-add/code),
pinned to `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of five runs. CI runs it
on amd64, where every count is zero.

