---
title: "Breaking changes after v1 in Go"
date: 2027-02-23
lastmod: 2027-02-23
slug: breaking-changes-after-v1
draft: true
description: "Seven weeks from v0.1.0 to v1.0.0, then a breaking change in thirteen of the twenty-seven minor releases that followed. Why they shipped as minor versions, and what I would do instead."
repository: geometry
series: libraries
keywords: ["Go modules", "semantic versioning", "breaking changes", "breaking changes after v1", "major version", "v2 import path", "v0", "changelog", "API stability", "library design"]
---

[`gravitton/geometry`](https://github.com/gravitton/geometry#readme) was tagged v0.1.0 on 30 August 2025 and
v1.0.0 on 17 October, seven weeks later. It felt finished: the shapes were there, the tests passed, the README had
examples.

v1 says the API holds. From here on, the work would be additions.

Since then it has had thirty-one more releases, twenty-seven of them minor. By its changelog, thirteen of the minor
ones broke something.

This post closes the series on the libraries, with the decision those releases forced. What do you do with a
breaking change after v1 in Go?

There is no good answer, and the one I picked breaks a rule most people consider fixed.
[`gravitton/engine`](https://github.com/gravitton/engine#readme), the game engine built on the libraries, takes it
differently.

## Changes

The first break was a spelling. v1.2.0 renamed `PointTop` to `PointyTop`, an orientation of a regular polygon, so
every caller that used the constant stopped compiling.

That one is cheap. The compiler finds every use, and the fix is a search and replace.

Then the library learned rules it had not known at v1. Four more of the thirteen, in order:

- **v1.6.0** made `Matrix` generic over the number type, the rule of the
  [generics post](../generic-numbers/) applied to the last type that lacked it. Every use of the bare type name
  now needs a type argument.
- **v1.11.0** renumbered the `Direction` constants to run by increasing angle. Code that stored a direction as a
  number reads a different direction after the upgrade, and nothing fails to compile.
- **v1.13.0** made every boundary closed within a tolerance, so an edge is inside and touching shapes collide. The
  [post on closed boundaries](../closed-boundaries/) is about why. Same code, different answers.
- **v1.18.0** made every panic value an `error` rather than a string, so that a `recover` can match it with
  `errors.Is`, as the [post on errors](../errors/#panics) shows. A `recover` that asserted a string no longer
  matches.

The last one, in a game that guarded its update with a `recover`:

```go
defer func() {
	message, ok := recover().(string) // ok up to v1.17.0, not since
}()
```

The line still compiles. It stops matching, and the first panic it meets says so.

Each of them was the right change. But read the list again as someone who depends on the library. Two of them are
the worst kind: the code compiles, the tests that do not cover that corner pass, and the answer is different.

**The dangerous break is the one that compiles.**

[`gravitton/hexagon`](https://github.com/gravitton/hexagon#readme) did the same, faster: six of its first eight
releases after v1.0.0 broke something.

Thirteen breaks in a v1. Semantic versioning has an answer for that, and Go puts a price on it.

## Options

Semantic versioning says a breaking change needs a new major version. Go turns that into an import path: v2 of a
module is a different module, and every caller rewrites every import to reach it:

```diff
- import geom "github.com/gravitton/geometry"
+ import geom "github.com/gravitton/geometry/v2"
```

That is a good design for a library with thousands of users and a stable core. But it makes a v2 cheap for the
author and expensive for each user, even one the change never touched.

The alternative is to ship the breaking change in a minor release and say so. `go get -u` pulls it in, and the
compiler, the tests or the players find out.

Neither is free. With a v2 for a rename, every user rewrites their imports, for a constant most of them never used.
With a silent change in a minor release, the user who hits it pays with a debugging session.

Testify, the most widely used assertion library in Go, faced the same choice from the other end. Its maintainer
[ruled out a v2 in 2023](https://github.com/stretchr/testify/issues/1089#issuecomment-1812734472). A v2 helps
whoever moves to it and nobody who stays, and a test suite is the last code anyone wants to migrate. Two major
versions would also double the work of a project already short of hands.

So testify keeps v1 forever, and whoever wants a cleaner API is invited to fork it under a new module name. More
than twelve thousand public packages import it. Keeping v1 compatible is the only sane answer there.

Geometry has the opposite numbers: a handful of users and an API still moving. It makes no v2 either. But where
testify gives up the change, geometry ships it, in v1.

A break in a minor release is a promise broken on purpose. It needs rules of its own.

## Minor releases

Breaking changes ship in minor releases, on purpose, and the changelog says so in its first paragraph:

> This project follows Semantic Versioning with one deliberate exception: **a breaking change may ship in a minor
> release.** Breaking changes are avoided where the cost is reasonable, but a Go major version changes the import
> path for every user, and for a package with a small user base that is often the more expensive of the two.

Three rules make it bearable:

- **Every breaking change is marked.** Its entry opens with **breaking**, and a release large enough to be
  summarized by theme opens with a **Breaking** group, before anything added or fixed. Upgrading means searching
  the releases in between for one word, which is also how the counts of this post were made:

  ```shell
  grep -n -e '\*\*breaking\*\*' -e '^### Breaking' CHANGELOG.md
  ```

- **No deprecated aliases.** A rename lands as a rename. An alias kept "for compatibility" is a second name to
  document, test and one day remove, and removing it is a second breaking change for the same idea.
- **A loud break beats a changed answer.** Where a change can be made loud, it is. A rename with no alias stops the
  build at every use. A `recover` that expected a string fails on its first run, where a reworded message would
  have matched nothing in silence.

One change broke that last rule, the new numbers of `Direction`. It could not be made loud, and it went out in a
minor release anyway. The changelog marked it. Whoever skipped the changelog finds out from a character walking the
wrong way.

The rules make a break easy to find. They do not make thirteen of them fewer.

## v0

**Stay at v0 until the API stops moving.**

v0 in Go means exactly "this may break", and it needs no new import path. It is the version for a library that is
used, tested and documented, but still learning what it is. That was geometry in October 2025, and arguably until
the rules of the first posts of this series settled.

It is not an unusual place to stay. The Go team's own `golang.org/x/net` and `golang.org/x/tools` are still at v0
after years of use everywhere, and so is Kubernetes' `client-go`.

Two signals that a library is ready for v1, in hindsight:

- **Several releases in a row without a breaking change.** Geometry never had more than three minor releases in a
  row without one, v1.3.0 to v1.5.0 and again v1.7.0 to v1.9.0. Then eight of the nine from v1.10.0 to v1.18.0
  broke something.
- **Something real is built on it.** A library learns what it is from its callers.
  [`gravitton/grid`](https://github.com/gravitton/grid#readme) was built on `geometry` and `hexagon` in 2026, and
  `engine`, first released that December, is built on `geometry`. Until those settle, they keep asking the libraries
  under them for things nobody asked for before.

The [spatial hash](../spatial-hash/) is the first library to follow the rule. It is at v0, and it stays there until
it has served a real game.

Its v0.2.0 has already used that freedom. `Hash.Set` now puts the corners of a box in order before it stores it, so
a box given backwards touches what its corners span. That is a changed answer in a minor release, exactly what a v0
is allowed.

[`gravitton/ecs`](https://github.com/gravitton/ecs#readme), the newest of the libraries, started at v0 too.

So did the engine these libraries are for. It was tagged v0.1.0 in December 2026, and it stays at v0 until its API
freezes, however long that takes. A game engine has more surface than a geometry library, and it will learn more
from the games written on it.

Seven weeks was too soon for v1. The breaking changes since were right, and shipping them as minor releases was the
cheaper option for the people using the code. But they pay that cost because I tagged v1 before the library knew
what it was.

v0 is not an admission of low quality. It is a statement about what is still moving.

## Adoption

Should you use these libraries, then?

Yes, with your eyes open. Pin a version, search the changelog for **breaking** before upgrading, and expect to find
it: three of the nine minor releases of geometry since v1.18.0 still had one.

The libraries are [tested to full coverage](../testing/), give the same bits on every architecture and are
documented method by method. What they are not yet is finished. When they are, the changelog will say that too.

That is the series on the libraries. The next one is about the engine built on them, a game a post in the order
you would write them, and the first is {{< post "snake" "a snake" >}}. It says openly that the engine is written
with help from AI.

Every count above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/16-breaking-changes-after-v1/code),
which reads the changelogs of [geometry](https://github.com/gravitton/geometry/blob/main/CHANGELOG.md) at v1.27.0
and [hexagon](https://github.com/gravitton/hexagon/blob/main/CHANGELOG.md) at v1.10.0.

