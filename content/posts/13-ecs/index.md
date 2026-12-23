---
title: "Entity component system in Go"
date: 2027-02-02
lastmod: 2027-02-02
slug: ecs
draft: true
description: "A thousand bullets among ten thousand things. One struct with every field moves them in 4 microseconds, a map for each component in 21, and an archetype table in half a microsecond, the speed of a slice of bullets alone."
repository: ecs
series: libraries
keywords: ["Go", "ECS", "entity component system", "archetype", "archetype ECS", "components", "queries", "entity relationships", "data-oriented design", "game engine", "determinism"]
---

A scout stands on a small map and fires at a goal across it. A bullet is a place and a speed, and a volley is a
slice of them:

```go
type Position struct {
	X, Y float64
}

type Velocity struct {
	X, Y float64
}

type Bullet struct {
	Position Position
	Velocity Velocity
}

fan := make([]Bullet, 11)
for i := range fan {
	fan[i] = Bullet{Position{4.5, 4.5}, Velocity{0.8, 0.15 * float64(i-5)}}
}
```

Eleven bullets, fanned out from the scout's cell. Every tick, each moves by its velocity:

```go
for i := range fan {
	b := &fan[i]
	b.Position.X += b.Velocity.X
	b.Position.Y += b.Velocity.Y
}
```

One slice and one loop, and memory cannot be packed tighter. Entities are done.

Then the goal starts to drift. It has a position and a velocity too, and it moves by the same two lines. But it
is not a bullet. The scout has a position and its health, and no velocity. A wall has a position and nothing
else.

There are two usual ways on.

The first is a slice for every kind of thing, and the same loop written again for every kind that moves. The second
is one struct with every field:

```go
type Thing struct {
	Position Position
	Velocity Velocity
	Health   int
	Moves    bool
	Goal     bool
}
```

One slice and one loop again. But a wall takes 48 bytes now and uses 16 of them. And to find the bullets, the loop
walks past every wall and asks it whether it moves.

What the game means is simpler than either: move everything that has a position and a velocity, whatever it is.

## Components

So say exactly that. In [`gravitton/ecs`](https://github.com/gravitton/ecs#readme) a world holds entities, and an
entity is nothing but the components it holds.

A component is any Go type: the two structs above, or a number. It can also have no fields at all, when all it says
is what kind of thing this is:

```go
type Health int

type Wall struct{}

type Goal struct{}

w := ecs.NewWorld()

walls := ecs.NewMapper2[Position, Wall](w)
spawner := ecs.NewMapper2[Position, Velocity](w)
```

A mapper makes entities with its components. The level is read row by row: a wall for every `#` of the map, the
scout and the goal where they stand:

```go
walls.New(Position{2.5, 1.5}, Wall{}) // and eleven more

scout := ecs.NewMapper2[Position, Health](w).New(Position{4.5, 4.5}, 3)
goal := ecs.NewMapper3[Position, Velocity, Goal](w).New(Position{13.5, 2.5}, Velocity{0, 0.4}, Goal{})
```

Then the fan, the same eleven bullets:

```go
for i := range 11 {
	spawner.New(Position{4.5, 4.5}, Velocity{0.8, 0.15 * float64(i-5)})
}

w.Len() // 25
```

And the loop, written once, for whatever moves:

```go
movers := ecs.NewQuery2[Position, Velocity](w)

for row := range movers.All() {
	p, v := row.Get()
	p.X += v.X
	p.Y += v.Y
}

movers.Len() // 12
```

Twelve: the eleven bullets and the goal. `Get` returns pointers, so the row is changed where it lies.

Nobody told the query about bullets or goals. Give a crate a velocity tomorrow, and it moves.

![The map twice: the scout with the eleven bullets of the fan drawn as arrows and the goal with its own, and four ticks on, each bullet at the end of its trail and the goal drifted down](fan-light.svg "The fan as it is fired, and four ticks of the one loop on: eleven bullets and the goal, moved alike.")
{.plain}

## Tables

Then a bullet should stop at a wall. For that the game needs the bullets alone, since the goal moves too and no
wall stops it:

```go
bullets := ecs.NewQuery2[Position, Velocity](w).Without[Goal]()

bullets.Len() // 11
```

How does a query know that without asking each of the twenty-five entities what it holds? By where they are
kept.

Entities with the same set of components lie together in one table, called an archetype. A row is an entity, a
column is a component, and each column is a plain Go slice. This world has four tables:

- the twelve walls, a `Position` and a `Wall`;
- the goal, a `Position`, a `Velocity` and a `Goal`;
- the scout, a `Position` and a `Health`;
- the eleven bullets, a `Position` and a `Velocity`.

**A query picks tables, not entities.** `movers` takes two of the four and `bullets` one, and neither ever looks
at the row of a wall.

![The four tables of the world twice, the walls and the bullets cut short: the movers query outlines the table of the goal and the table of the bullets, the bullets query the table of the bullets alone](tables-light.svg "The world four ticks on, drawn from what `Tables` returns: the two tables `movers` ranges, and the one left by `Without[Goal]`.")
{.plain}

## Columns

Then the level grows. Ten thousand things, a thousand of them bullets, and the loop runs every tick.

A column is a slice, so a query can hand it over whole, a table at a time:

```go
for table := range movers.Tables() {
	positions, velocities := table.Get()
	for i := range positions {
		positions[i].X += velocities[i].X
		positions[i].Y += velocities[i].Y
	}
}
```

How fast is that? Here is the time to move every bullet once, by each way this post has met, and by the one most
people write first, a map of each component:

| | ns a bullet |
|---|---|
| One slice of every `Thing` | 3.9 |
| A map of each component | 21 |
| A slice of the bullets alone | 0.40 |
| `movers.All()` | 2.1 |
| `movers.Tables()` | 0.46 |

Nothing here allocates. The struct with every field pays for the nine other things it steps over to reach each
bullet. The maps pay for a hash for every component they read or write.

The slice of bullets alone is the loop this post opened with, and nothing beats it. **`Tables` comes within a fifth
of it**, by the ratio of the two rows, and is written once for every kind that moves.

`All` costs about two nanoseconds a row, for the comfort of one row at a time.

Fast, as long as nothing changes. But bullets hit walls, and a hit bullet has to leave its table.

## Changes

Then, on the fifth tick, four bullets reach the wall. What stops a bullet is for the game to say. Here it is the
edge of the map, or a wall, found by a query of its own:

```go
solid := ecs.NewQuery1[Position](w).With[Wall]()

blocked := func(at Position) bool {
	for wall := range solid.All() {
		if c := wall.Get(); math.Abs(at.X-c.X) <= 0.5 && math.Abs(at.Y-c.Y) <= 0.5 {
			return true
		}
	}

	return at.X <= 0 || at.Y <= 0 || at.X >= 15 || at.Y >= 9
}
```

A blocked bullet is deleted where it is found, in the loop that visits it:

```go
var gone ecs.Entity

for row := range bullets.All() {
	if p, _ := row.Get(); blocked(*p) {
		w.Delete(row.Entity())
		gone = row.Entity()
	}
}

bullets.Len() // 7
```

Delete from a slice while you range over it, and the next element slides into the gap and is skipped. It is the
classic bug of the loop this post started with.

Here it cannot happen. **While you range over a query, nothing moves under it.** The delete waits in a queue.
Inside the loop `bullets.Len()` is still 11, and the deleted bullet is still there. When the loop ends, the changes
are made, in the order you asked for them.

What does change is the order of the bullets, and it is worth knowing before you rely on it. A table has no gaps:
when a row is deleted, the last row moves into its place. The bullets were fired 15 to 25. After the range they lie
15, 25, 24, 23, 22, 20, 21.

And `gone`, the handle the loop kept?

```go
w.Contains(gone)      // false
w.Get[Position](gone) // nil

again := spawner.New(Position{4.5, 4.5}, Velocity{0.8, 0}) // 19v1
again == gone                                              // false, gone was 19v0
```

An entity is a handle, and it holds two numbers: a slot, and the generation of that slot, which goes up each time
the slot is freed. The next bullet takes the slot freed last, so it has the same slot and a new generation.

An index into a slice would now name the new bullet. The old handle names nothing, and every read says so.

![The table of the bullets three times: in the range, the four rows asked to be deleted marked and still there; after it, seven rows, four of them moved into the gaps; and with the next bullet in a row of its own, in the slot of the last one deleted](deferred-light.svg "The fifth tick: four deletes queued in the range, made when it ends, and the next bullet in the slot of `gone`, a generation on.")
{.plain}

## Moves

Then the scout picks up a charge, and every bullet in flight becomes explosive. That is one more component:

```go
type Explosive struct{}

explosive := ecs.NewMapper1[Explosive](w)

explosive.Add(again)
```

One bullet has it, and here the tables show their price. The bullet holds another set of components now, so it no
longer belongs in its table. Its row moves to a table of a `Position`, a `Velocity` and an `Explosive`, which the
world makes the first time it meets that set.

**Giving or taking a component moves a row.** That is the trade of an archetype. A range is fast because every row
of a table holds exactly the same components.

Seven more bullets would be seven more moves. A batch makes it one: it moves the rows of a table together, a column
at a time:

```go
explosive.SetBatch(bullets.Batch(), Explosive{})

movers.Len() // 9
```

All eight bullets are explosive, and `movers` ranges them as before. A query asks for the components it needs and
does not mind one more.

This is also why the level was built with mappers. `w.Set` gives one component at a time, with a move for each. A
mapper gives all of its components in one.

![The tables of the movers twice: one bullet given the tag in a table of its own beside the seven others, and after the batch all eight together in the table with an Explosive column](batch-light.svg "The movers after `Add`, one row moved to a table made for it, and after `SetBatch`, the rest moved together.")
{.plain}

## Relationships

Then the gun gets homing rounds, and three of the bullets chase the goal.

Chasing is not something a bullet does alone. It has to chase someone. So it takes a pair: a relation, which is a
component type, and a target, which is an entity:

```go
type Chases struct{}

for _, bullet := range chasers { // three of the eight
	w.AddPair[Chases](bullet, goal)
}

homing := ecs.NewQuery2[Position, Velocity](w).WithPair[Chases](goal)

homing.Len() // 3
```

Bullets with the same pair lie together in one table, as they do for any component. So "which bullets chase this
goal" is again a table picked, not eight bullets asked. Each tick they steer toward it:

```go
target := *w.Get[Position](goal)

for row := range homing.All() {
	p, v := row.Get()
	v.Y += math.Copysign(0.1, target.Y-p.Y)
}
```

Then a bullet arrives, and the goal ends:

```go
w.Delete(goal)

homing.Len()  // 0
bullets.Len() // 8
```

**When the target goes, the pair goes with it.** It is taken off each bullet, and the bullets move back among the
others and fly straight on. Nothing chases a goal that is gone, and the game wrote no line to clean up.

![The tables of the movers twice: the goal, five explosive bullets and three more in a table with a column for their pair with the goal, outlined; then, the goal deleted, all eight bullets in one table](chasers-light.svg "The three chasers in the table of their pair, drawn from what `homing` ranges, and the same bullets once the goal has ended.")
{.plain}

## Replays

Then the game gets replays, and has to keep the promise of the [fused multiply-add post](../fused-multiply-add/):
the same inputs give the same game. That post kept it for the arithmetic. A world has to keep it for the order of
things.

The order matters at every step above. Which bullet a range visits first decides which is deleted first, which
row moves into the gap, and which slot the next bullet takes.

So a world leaves none of it to chance. A query ranges the tables in the order the world made them, and a new
entity takes the slot freed last.

Play the game twice, each time with a new world, the fan and six ticks:

```go
a, b := played(6), played(6)

slices.Equal(a.entities(), b.entities()) // true: 21v0 20v0 24v0 23v0 22v0, in that order
```

`entities` lists the bullets as `bullets` ranges them: the same five handles, in the same rows, in both worlds.

That compares the handles. To compare everything, there is `Snapshot`. It calls a function of yours with a pointer
to each value in the world, always in the same order. What the function does with them is up to you, and one that
hashes them is a few lines:

```go
type hasher struct {
	hash.Hash64
}

func (h hasher) Visit(pointer any) {
	fmt.Fprint(h, reflect.ValueOf(pointer).Elem())
}

hashOf(a.w) == hashOf(b.w) // true
```

Two machines that compare that hash every tick know the exact tick on which they parted.

The pointers work the other way too. A function that writes through them puts an earlier state back, and that is a
rewind.

## Cost

Then the world is asked for one entity at a time, and changed all day. What does each call cost?

The package has its own [benchmarks](https://github.com/gravitton/ecs/tree/main/docs/benchmarks#readme) against
`mlange-42/ark`, the other archetype ECS of Go, with tests that check both leave the same world. In nanoseconds an
entity, over a thousand of them:

| | `gravitton/ecs` | `mlange-42/ark` |
|---|---|---|
| A query, a row at a time | 2.15 | 2.20 |
| A query, a table at a time | 0.46 | 0.57 |
| A component given and taken | 47.2 | 56.8 |
| The same, as a batch | 3.14 | 4.47 |
| Entities made and deleted | 29.4 | 24.2 |
| A component read by its handle | 3.78 | 1.58 |
| A component replaced by its handle | 7.44 | 2.64 |
| Entities deleted in a query | 26.2 | 14.2 |

The two are about level on queries, and `ecs` is ahead on giving and taking components. Ark is ahead on the rest.
It makes and deletes an entity a fifth faster. By a handle, it reads more than twice as fast and replaces nearly
three times as fast.

The last row is the price of the queue from [Changes](#changes). Ark locks its world while a query is ranged, so a
game collects what it wants gone and deletes it after the loop. Here you delete inside the loop, and the row says
what that costs.

Two habits keep `ecs` fast. **Change many entities as a batch**: giving and taking a component is fifteen times
cheaper that way, by the ratio of the two rows.

**And read by handle through a query, not through the world.** `w.Get[Position](bullet)` looks up the component
type on every call, and takes 11 ns. A query looked it up once, when it was made, and its `Get` takes 3.3.

Once a world has grown, reading, moving, making and deleting its entities allocates nothing.

## Not included

There are no systems and no scheduler. A system is a function the game calls, holding its queries and mappers, as
every loop above is.

Nothing is announced either: there are no observers and no events. A query sees a change the next time it is
ranged. There are no resources: a score or a clock is a field of your game. And only one goroutine may change a
world.

Two limits are in the documentation, and worth knowing before you build on it:

- A generation starts over after 65 536 deletes of one slot. A handle kept that long names whatever is in the slot
  then.
- A hash compares worlds made by the same calls. Two worlds with the same entities, made by different calls, may
  hash apart, since the values follow the order the tables were made in.

And the module is at v0, so its API may still move.

Entities are done, this time by what they hold and not by what they are.

The world holds what the game is. What the game is made from, its levels, tiles and sounds, lies on a disk, and a
disk can say no. What a game does then is {{< post "errors" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/13-ecs/code),
pinned to `ecs v0.2.0`, run on an Apple M3 with Go 1.27.5. Each timing is the median of five runs, taken at
`ecs v0.1.1`. The comparison with ark is from the package's benchmarks at v0.2.0, against `ark v0.8.3`.































