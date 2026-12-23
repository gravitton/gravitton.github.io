---
title: "Structured errors in Go"
date: 2027-02-09
lastmod: 2027-02-09
slug: errors
draft: true
description: "A level fails to load and the error says \"asset missing\", nothing more. A drop-in errors package adds which asset and the stack it came from, catches a library's panic with its stack, and costs a quarter of a microsecond for it."
repository: errors
series: libraries
keywords: ["Go", "error handling", "structured errors", "stack trace", "error wrapping", "error cause", "errors.Is", "sentinel error", "multi error", "slog", "panic recovery"]
---

A game loads level 3, and the tiles are not on disk. The standard library has the answer for that: a sentinel to
match, and `%w` to say what was being done when it happened:

```go
var ErrAssetMissing = errors.New("asset missing")

err := fmt.Errorf("load level %d: %w", 3, ErrAssetMissing)

fmt.Println(err)                // load level 3: asset missing
errors.Is(err, ErrAssetMissing) // true
```

The game matches the sentinel and shows a message. Errors are done.

Then the level gets more assets. The message says one is missing. Which one? And which line of the game asked for
it?

## Drop-in

The first step changes one import, to [`gravitton/errors`](https://github.com/gravitton/errors#readme):

```diff
- "errors"
+ "github.com/gravitton/errors"
```

`New`, `Is`, `As`, `AsType` and `Unwrap` keep working. What changes is that an error now remembers where it was
raised, and that changes the sentinel too.

`New` captures a stack trace, the list of calls that led to it. For a package-level error that is useless, since it
is made before `main` even starts.

So a package-level error is made with `Sentinel`, which has no stack. The stack is captured where the error is
returned:

```go
var ErrAssetMissing = errors.Sentinel("asset missing")

func load(name string) error {
	if !disk[name] {
		return errors.Wrap(ErrAssetMissing).WithField("asset", name) // the stack is captured here
	}

	return nil
}

func loadLevel(level int) error {
	if err := load("tiles.png"); err != nil {
		return errors.Newf("load level %d: %w", level, err)
	}

	return nil
}
```

`%v` prints the same message as before. `%+v` prints the stack:

```go
err = loadLevel(3)

fmt.Printf("%v", err)  // load level 3: asset missing
fmt.Printf("%+v", err) // the message, then the stack
```

```
load level 3: asset missing
	main.load
		…/main.go:49
	main.loadLevel
		…/main.go:56
	main.start
		…/main.go:72
	main.main
		…/main.go:39
```

There is one stack, not two. The outer error wraps the inner one with `%w` and reuses its stack, since that one is
closest to the cause.

The stack is there, down to the line in `load`. The asset is not.

## Fields

Where did `asset=tiles.png` go? It is on the error `load` made. `%w` took that error's message into the outer one,
and its field stayed behind:

```go
errors.Is(err, ErrAssetMissing) // true, through both wraps

outer, _ := errors.AsType[*errors.Error](err)
maps.Collect(outer.Fields()) // map[], the outer error has none
```

`%w` makes one error out of two, with one message, one stack and only the outer fields. The game wants to keep
both: the level that failed, and the asset that made it fail.

That is a cause. `WithCause` attaches the inner error as it is, with its fields and its stack:

```go
func openLevel(level int) error {
	if err := load("tiles.png"); err != nil {
		return errors.Newf("load level %d", level).WithCause(err)
	}

	return nil
}

caused := openLevel(3)

errors.Is(caused, ErrAssetMissing) // true
fmt.Printf("%+v", caused)          // both errors, each with its stack
```

```
load level 3
	main.openLevel
		…/main.go:65
	main.retry
		…/main.go:86
	main.main
		…/main.go:40
	caused by: asset missing
		asset=tiles.png
		main.load
			…/main.go:49
		main.openLevel
			…/main.go:64
		main.retry
			…/main.go:86
		main.main
			…/main.go:40
```

There is the asset. **Use `%w` to add words to an error, and a cause to keep the error.** The price of a cause is a
second stack.

The fields of an error wrapped with `%w` are not lost for good. An `*Error` implements `Unwrap() []error`, which
gives everything inside it, the cause included. So a reporter can walk through them all and collect the fields, and
it still finds `map[asset:tiles.png]` on the first error.

The stack needs no such walk. Sentry's Go SDK looks for a method `StackTrace() []uintptr`, and an `*Error` has it,
so the stack arrives in Sentry with nothing written.

A stack in the terminal is fine while the game is being written. A shipped game writes a log.

## Logging

An `*Error` implements `slog.LogValuer`, and logs as a group of its message, its fields and its cause:

```go
logger.Error("level failed", "err", loadLevel(3))
// level=ERROR msg="level failed" err.msg="load level 3: asset missing"

logger.Error("level failed", "err", openLevel(3))
// level=ERROR msg="level failed" err.msg="load level 3" err.cause.msg="asset missing" err.cause.fields.asset=tiles.png
```

Each line shows what its error kept. The one wrapped with `%w` logs its message and no asset. The one with a cause
brings the asset with it.

Neither line has the stack. That belongs to `%+v` and to the error reporter, not to a line of a log.

## Multi errors

Then the level loads its ten assets at once, one goroutine each. One error is no longer the answer; the game wants
every asset that failed.

A `MultiError` collects them from every goroutine without a lock of its own:

```go
errs := errors.NewMulti()
var wg sync.WaitGroup

for _, name := range assets {
	wg.Go(func() {
		errs.Add(load(name))
	})
}

wg.Wait()
failed := errs.ErrorOrNil() // four errors, nil when none was added
```

`Add` skips a nil, so a goroutine adds whatever `load` returned, without a check. Four assets are missing. The
collection prints them one per line, as `errors.Join` does, and `errors.Is(failed, ErrAssetMissing)` is true.

Each of the four keeps its own field and stack, so the walk of the tree above names them all: `coin.png`,
`hit.wav`, `sky.png` and `tiles.png`.

The game's own errors are covered. The libraries under it raise errors too, and they do it with a panic.

## Panics

Divide a vector by zero:

```go
defer func() {
	caught := recover().(error)               // an error, never a string
	errors.Is(caught, geom.ErrDivisionByZero) // true
}()

geom.Vec(1.0, 2.0).Divide(0)
```

Every panic in [`gravitton/geometry`](https://github.com/gravitton/geometry#readme),
[`gravitton/hexagon`](https://github.com/gravitton/hexagon#readme) and
[`gravitton/grid`](https://github.com/gravitton/grid#readme) is an `error` that matches an exported sentinel. So a
game handles it as it handles any other error, without comparing strings.

What it recovers has no stack. `%+v` prints `geom: division by zero` and nothing more, because a library that
panics on every bad argument must not pay for a stack trace it rarely needs.

The game adds one where it catches the panic, in its `update`, with the entity that asked:

```go
wrapped := errors.Wrap(caught).WithField("entity", 42)

errors.Is(wrapped, geom.ErrDivisionByZero) // true
```

`WithField` returns a copy, and the copy still matches the sentinel. A field says what happened this time, not what
kind of error it is. Printed with `%+v`:

```
geom: division by zero
	entity=42
	main.update.func1
		…/main.go:123
	runtime.gopanic
	github.com/gravitton/geometry.Divide[...]
		…/geometry@v1.27.0/math.go:36
	github.com/gravitton/geometry.Vector[...].Divide
		…/geometry@v1.27.0/vector.go:108
	main.update
		…/main.go:128
	main.main
		…/main.go:41
```

The stack goes all the way down to `Divide` and to the caller that passed it a zero. That works because a deferred
function runs while the stack of the panic is still there. The game gets the one stack trace it wants from a panic
in a library, and the library never captured it.

Why should a library care what a stack costs? Because it is not free.

## Cost

Each the median of five runs:

| | ns | allocations |
|---|---|---|
| `errors.New` of the standard library | 6 | 1 |
| `errors.New`, with a stack trace | 243 | 3 |
| `errors.Wrap` of a plain error | 246 | 2 |
| `errors.Wrap` of an `*Error` | 2 | 0 |
| `WithField` on an `*Error` | 19 | 2 |
| `loadLevel`, two wraps and `errors.Is` | 679 | 12 |

The stack trace is what costs, about a quarter of a microsecond, and you pay it once. Wrapping an error that
already has one is almost free, and `WithField` copies the error without touching the stack.

For a missing asset, a bad save file or a lost connection, a quarter of a microsecond is nothing. For a method
called a million times a frame it is everything.

**The libraries say what went wrong, with a sentinel and a message. The game says where, with what, and what else
was happening.** This package is for the second part.

One question is left. "Every panic is an error that a sentinel matches" is a rule, and something has to check that
it stays true.

For the errors of this package that is [`errorstest`](https://github.com/gravitton/errors#testing), whose
`AssertPanicsWith` checks the sentinel and the fields of a panic in one call. It is built on the assertions every
library here is tested with, in {{< post "testing" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/14-errors/code), pinned to
`errors v1.6.0` and `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5. The stack traces are shortened to the
file names, and the frames of the runtime under `main` are left out; `start`, `retry` and `update` are the
functions of that code the snippets run in.

