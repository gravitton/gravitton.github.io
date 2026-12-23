//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"hash"
	"hash/fnv"
	"math"
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"github.com/gravitton/ecs"
)

const (
	runs    = 5
	things  = 10000
	flying  = 1000
	columns = 15
	lines   = 9
)

type Position struct {
	X, Y float64
}

type Velocity struct {
	X, Y float64
}

type Health int

type Wall struct{}

type Goal struct{}

type Explosive struct{}

type Chases struct{}

type Bullet struct {
	Position Position
	Velocity Velocity
}

type Thing struct {
	Position Position
	Velocity Velocity
	Health   int
	Moves    bool
	Goal     bool
}

func main() {
	structs()
	g := newGame()
	components(g)
	tables(g)
	crowded()
	again := changes(g)
	moves(g, again)
	relationships(g)
	replays()
	cost()
}

func structs() {
	fan := make([]Bullet, 11)
	for i := range fan {
		fan[i] = Bullet{Position{4.5, 4.5}, Velocity{0.8, 0.15 * float64(i-5)}}
	}
	for i := range fan {
		b := &fan[i]
		b.Position.X += b.Velocity.X
		b.Position.Y += b.Velocity.Y
	}

	fmt.Println("eleven bullets in a slice of structs, moved once:")
	fmt.Println("  the first:", fan[0].Position, "the last:", fan[10].Position)
	fmt.Println("one struct for every kind of thing:")
	fmt.Println("  bytes of a Thing:", unsafe.Sizeof(Thing{}), "of the Position a wall uses:", unsafe.Sizeof(Position{}))
}

type game struct {
	w       *ecs.World
	scout   ecs.Entity
	goal    ecs.Entity
	spawner *ecs.Mapper2[Position, Velocity]
	movers  *ecs.Query2[Position, Velocity]
	bullets *ecs.Query2[Position, Velocity]
	walls   *ecs.Query1[Position]
}

func newGame() *game {
	w := ecs.NewWorld()
	g := &game{w: w}

	walls := ecs.NewMapper2[Position, Wall](w)
	for y, row := range rows {
		for x, r := range row {
			at := Position{float64(x) + 0.5, float64(y) + 0.5}
			switch r {
			case '#':
				walls.New(at, Wall{})
			case 'S':
				g.scout = ecs.NewMapper2[Position, Health](w).New(at, 3)
			case 'G':
				g.goal = ecs.NewMapper3[Position, Velocity, Goal](w).New(at, Velocity{0, 0.4}, Goal{})
			}
		}
	}

	g.spawner = ecs.NewMapper2[Position, Velocity](w)
	g.movers = ecs.NewQuery2[Position, Velocity](w)
	g.bullets = ecs.NewQuery2[Position, Velocity](w).Without[Goal]()
	g.walls = ecs.NewQuery1[Position](w).With[Wall]()

	return g
}

func (g *game) fire() ecs.Entity {
	from := *g.w.Get[Position](g.scout)
	var first ecs.Entity
	for i := range 11 {
		bullet := g.spawner.New(from, Velocity{0.8, 0.15 * float64(i-5)})
		if i == 0 {
			first = bullet
		}
	}

	return first
}

func (g *game) move() {
	for row := range g.movers.All() {
		p, v := row.Get()
		p.X += v.X
		p.Y += v.Y
	}
}

func (g *game) blocked(at Position) bool {
	if at.X <= 0 || at.Y <= 0 || at.X >= columns || at.Y >= lines {
		return true
	}

	for wall := range g.walls.All() {
		if center := wall.Get(); math.Abs(at.X-center.X) <= 0.5 && math.Abs(at.Y-center.Y) <= 0.5 {
			return true
		}
	}

	return false
}

func (g *game) hits() int {
	hit := 0
	for row := range g.bullets.All() {
		if p, _ := row.Get(); g.blocked(*p) {
			g.w.Delete(row.Entity())
			hit++
		}
	}

	return hit
}

func (g *game) tick() int {
	g.move()

	return g.hits()
}

func (g *game) entities() []ecs.Entity {
	var entities []ecs.Entity
	for table := range g.bullets.Tables() {
		entities = append(entities, table.Entities()...)
	}

	return entities
}

func components(g *game) {
	fmt.Println("the level as a world:")
	fmt.Println("  entities:", g.w.Len(), "the scout:", g.scout, "the goal:", g.goal)

	first := g.fire()
	fmt.Println("the scout fires a fan of eleven:")
	fmt.Println("  entities:", g.w.Len(), "movers:", g.movers.Len(), "the first bullet:", first)

	hit := 0
	for range 4 {
		hit += g.tick()
	}
	fmt.Println("four ticks of one loop over the movers:")
	fmt.Println("  the first bullet:", *g.w.Get[Position](first), "the goal:", *g.w.Get[Position](g.goal), "hit:", hit)
}

func tables(g *game) {
	fmt.Println("the tables of everything with a position, in the order the world made them:")
	for table := range ecs.NewQuery1[Position](g.w).Tables() {
		entities := table.Entities()
		fmt.Printf("  %2d rows, from %v\n", len(entities), entities[0])
	}
	fmt.Println("  movers:", g.movers.Len(), "bullets, the movers without a Goal:", g.bullets.Len(), "walls:", g.walls.Len())

	total := 0.0
	for table := range g.movers.Tables() {
		positions, velocities := table.Get()
		for i := range positions {
			total += positions[i].X + velocities[i].X
		}
	}
	fmt.Println("  the movers a table at a time, two slices each:", total > 0)
}

func changes(g *game) ecs.Entity {
	fmt.Println("the fifth tick, bullets deleted in the range that visits them:")
	g.move()
	before := g.entities()
	var asked []ecs.Entity
	inRange, alive := 0, true
	for row := range g.bullets.All() {
		if p, _ := row.Get(); g.blocked(*p) {
			g.w.Delete(row.Entity())
			asked = append(asked, row.Entity())
			inRange = g.bullets.Len()
			alive = alive && g.w.Contains(row.Entity())
		}
	}
	fmt.Println("  rows before:", before)
	fmt.Println("  asked to be deleted:", asked, "bullets in the range:", inRange, "still there:", alive)
	fmt.Println("  rows after: ", g.entities(), "bullets:", g.bullets.Len())

	gone := asked[len(asked)-1]
	fmt.Println("a handle kept past the delete:", gone)
	fmt.Println("  Contains:", g.w.Contains(gone), "Get is nil:", g.w.Get[Position](gone) == nil)
	again := g.spawner.New(*g.w.Get[Position](g.scout), Velocity{0.8, 0})
	fmt.Println("  the next bullet:", again, "equal to the stale handle:", again == gone, "Contains the stale one:", g.w.Contains(gone))
	fmt.Println("  bullets:", g.bullets.Len())

	return again
}

func moves(g *game, again ecs.Entity) {
	fmt.Println("every bullet made explosive:")
	explosive := ecs.NewMapper1[Explosive](g.w)

	fmt.Println("  tables of movers before:", tablesOf(g.movers))
	explosive.Add(again)
	fmt.Println("  one bullet given the tag, tables of movers:", tablesOf(g.movers), "the bullet has it:", g.w.Has[Explosive](again))

	explosive.SetBatch(g.bullets.Batch(), Explosive{})
	armed := ecs.NewQuery1[Position](g.w).With[Explosive]()
	fmt.Println("  SetBatch: explosive bullets:", armed.Len(), "plain bullets left:", ecs.NewQuery2[Position, Velocity](g.w).Without[Goal]().Without[Explosive]().Len())
	fmt.Println("  the movers still range them:", g.movers.Len(), "in tables:", tablesOf(g.movers))
}

func tablesOf(q *ecs.Query2[Position, Velocity]) int {
	count := 0
	for range q.Tables() {
		count++
	}

	return count
}

func relationships(g *game) {
	fmt.Println("three bullets chase the goal:")
	chasers := g.entities()[:3]
	for _, bullet := range chasers {
		g.w.AddPair[Chases](bullet, g.goal)
	}
	homing := ecs.NewQuery2[Position, Velocity](g.w).WithPair[Chases](g.goal)
	fmt.Println("  the chasers:", chasers, "homing:", homing.Len(), "bullets:", g.bullets.Len())

	target := *g.w.Get[Position](g.goal)
	for row := range homing.All() {
		p, v := row.Get()
		v.Y += math.Copysign(0.1, target.Y-p.Y)
	}
	fmt.Println("  the first chaser steers to:", *g.w.Get[Velocity](chasers[0]))

	g.w.Delete(g.goal)
	fmt.Println("the goal ends:")
	fmt.Println("  homing:", homing.Len(), "bullets:", g.bullets.Len(), "a chaser is alive:", g.w.Contains(chasers[0]), "holds the pair:", g.w.HasPair[Chases](chasers[0], g.goal))
}

type hasher struct {
	hash.Hash64
}

func (h hasher) Visit(pointer any) {
	fmt.Fprint(h, reflect.ValueOf(pointer).Elem())
}

func hashOf(w *ecs.World) uint64 {
	h := hasher{fnv.New64a()}
	w.Snapshot(h.Visit)

	return h.Sum64()
}

type capture struct {
	values []reflect.Value
}

func (c *capture) Visit(pointer any) {
	value := reflect.ValueOf(pointer).Elem()
	kept := reflect.New(value.Type()).Elem()
	if value.Kind() == reflect.Slice {
		kept.Set(reflect.AppendSlice(reflect.MakeSlice(value.Type(), 0, value.Len()), value))
	} else {
		kept.Set(value)
	}

	c.values = append(c.values, kept)
}

func (c *capture) restore() *restore {
	return &restore{capture: c}
}

type restore struct {
	capture *capture
	next    int
}

func (r *restore) Visit(pointer any) {
	value := reflect.ValueOf(pointer).Elem()
	kept := r.capture.values[r.next]
	r.next++
	if value.Kind() == reflect.Slice {
		value.Set(reflect.AppendSlice(value.Slice(0, 0), kept))
	} else {
		value.Set(kept)
	}
}

func played(ticks int) *game {
	g := newGame()
	g.fire()
	for range ticks {
		g.tick()
	}

	return g
}

func replays() {
	fmt.Println("two games played by the same calls, six ticks each:")
	a, b := played(6), played(6)
	fmt.Println("  the same hash:", hashOf(a.w) == hashOf(b.w), "the same bullets:", slices.Equal(a.entities(), b.entities()), a.entities())
	fmt.Println("  a game one tick behind hashes apart:", hashOf(a.w) != hashOf(played(5).w))

	fmt.Println("a capture, two more ticks, and a restore:")
	taken := &capture{}
	a.w.Snapshot(taken.Visit)
	at := hashOf(a.w)
	a.tick()
	a.tick()
	fmt.Println("  bullets two ticks on:", a.bullets.Len(), "the hash moved:", hashOf(a.w) != at)
	a.w.Snapshot(taken.restore().Visit)
	fmt.Println("  restored, bullets:", a.bullets.Len(), "the hash of the capture:", hashOf(a.w) == at)
	a.tick()
	a.tick()
	b.tick()
	b.tick()
	fmt.Println("  played again, the same hash as the game that never went back:", hashOf(a.w) == hashOf(b.w))
}

func crowded() {
	fmt.Printf("a level of %d things, %d of them bullets, every bullet moved once:\n", things, flying)

	fat := make([]Thing, things)
	alone := make([]Bullet, 0, flying)
	positions := make(map[int]Position, things)
	velocities := make(map[int]Velocity, flying)
	w := ecs.NewWorld()
	walls := ecs.NewMapper2[Position, Wall](w)
	spawner := ecs.NewMapper2[Position, Velocity](w)
	for i := range fat {
		at := Position{float64(i % 100), float64(i / 100)}
		positions[i] = at
		if i%(things/flying) != 0 {
			fat[i] = Thing{Position: at, Health: 1}
			walls.New(at, Wall{})

			continue
		}

		fat[i] = Thing{Position: at, Velocity: Velocity{1, 0}, Moves: true}
		alone = append(alone, Bullet{at, Velocity{1, 0}})
		velocities[i] = Velocity{1, 0}
		spawner.New(at, Velocity{1, 0})
	}
	movers := ecs.NewQuery2[Position, Velocity](w)

	report("one slice of every Thing", flying, func() {
		for i := range fat {
			t := &fat[i]
			if !t.Moves {
				continue
			}

			t.Position.X += t.Velocity.X
			t.Position.Y += t.Velocity.Y
		}
	})
	report("a map of each component", flying, func() {
		for id, v := range velocities {
			p := positions[id]
			p.X += v.X
			p.Y += v.Y
			positions[id] = p
		}
	})
	report("a slice of the bullets alone", flying, func() {
		for i := range alone {
			b := &alone[i]
			b.Position.X += b.Velocity.X
			b.Position.Y += b.Velocity.Y
		}
	})
	report("movers.All()", flying, func() {
		for row := range movers.All() {
			p, v := row.Get()
			p.X += v.X
			p.Y += v.Y
		}
	})
	report("movers.Tables()", flying, func() {
		for table := range movers.Tables() {
			positions, velocities := table.Get()
			for i := range positions {
				positions[i].X += velocities[i].X
				positions[i].Y += velocities[i].Y
			}
		}
	})
}

func cost() {
	fmt.Printf("what a change costs an entity, over %d bullets, the median of %d runs:\n", flying, runs)

	w := ecs.NewWorld()
	spawner := ecs.NewMapper2[Position, Velocity](w)
	explosive := ecs.NewMapper1[Explosive](w)
	bullets := ecs.NewQuery2[Position, Velocity](w)
	positions := ecs.NewQuery1[Position](w)
	all := bullets.Batch()
	spawner.NewBatch(flying, Position{}, Velocity{1, 0})
	var entities []ecs.Entity
	for table := range bullets.Tables() {
		entities = append(entities, table.Entities()...)
	}

	report("w.Get[Position](bullet)", flying, func() {
		for _, e := range entities {
			sinkPosition = w.Get[Position](e)
		}
	})
	report("positions.Get(bullet)", flying, func() {
		for _, e := range entities {
			sinkPosition = positions.Get(e)
		}
	})
	report("explosive.Add and Remove, a bullet at a time", flying, func() {
		for _, e := range entities {
			explosive.Add(e)
		}
		for _, e := range entities {
			explosive.Remove(e)
		}
	})
	report("explosive.SetBatch and RemoveBatch", flying, func() {
		explosive.SetBatch(all, Explosive{})
		explosive.RemoveBatch(all)
	})
	report("w.Delete in the range and spawner.New", flying, func() {
		for row := range bullets.All() {
			w.Delete(row.Entity())
		}
		for range flying {
			spawner.New(Position{}, Velocity{1, 0})
		}
	})
	report("w.DeleteBatch and spawner.NewBatch", flying, func() {
		w.DeleteBatch(all)
		spawner.NewBatch(flying, Position{}, Velocity{1, 0})
	})
}

func report(name string, count int, run func()) {
	allocations := testing.AllocsPerRun(100, run)
	fmt.Printf("  %-46s %8.2f ns an entity, %g allocations\n", name, median(run)/float64(count), allocations)
}

func median(run func()) float64 {
	times := make([]float64, runs)
	for i := range times {
		result := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				run()
			}
		})
		times[i] = float64(result.T.Nanoseconds()) / float64(result.N)
	}
	slices.Sort(times)

	return times[runs/2]
}

var (
	sinkPosition *Position

	rows = []string{
		"...............",
		"..#.....#......",
		"..#.....#....G.",
		"..#..~~.#......",
		"....S~~........",
		"..#..~~...##...",
		"..#.......#....",
		"..........#....",
		"...............",
	}
)
