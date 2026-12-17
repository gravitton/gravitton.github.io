---
title: "Generics over number types in Go"
date: 2026-11-10
lastmod: 2026-12-16
slug: generic-numbers
draft: false
description: "A one-line generic method costs four times its hand-written twin, because the inliner prices a dead branch. Profile-guided optimization takes it all back."
repository: geometry
keywords: ["Go generics", "generics over number types", "performance", "inlining", "profile-guided optimization", "PGO", "GC shape", "geometry"]
---

A game counts in two kinds of number from its first day. A tile on the map is a whole step, a position on the
screen is not.

[`gravitton/geometry`](https://github.com/gravitton/geometry#readme) writes every method once for both. A
`Point[int]` is a tile, a `Point[float64]` is a position, and the type parameter is the only difference.

That raises a fair worry. Go's generics are often said to be slow, and a geometry library is called from the
hottest loops a game has. If the `T` costs something on every call, it is the wrong design, however much code it
saves.

So write one generic method the way the library writes it, and measure.

## Cast

Start with something every game does, scaling a vector. On a position a vector times a factor is two products. On
a tile the product has to land on a tile again. One method has to do both:

```go
type vector[T geom.Number] struct {
	X, Y T
}

func (v vector[T]) multiply(factor float64) vector[T] {
	return vector[T]{
		cast[T](float64(v.X) * factor),
		cast[T](float64(v.Y) * factor),
	}
}
```

The multiplication is done in `float64`, since the factor is one, and stored back into `T`. What "stored back"
means is the only thing that differs between a tile and a position, and it lives in `cast`.

The first try is the conversion Go already has:

```go
func cast[T geom.Number](value float64) T {
	return T(value)
}

vector[int]{3, 4}.multiply(1.5)     // ⟨4,6⟩
vector[float64]{3, 4}.multiply(1.5) // ⟨4.5,6⟩
```

The position is right and the tile is not. A conversion to an integer drops the fraction, so four and a half
lands on four, where the nearest tile is five. So round:

```go
func cast[T geom.Number](value float64) T {
	return T(math.Round(value))
}

vector[int]{3, 4}.multiply(1.5)     // ⟨5,6⟩
vector[float64]{3, 4}.multiply(1.5) // ⟨5,6⟩
```

Now the tile is right, and the position has lost its half. **Rounding is for integers alone, so `cast` has to ask
what `T` is.**

And it has to ask for free, since every method that stores two coordinates calls it twice. `reflect` answers at
run time, on every call. `unsafe.Sizeof` gives eight bytes for an `int64` and a `float64` alike. A type switch on
`any(T(0))` misses a `type meters float64`, which the constraint lets in.

Arithmetic answers it:

```go
func isInteger[T geom.Number]() bool {
	return T(1)/T(2) == 0
}
```

One half is zero in integer division and a half in floating point. For each instantiation it is a constant, and
the compiler deletes the branch it can never take:

```go
func cast[T geom.Number](value float64) T {
	if isInteger[T]() {
		return T(math.Round(value))
	}

	return T(value)
}

vector[int]{3, 4}.multiply(1.5)     // ⟨5,6⟩
vector[float64]{3, 4}.multiply(1.5) // ⟨4.5,6⟩
```

Two answers from one method. Four and a half rounds to five on the tile, and the position keeps it.

![The vector 3,4 scaled by 1.5 on a grid of tiles, drawn three times with where the tile and the position land: converted, the tile drops to 4,6; rounded, the position moves to 5,6; cast, the tile is at 5,6 and the position stays at 4.5,6](cast-light.svg "The three tries at `cast`, each with where `⟨3,4⟩` times 1.5 lands as a tile and as a position. Only the last is right for both.")
{.plain}

One input is still wrong. A float can be NaN or infinite, and no integer is either, so Go leaves the conversion
to the platform: on arm64 a NaN becomes zero and an infinity the largest `int`, and amd64 gives other values.

A tile made of a NaN is a real cell somewhere on the map, and nothing says it came from a bug. So the integer
branch refuses it:

```go
func cast[T geom.Number](value float64) T {
	if isInteger[T]() {
		if !geom.IsFinite(value) {
			panic(geom.ErrNonFinite)
		}

		return T(math.Round(value))
	}

	return T(value)
}
```

A float `T` keeps its NaN, which is the float's own answer for no number.

That is `geometry` in small: `Vector[T]` is this type and `Cast` is this function. Since v1.24 `IsInteger` is
exported too, so a caller's own generic code can branch on the number type at the same price.

And the branch is free. The `float64` body of `Vector.Multiply` compiled for arm64 contains no rounding
instruction at all; the `int` body contains two `FRINTA`, one per coordinate.

One copy of every method, and the branch costs a float vector nothing. That should be the end of the post.
Measure anyway.

## Benchmark

A game calls these in its hottest loop, so measure one. The yardstick is the type you would have written without
generics, a plain struct of two floats with the same methods by hand:

```go
type position struct {
	X, Y float64
}

func (p position) multiply(factor float64) position {
	return position{p.X * factor, p.Y * factor}
}
```

Run each over 1 024 vectors, and take the time one vector costs:

| | Plain struct, ns | `geom.Vector[float64]`, ns |
|---|---|---|
| `Cross` | 0.72 | 1.17 |
| `Multiply` | 0.75 | 3.32 |

`Multiply` costs four times its hand-written twin, and nothing in it is slow. So what is?

You would suspect the copy first. Every method of the library returns a new vector where it could have changed its
receiver, and that sounds like a copy on every call.

So give the plain struct a twin that changes in place, through a pointer receiver, and measure three methods both
ways:

| | Returns a new value, ns | Changes its receiver, ns |
|---|---|---|
| `Add` | 0.68 | 0.74 |
| `Multiply` | 0.75 | 0.77 |
| `Normalize` | 1.15 | 1.61 |

The copy costs nothing, and the twin is the one that pays. A vector is two floats, passed and returned in
registers. A value whose address is taken stays in memory, even once its method is inlined, so every change in
place is a store and a load.

So it is not the copy. What is left of a one-line method, once its arithmetic is cleared? The call itself. Is
`Multiply` even inlined?

## Inlining

Ask the compiler, with `-gcflags=-m=2`:

```
cannot inline Vector[go.shape.float64].Multiply: function too complex: cost 120 exceeds budget 80
```

A one-line method costs 120 against a budget of 80, and the reason is the branch from above. **The inliner prices
a function before the dead branch is deleted.** So the `float64` instantiation pays for the `math.Round`, the
finiteness check and the panic it will never run.

`Cast` itself is cheap enough on arm64, at a cost of 38. But every method that stores two coordinates calls it
twice, and that is enough to cross the line. `Cross` calls it once and still comes to 97, over the
budget too. It pays the same call for less work, which is its smaller gap in the table.

Go compiles generics by GC shape: one body per underlying type, with a dictionary passed in for what differs.

The method a caller sees is a small wrapper around that shared body. The wrapper costs 63 and is inlined. The
body is the part over budget, and the call to it stays.

That is arm64, the Mac the game is written on. The server it runs on is likely amd64, and there it gets worse.

The reason has nothing to do with generics. `math.Round` rounds half away from zero. arm64 has an instruction
for that, `FRINTA`, and the compiler emits it.

x86 has rounding instructions, but none that rounds half away. So on amd64 `math.Round` is a call, a dozen
operations on the bits of the float.

The inliner sees that too. On amd64, `Cast` costs 109 instead of 38, over the budget on its own:

```
cannot inline Cast[go.shape.float64]: function too complex: cost 109 exceeds budget 80
```

Note the type: `float64`. The instantiation whose body is a plain conversion is not inlined, because its cost
includes a rounding function it never calls.

The bodies that call it climb with it, `Cross` to 116 and `Multiply` to 158. A float method on amd64 pays a call
for `Cast` inside the call for the method.

The CI runner of this blog is an amd64 machine. It is shared and slow, so only the ratio is worth reading: without
a profile, the generic `Cross` and `Multiply` both take four times the plain struct there, where `Cross` took less
than twice on arm64.

![Bars of the inlining cost of Cast, the Multiply wrapper and the Cross and Multiply bodies for float64 against the budget of 80, on arm64 and on amd64: two of four are over it on arm64, three of four on amd64](inlining-light.svg "What the inliner charges the `float64` instantiations on each architecture, read from the compiler's own messages. Only what stays left of the budget is inlined.")
{.plain}

## Profile

The budget of 80 is a guess the compiler makes without knowing which calls matter. A game knows: the methods it
calls in a hot loop are the ones that matter.

Profile-guided optimization takes that knowledge. Record a CPU profile of a representative run and put it next to
`main.go` as `default.pgo`. Since Go 1.21 `go build` uses it automatically, and raises the budget for the call
sites the profile marks hot.

```shell
go run -pgo=off . -cpuprofile default.pgo   # record the profile
go run .                                    # build with it
```

With the profile, the compiler inlines the generic `Multiply` and `Cross` into the loop. `Cross` falls from 1.17 ns
to 0.80 and `Multiply` from 3.32 ns to 0.73, against 0.72 and 0.75 for the plain struct. The generic version is as
fast as the hand-written one, as the package documentation says under Performance.

![Bars of the time a vector takes in Cross and in Multiply for the plain struct, the generic vector without a profile and the generic vector with default.pgo: the generic Multiply is four times the others without the profile and level with them with it](profile-light.svg "The same loop three ways. The profile brings the generic vector level with the plain struct.")
{.plain}

## Choices

The cost is real, and only a build with a profile is free of it. A library can answer it in three ways.

- **Write the hot methods per type.** `Vector[float64].Multiply` by hand, generic for the rest. It doubles the code
  that has to agree, in a library whose whole point is that methods agree, and Go has no specialization to make it
  automatic.
- **Make `Cast` cheaper to price.** The panic and the finiteness check are the guard against a NaN becoming an
  arbitrary integer; removing them trades a correct answer for a cheaper one in every integer method.
- **Leave the code generic and document the profile.** A game is the program that has a representative run to
  profile, and the methods it calls in a hot loop are exactly the ones the profile finds.

The library takes the third. The cost is measured, and a profile away from zero, and the generic code stays one
copy.

The type parameter decides one more thing than the rounding in `Cast`: how close to an edge a point can be and
still count as inside, which is {{< post "closed-boundaries" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/02-generic-numbers/code),
pinned to `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of five runs, and its
`default.pgo` is the profile it records. The inlining costs and the rounding instructions are the compiler's own,
from `go build -gcflags=-m=2` for each architecture and the disassembly of the arm64 build, which the code runs and
checks. The amd64 ratio is from the run of the same code on GitHub's `ubuntu-latest` runner.
