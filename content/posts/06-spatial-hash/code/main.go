//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/spatial"
)

type Entity int

const (
	extent   = 2000.0
	cellSize = 32.0
)

var (
	resolved   int
	touching   int
	sinkPairs  []spatial.Pair[Entity]
	sinkEntity Entity
)

func main() {
	scan()
	crossover()
	yard()
	agreement()
	border()
	frame()
	settled()
	swept()
	sight()
	cells()
	wrapped()
}

func resolve(a, b Entity, contact geom.Contact[float64]) {
	resolved++
}

func boxes(count int, seed uint64) []geom.Box[float64] {
	random := rand.New(rand.NewPCG(seed, seed+1))
	result := make([]geom.Box[float64], count)
	for i := range result {
		size := geom.Sz(8+random.Float64()*24, 8+random.Float64()*24)
		min := geom.Pt(random.Float64()*(extent-size.Width), random.Float64()*(extent-size.Height))
		result[i] = geom.BoxFromMin(min, size)
	}

	return result
}

func crowdOf(boxes []geom.Box[float64], size float64) *spatial.Hash[Entity, float64] {
	crowd := spatial.NewHash[Entity](size)
	for key, box := range boxes {
		crowd.Set(Entity(key), box)
	}

	return crowd
}

func velocitiesOf(count int) []geom.Vector[float64] {
	random := rand.New(rand.NewPCG(5, 6))
	result := make([]geom.Vector[float64], count)
	for i := range result {
		result[i] = geom.Vec(random.Float64()*4-2, random.Float64()*4-2)
	}

	return result
}

const runs = 5

func median(bench func(*testing.B)) testing.BenchmarkResult {
	results := make([]testing.BenchmarkResult, runs)
	for i := range results {
		results[i] = testing.Benchmark(bench)
	}
	slices.SortFunc(results, func(a, b testing.BenchmarkResult) int {
		return cmp.Compare(microseconds(a), microseconds(b))
	})

	return results[runs/2]
}

func microseconds(result testing.BenchmarkResult) float64 {
	return float64(result.T.Nanoseconds()) / float64(result.N) / 1000
}

func scan() {
	boxes := boxes(1000, 1000)
	pairs := 0
	for i := range boxes {
		pairs += len(boxes) - 1 - i
	}

	collide := median(func(b *testing.B) {
		for b.Loop() {
			for i := range boxes {
				for j := i + 1; j < len(boxes); j++ {
					if contact, ok := geom.Collide[float64](boxes[i], boxes[j]); ok {
						resolve(Entity(i), Entity(j), contact)
					}
				}
			}
		}
	})
	touch := median(func(b *testing.B) {
		for b.Loop() {
			for i := range boxes {
				for j := i + 1; j < len(boxes); j++ {
					if boxes[i].IntersectsBox(boxes[j]) {
						touching++
					}
				}
			}
		}
	})
	fmt.Println("every pair of 1000 boxes:")
	fmt.Println("  pairs:", pairs)
	fmt.Printf("  geom.Collide: %.1f ms, %.1f ns a pair\n", microseconds(collide)/1000, float64(collide.T.Nanoseconds())/float64(collide.N)/float64(pairs))
	fmt.Printf("  IntersectsBox: %.1f ms, %.1f ns a pair\n", microseconds(touch)/1000, float64(touch.T.Nanoseconds())/float64(touch.N)/float64(pairs))
}

func crossover() {
	fmt.Println("every touching pair among entities of 8 to 32 units in a 2000 by 2000 world:")
	fmt.Printf("  %8s %8s %12s %12s\n", "entities", "pairs", "scan", "Hash.Pairs")
	for _, count := range []int{10, 30, 100, 1000, 10000} {
		fixtures := boxes(count, uint64(count))
		crowd := crowdOf(fixtures, cellSize)
		pairs := len(crowd.Pairs())

		scanned := median(func(b *testing.B) {
			for b.Loop() {
				sinkPairs = sinkPairs[:0]
				for i := range fixtures {
					for j := i + 1; j < len(fixtures); j++ {
						if fixtures[i].IntersectsBox(fixtures[j]) {
							sinkPairs = append(sinkPairs, spatial.Pair[Entity]{A: Entity(i), B: Entity(j)})
						}
					}
				}
			}
		})
		hashed := median(func(b *testing.B) {
			for b.Loop() {
				sinkPairs = crowd.AppendPairs(sinkPairs[:0])
			}
		})
		fmt.Printf("  %8d %8d %9.1f µs %9.1f µs\n", count, pairs, microseconds(scanned), microseconds(hashed))
	}
}

func yard() {
	yard := spatial.NewHash[Entity](32.0)

	yard.Set(1, geom.BoxFromMin(geom.Pt(8.0, 8.0), geom.Sz(20.0, 16.0)))
	yard.Set(2, geom.BoxFromMin(geom.Pt(24.0, 16.0), geom.Sz(20.0, 20.0)))
	yard.Set(3, geom.BoxFromMin(geom.Pt(60.0, 10.0), geom.Sz(16.0, 14.0)))
	yard.Set(4, geom.BoxFromMin(geom.Pt(100.0, 12.0), geom.Sz(24.0, 24.0)))
	yard.Set(5, geom.BoxFromMin(geom.Pt(112.0, 30.0), geom.Sz(20.0, 22.0)))
	yard.Set(6, geom.BoxFromMin(geom.Pt(20.0, 60.0), geom.Sz(26.0, 20.0)))

	fmt.Println("the yard of six entities, in cells of 32:")
	fmt.Println("  Pairs:", yard.Pairs())

	query := geom.BoxFromMin(geom.Pt(30.0, 18.0), geom.Sz(24.0, 20.0))
	fmt.Println("  QueryBox:", yard.QueryBox(query))
}

func agreement() {
	fixtures := boxes(1000, 42)
	crowd := crowdOf(fixtures, cellSize)
	random := rand.New(rand.NewPCG(3, 4))

	mismatches := 0
	for range 10000 {
		size := geom.Sz(random.Float64()*200, random.Float64()*200)
		query := geom.BoxFromMin(geom.Pt(random.Float64()*extent, random.Float64()*extent), size)
		expected := 0
		for _, box := range fixtures {
			if box.IntersectsBox(query) {
				expected++
			}
		}
		if len(crowd.QueryBox(query)) != expected {
			mismatches++
		}
	}
	fmt.Println("ten thousand box queries against a scan of the same 1000 boxes, mismatches:", mismatches)
}

func border() {
	index := spatial.NewHash[Entity](32.0)
	left := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(32.0, 10.0))
	right := geom.BoxFromMin(geom.Pt(32+4e-7, 0.0), geom.Sz(10.0, 10.0))
	index.Set(1, left)
	index.Set(2, right)
	fmt.Println("a box ending on a cell border and one starting 4e-7 past it, in the next cell:")
	fmt.Println("  geom says they touch:", left.IntersectsBox(right))
	fmt.Println("  Hash.Pairs:", index.Pairs())
}

func frame() {
	fixtures := boxes(1000, 42)
	crowd := crowdOf(fixtures, cellSize)
	velocities := velocitiesOf(len(fixtures))
	var pairs []spatial.Pair[Entity]
	step := func() {
		for key := range fixtures {
			fixtures[key] = fixtures[key].Translate(velocities[key])
			crowd.Set(Entity(key), fixtures[key])
		}
		pairs = crowd.AppendPairs(pairs[:0])
	}
	for range 100 {
		step()
	}
	fmt.Println("one frame of 1000 moving entities, every Set and the pairs:")
	fmt.Println("  allocations:", testing.AllocsPerRun(100, step))
	result := median(func(b *testing.B) {
		for b.Loop() {
			step()
		}
	})
	fmt.Printf("  time: %.1f µs\n", microseconds(result))
}

func settled() {
	fixtures := boxes(1000, 42)
	crowd := crowdOf(fixtures, cellSize)
	velocities := velocitiesOf(len(fixtures))
	var pairs []spatial.Pair[Entity]
	step := func() {
		for key := range fixtures {
			center := fixtures[key].Center()
			if center.X < 0 || center.X > extent {
				velocities[key].X = -velocities[key].X
			}
			if center.Y < 0 || center.Y > extent {
				velocities[key].Y = -velocities[key].Y
			}
			fixtures[key] = fixtures[key].Translate(velocities[key])
			crowd.Set(Entity(key), fixtures[key])
		}
		pairs = crowd.AppendPairs(pairs[:0])
	}
	for range 20_000 {
		step()
	}
	fmt.Println("the same frame after 20000 frames of bouncing off the edges of the world, every cell entered before:")
	fmt.Println("  allocations:", testing.AllocsPerRun(100, step))

	crowd.Delete(7)
	fmt.Println("  after Delete(7), Get(7):", func() bool {
		_, ok := crowd.Get(7)

		return ok
	}())
}

func swept() {
	wall := geom.Bx(geom.Pt(20.0, 0.0), geom.Pt(22.0, 10.0))
	bullet := geom.Circ(geom.Pt(0.0, 3.0), 0.5)
	flight := geom.Vec(41.6, 6.4)

	lane := spatial.NewHash[Entity](32.0)
	lane.Set(1, wall)

	fmt.Println("the fast bullet of the collisions post, through the wall 2 units thick:")
	lane.Set(2, bullet.Bounds())
	fmt.Println("  pairs with the box of the bullet where it is:", lane.Pairs())
	lane.Set(2, bullet.Bounds().Union(bullet.Translate(flight).Bounds()))
	fmt.Println("  pairs with the box of its whole flight:      ", lane.Pairs())
	hit, ok := geom.Sweep[float64](bullet, flight, wall)
	fmt.Printf("  Sweep of that pair: %t, fraction %.2f\n", ok, hit.Fraction)
}

func sight() {
	line := geom.Seg(geom.Pt(10.0, 10.0), geom.Pt(1990.0, 1990.0))
	fmt.Println("a line of sight across the world, corner to corner:")
	fmt.Printf("  %8s %5s %8s %12s %12s %12s\n", "entities", "keys", "crossed", "scan", "every key", "first key")
	for _, count := range []int{10, 30, 100, 1000, 10000} {
		fixtures := boxes(count, 42)
		crowd := crowdOf(fixtures, cellSize)

		candidates, crossed := 0, 0
		for key := range crowd.QuerySegment(line) {
			candidates++
			if line.IntersectsBox(fixtures[key]) {
				crossed++
			}
		}

		first := median(func(b *testing.B) {
			for b.Loop() {
				for key := range crowd.QuerySegment(line) {
					sinkEntity = key

					break
				}
			}
		})
		all := median(func(b *testing.B) {
			for b.Loop() {
				for key := range crowd.QuerySegment(line) {
					sinkEntity = key
				}
			}
		})
		scanned := median(func(b *testing.B) {
			for b.Loop() {
				for key, box := range fixtures {
					if line.IntersectsBox(box) {
						sinkEntity = Entity(key)
					}
				}
			}
		})
		fmt.Printf("  %8d %5d %8t %9.1f µs %9.1f µs %9.1f µs\n", count, candidates, candidates == crossed, microseconds(scanned), microseconds(all), microseconds(first))
	}
}

func cells() {
	fixtures := boxes(1000, 42)
	fmt.Println("the same 1000 entities, cells of each size, Hash.Pairs:")
	for _, size := range []float64{4, 16, 32, 64, 256, 1024} {
		crowd := crowdOf(fixtures, size)
		result := median(func(b *testing.B) {
			for b.Loop() {
				sinkPairs = crowd.AppendPairs(sinkPairs[:0])
			}
		})
		fmt.Printf("  %5g: %7.1f µs\n", size, microseconds(result))
	}
}

func wrapped() {
	world := geom.BoxFromSize(geom.Sz(1600.0, 900.0))
	ship := geom.BoxFromMin(geom.Pt(1590.0, 400.0), geom.Sz(20.0, 20.0))
	rock := geom.BoxFromMin(geom.Pt(4.0, 410.0), geom.Sz(30.0, 30.0))
	plain := spatial.NewHash[Entity](64.0)
	plain.Set(1, ship)
	plain.Set(2, rock)
	around := spatial.NewWrappedHash[Entity](64.0, world)
	around.Set(1, ship)
	around.Set(2, rock)
	fmt.Println("a ship reaching 10 past the right edge of a world 1600 wide and a rock 4 from its left edge:")
	fmt.Println("  Hash.Pairs:       ", plain.Pairs())
	fmt.Println("  WrappedHash.Pairs:", around.Pairs())

	shot := geom.Ry(geom.Pt(1600.0, 415.0), geom.Vec(1.0, 0.0))
	fmt.Println("a shot from the ship, straight out of the right edge:")
	fmt.Println("  Hash.QueryRay:       ", slices.Sorted(plain.QueryRay(shot)))
	fmt.Println("  WrappedHash.QueryRay:", slices.Sorted(around.QueryRay(shot)))
}
