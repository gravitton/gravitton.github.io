//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/spatial"
)

type Entity int

const (
	world    = 2000.0
	cellSize = 32.0
)

func main() {
	crossover()
	agreement()
	border()
	frame()
	settled()
	swept()
	sight()
	cells()
	wrapped()
}

func boxes(count int, seed uint64) []geom.Box[float64] {
	random := rand.New(rand.NewPCG(seed, seed+1))
	result := make([]geom.Box[float64], count)
	for i := range result {
		size := geom.Sz(8+random.Float64()*24, 8+random.Float64()*24)
		min := geom.Pt(random.Float64()*(world-size.Width), random.Float64()*(world-size.Height))
		result[i] = geom.BoxFromMin(min, size)
	}

	return result
}

func fill(hash *spatial.Hash[Entity, float64], boxes []geom.Box[float64]) {
	for i, box := range boxes {
		hash.Set(Entity(i), box)
	}
}

func scanPairs(dst []spatial.Pair[Entity], boxes []geom.Box[float64]) []spatial.Pair[Entity] {
	for i := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			if boxes[i].IntersectsBox(boxes[j]) {
				dst = append(dst, spatial.Pair[Entity]{A: Entity(i), B: Entity(j)})
			}
		}
	}

	return dst
}

var (
	sinkPairs  []spatial.Pair[Entity]
	sinkEntity Entity
)

func crossover() {
	fmt.Println("every touching pair among entities of 8 to 32 units in a 2000 by 2000 world:")
	fmt.Printf("  %8s %8s %12s %12s\n", "entities", "pairs", "scan", "Hash.Pairs")
	for _, count := range []int{10, 30, 100, 1000, 10000} {
		fixtures := boxes(count, uint64(count))
		hash := spatial.NewHash[Entity](cellSize)
		fill(hash, fixtures)
		pairs := len(hash.Pairs())

		scan := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				sinkPairs = scanPairs(sinkPairs[:0], fixtures)
			}
		})
		hashed := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				sinkPairs = hash.AppendPairs(sinkPairs[:0])
			}
		})
		fmt.Printf("  %8d %8d %9.1f µs %9.1f µs\n", count, pairs, microseconds(scan), microseconds(hashed))
	}
}

func microseconds(result testing.BenchmarkResult) float64 {
	return float64(result.T.Nanoseconds()) / float64(result.N) / 1000
}

func agreement() {
	fixtures := boxes(1000, 42)
	hash := spatial.NewHash[Entity](cellSize)
	fill(hash, fixtures)
	random := rand.New(rand.NewPCG(3, 4))

	mismatches := 0
	for range 10000 {
		size := geom.Sz(random.Float64()*200, random.Float64()*200)
		query := geom.BoxFromMin(geom.Pt(random.Float64()*world, random.Float64()*world), size)
		expected := 0
		for _, box := range fixtures {
			if box.IntersectsBox(query) {
				expected++
			}
		}
		if len(hash.QueryBox(query)) != expected {
			mismatches++
		}
	}
	fmt.Println("ten thousand box queries against a scan of the same 1000 boxes, mismatches:", mismatches)
}

func border() {
	hash := spatial.NewHash[Entity](cellSize)
	left := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(cellSize, 10.0))
	right := geom.BoxFromMin(geom.Pt(cellSize+4e-7, 0.0), geom.Sz(10.0, 10.0))
	hash.Set(1, left)
	hash.Set(2, right)
	fmt.Println("a box ending on a cell border and one starting 4e-7 past it, in the next cell:")
	fmt.Println("  geom says they touch:", left.IntersectsBox(right))
	fmt.Println("  Hash.Pairs:", hash.Pairs())
}

func frame() {
	fixtures := boxes(1000, 42)
	hash := spatial.NewHash[Entity](cellSize)
	fill(hash, fixtures)
	random := rand.New(rand.NewPCG(5, 6))
	velocities := make([]geom.Vector[float64], len(fixtures))
	for i := range velocities {
		velocities[i] = geom.Vec(random.Float64()*4-2, random.Float64()*4-2)
	}
	var pairs []spatial.Pair[Entity]
	step := func() {
		for i := range fixtures {
			fixtures[i] = fixtures[i].Translate(velocities[i])
			hash.Set(Entity(i), fixtures[i])
		}
		pairs = hash.AppendPairs(pairs[:0])
	}
	for range 100 {
		step()
	}
	fmt.Println("one frame of 1000 moving entities, every Set and the pairs:")
	fmt.Println("  allocations:", testing.AllocsPerRun(100, step))
	result := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			step()
		}
	})
	fmt.Printf("  time: %.1f µs\n", microseconds(result))
}

func settled() {
	fixtures := boxes(1000, 42)
	hash := spatial.NewHash[Entity](cellSize)
	fill(hash, fixtures)
	random := rand.New(rand.NewPCG(5, 6))
	velocities := make([]geom.Vector[float64], len(fixtures))
	for i := range velocities {
		velocities[i] = geom.Vec(random.Float64()*4-2, random.Float64()*4-2)
	}
	var pairs []spatial.Pair[Entity]
	step := func() {
		for i := range fixtures {
			center := fixtures[i].Center()
			if center.X < 0 || center.X > world {
				velocities[i].X = -velocities[i].X
			}
			if center.Y < 0 || center.Y > world {
				velocities[i].Y = -velocities[i].Y
			}
			fixtures[i] = fixtures[i].Translate(velocities[i])
			hash.Set(Entity(i), fixtures[i])
		}
		pairs = hash.AppendPairs(pairs[:0])
	}
	for range 20_000 {
		step()
	}
	fmt.Println("the same frame after 20000 frames of bouncing off the edges of the world, every cell entered before:")
	fmt.Println("  allocations:", testing.AllocsPerRun(100, step))
}

func swept() {
	const (
		wall   Entity = 1
		bullet Entity = 2
	)
	shape := geom.Circ(geom.Pt(0.0, 5.0), 0.5)
	flight := geom.Vec(40.0, 0.0)
	block := geom.Bx(geom.Pt(20.0, 0.0), geom.Pt(22.0, 10.0))
	hash := spatial.NewHash[Entity](cellSize)
	hash.Set(wall, block)
	fmt.Println("the bullet of the collisions post, 40 units a frame through a wall 2 units thick:")
	hash.Set(bullet, shape.Bounds())
	fmt.Println("  pairs with the box of the bullet where it is:", hash.Pairs())
	hash.Set(bullet, shape.Bounds().Union(shape.Translate(flight).Bounds()))
	fmt.Println("  pairs with the box of its whole flight:      ", hash.Pairs())
	hit, ok := geom.Sweep[float64](shape, flight, block)
	fmt.Printf("  Sweep of that pair: %t, fraction %.2f\n", ok, hit.Fraction)
}

func wrapped() {
	const (
		ship Entity = 1
		rock Entity = 2
	)
	extent := geom.BoxFromSize(geom.Sz(1600.0, 900.0))
	atRight := geom.BoxFromMin(geom.Pt(1590.0, 400.0), geom.Sz(20.0, 20.0))
	atLeft := geom.BoxFromMin(geom.Pt(4.0, 410.0), geom.Sz(30.0, 30.0))
	plain := spatial.NewHash[Entity](64.0)
	plain.Set(ship, atRight)
	plain.Set(rock, atLeft)
	around := spatial.NewWrappedHash[Entity](64.0, extent)
	around.Set(ship, atRight)
	around.Set(rock, atLeft)
	fmt.Println("a ship reaching 10 past the right edge of a world 1600 wide and a rock 4 from its left edge:")
	fmt.Println("  Hash.Pairs:       ", plain.Pairs())
	fmt.Println("  WrappedHash.Pairs:", around.Pairs())

	shot := geom.Ry(geom.Pt(1600.0, 415.0), geom.Vec(1.0, 0.0))
	fmt.Println("a shot from the ship, straight out of the right edge:")
	fmt.Println("  Hash.QueryRay:       ", slices.Sorted(plain.QueryRay(shot)))
	fmt.Println("  WrappedHash.QueryRay:", slices.Sorted(around.QueryRay(shot)))
}

func sight() {
	fixtures := boxes(1000, 42)
	hash := spatial.NewHash[Entity](cellSize)
	fill(hash, fixtures)
	segment := geom.Seg(geom.Pt(10.0, 10.0), geom.Pt(1990.0, 1990.0))

	candidates, crossed := 0, 0
	for key := range hash.QuerySegment(segment) {
		candidates++
		if segment.IntersectsBox(fixtures[key]) {
			crossed++
		}
	}
	fmt.Println("a line of sight across the world, corner to corner:")
	fmt.Println("  keys QuerySegment yields:", candidates, "of 1000, every one crossed by the segment:", candidates == crossed)

	first := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			for key := range hash.QuerySegment(segment) {
				sinkEntity = key

				break
			}
		}
	})
	all := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			for key := range hash.QuerySegment(segment) {
				sinkEntity = key
			}
		}
	})
	scan := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			for i, box := range fixtures {
				if segment.IntersectsBox(box) {
					sinkEntity = Entity(i)
				}
			}
		}
	})
	fmt.Printf("  stopped at the first key: %.1f µs, every key: %.1f µs, a scan: %.1f µs\n", microseconds(first), microseconds(all), microseconds(scan))
}

func cells() {
	fixtures := boxes(1000, 42)
	fmt.Println("the same 1000 entities, cells of each size, Hash.Pairs:")
	for _, size := range []float64{4, 16, 32, 64, 256, 1024} {
		hash := spatial.NewHash[Entity](size)
		fill(hash, fixtures)
		result := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				sinkPairs = hash.AppendPairs(sinkPairs[:0])
			}
		})
		fmt.Printf("  %5g: %7.1f µs\n", size, microseconds(result))
	}
}
