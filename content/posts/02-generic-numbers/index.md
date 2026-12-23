---
title: "Generics over number types in Go"
date: 2026-11-10
lastmod: 2026-12-23
slug: generic-numbers
draft: false
description: "A one-line generic method costs four times its hand-written twin, because the inliner prices a dead branch. Profile-guided optimization takes it all back."
repository: geometry
series: libraries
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

Start with something every game does: scaling a vector.

For a position, that is two multiplications. For a tile, the result has to be a whole number again. One method has
to do both:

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

The multiplication happens in `float64`, because the factor is one. Then the result is stored back as a `T`. How it
is stored back is the only difference between a tile and a position, and that lives in `cast`.

The first try is the conversion Go already has:

```go
func cast[T geom.Number](value float64) T {
	return T(value)
}

vector[int]{3, 4}.multiply(1.5)     // ⟨4,6⟩
vector[float64]{3, 4}.multiply(1.5) // ⟨4.5,6⟩
```

The position is right and the tile is not. Converting to an integer drops the fraction, so 4.5 becomes 4, and the
tile should be 5. So round:

```go
func cast[T geom.Number](value float64) T {
	return T(math.Round(value))
}

vector[int]{3, 4}.multiply(1.5)     // ⟨5,6⟩
vector[float64]{3, 4}.multiply(1.5) // ⟨5,6⟩
```

Now the tile is right, and the position has lost its half. **Rounding is for integers alone, so `cast` has to ask
what `T` is.**

The question has to be free, because every method that stores two coordinates asks it twice. The usual ways to ask
fall short:

- `reflect` answers at run time, on every call.
- `unsafe.Sizeof` gives eight bytes for an `int64` and for a `float64` alike.
- A type switch on `any(T(0))` misses a type of your own, such as `type meters float64`, which the constraint lets
  in.

Plain arithmetic answers it:

```go
func isInteger[T geom.Number]() bool {
	return T(1)/T(2) == 0
}
```

In integers, one divided by two is zero. In floats, it is a half. The compiler knows the answer for each type it
compiles, so it deletes the branch that can never run:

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

One input is still wrong. A float can be NaN or infinite, and an integer cannot.

Go leaves the result of that conversion to the platform. On arm64 a NaN becomes zero and an infinity the largest
`int`. On amd64 you get other values.

So a NaN turns into a real cell somewhere on the map, and nothing says it came from a bug. The integer branch
refuses it instead:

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

A float `T` keeps its NaN. A float can say "not a number", so there is nothing to refuse.

That is how `geometry` does it. `Vector[T]` is this type and `Cast` is this function. Since v1.24 `IsInteger` is
exported too, so your own generic code can branch on the number type at the same price.

And the branch is free. Compiled for arm64, the `float64` body of `Vector.Multiply` has no rounding instruction at
all. The `int` body has two, one per coordinate.

One copy of every method, and a float vector pays nothing for the branch. That should be the end of the post.
Measure anyway.

## Benchmark

Compare it with the type you would have written without generics, a plain struct of two floats with the same
methods by hand:

```go
type position struct {
	X, Y float64
}

func (p position) multiply(factor float64) position {
	return position{p.X * factor, p.Y * factor}
}
```

Run each over 1 024 vectors, and take the time for one:

| | Plain struct, ns | `geom.Vector[float64]`, ns |
|---|---|---|
| `Cross` | 0.72 | 1.17 |
| `Multiply` | 0.75 | 3.32 |

`Multiply` costs four times as much as the one written by hand, and nothing in it is slow. So what is?

The first suspect is the copy. Every method of the library returns a new vector instead of changing the one it is
called on, and that sounds like a copy on every call.

So test that alone. Give the plain struct a second set of methods that change it in place, through a pointer, and
measure both:

| | Returns a new value, ns | Changes its receiver, ns |
|---|---|---|
| `Add` | 0.68 | 0.74 |
| `Multiply` | 0.75 | 0.77 |
| `Normalize` | 1.15 | 1.61 |

Returning a new value costs nothing. Changing in place is the slower one.

A vector is two floats, so it is passed and returned in registers. A value changed through a pointer stays in
memory, even once its method is inlined, so every change is a store and a load.

So it is not the copy. A one-line method has little left to pay for but the call itself. Is `Multiply` even
inlined?

## Inlining

Go inlines small functions: it copies the body to the place of the call, and the call is gone. Ask the compiler
about `Multiply`, with `-gcflags=-m=2`:

```
cannot inline Vector[go.shape.float64].Multiply: function too complex: cost 120 exceeds budget 80
```

Every function gets a cost, and one that costs more than 80 is not inlined. This one-line method costs 120, and the
reason is the branch from above.

**The compiler adds up the cost before it deletes the dead branch.** So the `float64` version is charged for the
`math.Round`, the NaN check and the panic, and will never run any of them.

`Cast` alone costs 38 on arm64, well under the budget. But a method that stores two coordinates calls it twice, and
that is enough to cross the line.

`Cross` calls it once and still comes to 97, over the budget too. It pays for a call as `Multiply` does, but does
less work in it, so its gap in the table is smaller.

There is one more layer. Go does not compile a generic method anew for every type. Types with the same underlying
type share one body, and each type gets a small wrapper that calls it and passes in what differs.

The wrapper costs 63 and is inlined. The shared body is the part over budget, so the call to it stays.

That is arm64, the Mac the game is written on. The server it runs on is likely amd64, and there it gets worse.

The reason has nothing to do with generics. `math.Round` rounds half away from zero. arm64 has an instruction
for that, `FRINTA`, and the compiler emits it.

amd64 has rounding instructions too, but none that rounds this way. So there `math.Round` is an ordinary function,
a dozen operations on the bits of the float.

The compiler charges for those as well. On amd64, `Cast` costs 109 instead of 38, over the budget on its own:

```
cannot inline Cast[go.shape.float64]: function too complex: cost 109 exceeds budget 80
```

Look at the type in that message: `float64`. For a float, `Cast` is a plain conversion. It is still not inlined,
because its cost includes a rounding function it never calls.

The methods that call it cost more too: `Cross` comes to 116 and `Multiply` to 158. So on amd64 a float method is a
call, and inside it is another call, to `Cast`.

How much slower is that? The CI runner of this blog is an amd64 machine. It is shared and slow, so only the ratio
is worth reading. There the generic `Cross` and `Multiply` both take four times as long as the plain struct. On
arm64, `Cross` took less than twice as long.

![Bars of the inlining cost of Cast, the Multiply wrapper and the Cross and Multiply bodies for float64 against the budget of 80, on arm64 and on amd64: two of four are over it on arm64, three of four on amd64](inlining-light.svg "What the inliner charges the `float64` instantiations on each architecture, read from the compiler's own messages. Only what stays left of the budget is inlined.")
{.plain}

## Profile

The budget of 80 is the same for every function, because the compiler does not know which calls matter. A game
does: the ones in its hot loops.

Profile-guided optimization passes that on. Record a CPU profile of a typical run, and put it next to `main.go` as
`default.pgo`. Since Go 1.21, `go build` picks it up by itself, and raises the budget for the calls the profile
marks as hot.

```shell
go run -pgo=off . -cpuprofile default.pgo   # record the profile
go run .                                    # build with it
```

With the profile, the compiler inlines both methods into the loop. `Cross` falls from 1.17 ns to 0.80, and
`Multiply` from 3.32 ns to 0.73. The plain struct takes 0.72 and 0.75.

**With a profile, the generic version is as fast as the hand-written one.**

![Bars of the time a vector takes in Cross and in Multiply for the plain struct, the generic vector without a profile and the generic vector with default.pgo: the generic Multiply is four times the others without the profile and level with them with it](profile-light.svg "The same loop three ways. The profile brings the generic vector level with the plain struct.")
{.plain}

## Choices

Without a profile, the cost stays. A library can answer that in three ways:

- **Write the hot methods per type.** `Vector[float64].Multiply` by hand, and the generic one for the rest. Now
  there are two copies that have to agree, in a library whose whole point is that methods agree. And Go has no way
  to choose between them by itself.
- **Make `Cast` cheaper.** The NaN check and the panic could go. But they keep a NaN from becoming an arbitrary
  tile, so every integer method would trade a correct answer for a cheaper one.
- **Leave the code generic and document the profile.** A game has a typical run to record, and the methods in its
  hot loops are exactly the ones a profile finds.

`geometry` takes the third. The code stays one copy, the cost is measured, and a profile takes it away.

The type parameter decides one more thing: how close to an edge a point can be and still count as inside. That is
{{< post "closed-boundaries" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/02-generic-numbers/code),
pinned to `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of five runs, and its
`default.pgo` is the profile it records. The inlining costs and the rounding instructions are the compiler's own,
from `go build -gcflags=-m=2` for each architecture and the disassembly of the arm64 build, which the code runs and
checks. The amd64 ratio is from the run of the same code on GitHub's `ubuntu-latest` runner.

