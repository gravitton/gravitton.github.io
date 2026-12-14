//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"math/rand/v2"
	"testing"

	hex "github.com/gravitton/hexagon"
)

var origin = hex.Pt(0, 0)

func main() {
	roundTrips()
	symmetry()
	examples()
	sweep()
	allocations()
	chunks()
}

func roundTrips() {
	hexes := origin.Range(50)
	fmt.Printf("%d hexes through every coordinate system and back:\n", len(hexes))
	for _, system := range hex.CoordinateSystems() {
		lost := 0
		for _, h := range hexes {
			if system.From(system.To(h)) != h {
				lost++
			}
		}
		fmt.Printf("  %-13v lost %d\n", system, lost)
	}
}

func symmetry() {
	random := rand.New(rand.NewPCG(7, 8))
	walls := map[hex.Hex]bool{}
	for _, h := range origin.Range(12) {
		if random.IntN(5) == 0 {
			walls[h] = true
		}
	}
	blocked := func(h hex.Hex) bool {
		return walls[h]
	}

	pairs, lineAsymmetric, sightAsymmetric, lineOnly, sightOnly := 0, 0, 0, 0, 0
	hexes := origin.Range(12)
	for _, a := range hexes {
		for _, b := range hexes {
			if walls[a] || walls[b] || a == b {
				continue
			}
			pairs++
			if byLine(a, b, blocked) != byLine(b, a, blocked) {
				lineAsymmetric++
			}
			if a.HasLineOfSight(b, blocked) != b.HasLineOfSight(a, blocked) {
				sightAsymmetric++
			}
			switch line, sight := byLine(a, b, blocked), a.HasLineOfSight(b, blocked); {
			case line && !sight:
				lineOnly++
			case sight && !line:
				sightOnly++
			}
		}
	}
	fmt.Printf("%d ordered pairs among walls on a fifth of the hexes:\n", pairs)
	fmt.Println("  sight by walking LineTo, a to b differs from b to a:", lineAsymmetric)
	fmt.Println("  HasLineOfSight, a to b differs from b to a:          ", sightAsymmetric)
	fmt.Println("  seen by walking LineTo, hidden by HasLineOfSight:    ", lineOnly)
	fmt.Println("  seen by HasLineOfSight, hidden by walking LineTo:    ", sightOnly)
}

func examples() {
	b := hex.Pt(2, 2)
	fmt.Println("from (0,0) to (2,2), one wall at a time:")
	for _, wall := range []hex.Hex{hex.Pt(1, 1), hex.Pt(1, 0), hex.Pt(0, 1)} {
		blocked := func(h hex.Hex) bool {
			return h == wall
		}
		fmt.Printf("  wall at %v: walking LineTo %t, HasLineOfSight %t\n", wall, byLine(origin, b, blocked), origin.HasLineOfSight(b, blocked))
	}

	for distance := 2; distance <= 8; distance++ {
		for _, target := range origin.Ring(distance) {
			for _, wall := range origin.Range(distance - 1) {
				if wall == origin {
					continue
				}
				blocked := func(h hex.Hex) bool {
					return h == wall
				}
				if byLine(origin, target, blocked) && !origin.HasLineOfSight(target, blocked) {
					fmt.Printf("shortest a wall the line steps past: from (0,0) to %v, wall at %v, line %v\n", target, wall, origin.LineTo(target))

					return
				}
			}
		}
	}
}

func byLine(a, b hex.Hex, blocked func(hex.Hex) bool) bool {
	line := a.LineTo(b)
	for _, h := range line[1 : len(line)-1] {
		if blocked(h) {
			return false
		}
	}

	return true
}

var sinkCount int

func sweep() {
	random := rand.New(rand.NewPCG(9, 10))
	walls := map[hex.Hex]bool{}
	for _, h := range origin.Range(40) {
		if h != origin && random.IntN(12) == 0 {
			walls[h] = true
		}
	}
	blocked := func(h hex.Hex) bool {
		return walls[h]
	}

	swept := map[hex.Hex]bool{}
	for h := range origin.FieldOfViewSeq(40, blocked) {
		swept[h] = true
	}
	asked, agree := 0, true
	for h := range origin.SpiralSeq(40) {
		seen := origin.HasLineOfSight(h, blocked)
		if seen {
			asked++
		}
		agree = agree && seen == swept[h]
	}
	fmt.Printf("a field of view of radius 40, %d hexes, walls on one in twelve:\n", hex.RangeLen(40))
	fmt.Println("  visible:", len(swept), "by the sweep,", asked, "by asking each hex, the same hexes:", agree)

	for _, m := range []struct {
		name string
		run  func()
	}{
		{"HasLineOfSight per hex", func() {
			sinkCount = 0
			for h := range origin.SpiralSeq(40) {
				if origin.HasLineOfSight(h, blocked) {
					sinkCount++
				}
			}
		}},
		{"FieldOfViewSeq", func() {
			sinkCount = 0
			for range origin.FieldOfViewSeq(40, blocked) {
				sinkCount++
			}
		}},
	} {
		result := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				m.run()
			}
		})
		fmt.Printf("  %-22s %6.0f µs\n", m.name, float64(result.T.Microseconds())/float64(result.N))
	}
}

var sinkHexes []hex.Hex

func allocations() {
	fmt.Println("allocations of a range of radius 10:")
	fmt.Println("  Range:   ", testing.AllocsPerRun(100, func() {
		sinkHexes = origin.Range(10)
	}))
	fmt.Println("  RangeSeq:", testing.AllocsPerRun(100, func() {
		sinkCount = 0
		for range origin.RangeSeq(10) {
			sinkCount++
		}
	}))
}

func chunks() {
	const radius = 8
	type slot struct {
		chunk hex.Hex
		index int
	}
	seen, held, back := map[slot]bool{}, map[hex.Hex]int{}, 0
	for h := range origin.RangeSeq(50) {
		chunk := h.Chunk(radius)
		seen[slot{chunk, h.ChunkIndex(radius)}] = true
		held[chunk]++
		if chunk.ChunkCenter(radius).Add(hex.HexFromChunkIndex(h.ChunkIndex(radius), radius)) == h {
			back++
		}
	}
	whole := 0
	for _, count := range held {
		if count == hex.RangeLen(radius) {
			whole++
		}
	}
	fmt.Printf("%d hexes in chunks of radius %d, %d hexes each:\n", hex.RangeLen(50), radius, hex.RangeLen(radius))
	fmt.Printf("  chunks touched: %d, whole ones: %d, slots taken: %d\n", len(held), whole, len(seen))
	fmt.Println("  hexes found again from their chunk and slot:", back)
	edge := hex.Pt(radius, 0)
	step := edge.Add(hex.Pt(1, 0))
	fmt.Printf("a map of radius %d that wraps: one step past %v is %v, read as %v, slot %d\n", radius, edge, step, step.ChunkLocal(radius), step.ChunkIndex(radius))
}
