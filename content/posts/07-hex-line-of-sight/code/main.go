//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	hex "github.com/gravitton/hexagon"
)

var (
	guard    = hex.Pt(0, 0)
	intruder = hex.Pt(3, 1)
)

func main() {
	walking()
	edges()
	symmetry()
	sweep()
	cone()
	chunks()
}

func among(walls ...hex.Hex) func(hex.Hex) bool {
	return func(h hex.Hex) bool {
		return slices.Contains(walls, h)
	}
}

func seenAlong(a, b hex.Hex, blocked func(hex.Hex) bool) bool {
	line := a.LineTo(b)
	for _, h := range line[1 : len(line)-1] {
		if blocked(h) {
			return false
		}
	}

	return true
}

func walking() {
	fmt.Println("the guard at (0,0), the intruder at (3,1):")
	fmt.Println("  line:", guard.LineTo(intruder))
	fmt.Println("  wall at (1,1):", seenAlong(guard, intruder, among(hex.Pt(1, 1))))
	fmt.Println("  no wall:      ", seenAlong(guard, intruder, among()))
}

func edges() {
	fmt.Println("a wall at (2,0):")
	fmt.Println("  walking the line:", seenAlong(guard, intruder, among(hex.Pt(2, 0))))
	fmt.Println("  HasLineOfSight:  ", guard.HasLineOfSight(intruder, among(hex.Pt(2, 0))))

	for distance := 2; distance <= 8; distance++ {
		for _, target := range guard.Ring(distance) {
			for _, wall := range guard.Range(distance - 1) {
				if wall == guard {
					continue
				}
				if seenAlong(guard, target, among(wall)) && !guard.HasLineOfSight(target, among(wall)) {
					fmt.Printf("  the shortest such case: to %v, wall at %v\n", target, wall)

					return
				}
			}
		}
	}
}

func symmetry() {
	fmt.Println("a wall at (2,0), the intruder looking back:")
	fmt.Println("  guard to intruder:", guard.HasLineOfSight(intruder, among(hex.Pt(2, 0))))
	fmt.Println("  intruder to guard:", intruder.HasLineOfSight(guard, among(hex.Pt(2, 0))))

	target := hex.Pt(2, 2)
	fmt.Println("from (0,0) to (2,2), one wall at a time:")
	for _, wall := range []hex.Hex{hex.Pt(1, 1), hex.Pt(1, 0), hex.Pt(0, 1)} {
		fmt.Printf("  wall at %v: walking the line %t, HasLineOfSight %t\n", wall, seenAlong(guard, target, among(wall)), guard.HasLineOfSight(target, among(wall)))
	}
	both := among(hex.Pt(1, 0), hex.Pt(0, 1))
	fmt.Println("  walls at (1,0) and (0,1): HasLineOfSight", guard.HasLineOfSight(target, both))

	random := rand.New(rand.NewPCG(7, 8))
	walls := map[hex.Hex]bool{}
	for _, h := range guard.Range(12) {
		if random.IntN(5) == 0 {
			walls[h] = true
		}
	}
	blocked := func(h hex.Hex) bool {
		return walls[h]
	}

	pairs, lineAsymmetric, sightAsymmetric, lineOnly, sightOnly := 0, 0, 0, 0, 0
	hexes := guard.Range(12)
	for _, a := range hexes {
		for _, b := range hexes {
			if walls[a] || walls[b] || a == b {
				continue
			}
			pairs++
			if seenAlong(a, b, blocked) != seenAlong(b, a, blocked) {
				lineAsymmetric++
			}
			if a.HasLineOfSight(b, blocked) != b.HasLineOfSight(a, blocked) {
				sightAsymmetric++
			}
			switch line, sight := seenAlong(a, b, blocked), a.HasLineOfSight(b, blocked); {
			case line && !sight:
				lineOnly++
			case sight && !line:
				sightOnly++
			}
		}
	}
	fmt.Printf("%d ordered pairs among walls on a fifth of the hexes:\n", pairs)
	fmt.Println("  walking the line, a to b differs from b to a:", lineAsymmetric)
	fmt.Println("  HasLineOfSight, a to b differs from b to a:   ", sightAsymmetric)
	fmt.Println("  seen by walking the line, hidden by HasLineOfSight:", lineOnly)
	fmt.Println("  seen by HasLineOfSight, hidden by walking the line:", sightOnly)
	fmt.Printf("  the two answers differ for %d pairs, one in %.0f\n", lineOnly+sightOnly, float64(pairs)/float64(lineOnly+sightOnly))
}

var sinkCount int

func sweep() {
	walls := map[hex.Hex]bool{}
	inner := rand.New(rand.NewPCG(9, 10))
	for _, h := range guard.Range(40) {
		if h != guard && inner.IntN(12) == 0 {
			walls[h] = true
		}
	}
	outer := rand.New(rand.NewPCG(11, 12))
	for _, h := range guard.Range(80) {
		if guard.DistanceTo(h) > 40 && outer.IntN(12) == 0 {
			walls[h] = true
		}
	}
	blocked := func(h hex.Hex) bool {
		return walls[h]
	}

	fmt.Println("a field of view on one map, walls on one in twelve hexes:")
	fmt.Printf("  %6s %6s %6s %6s %12s %12s\n", "radius", "hexes", "seen", "same", "per hex", "sweep")
	for _, radius := range []int{5, 10, 20, 40, 80} {
		swept := map[hex.Hex]bool{}
		for h := range guard.FieldOfViewSeq(radius, blocked) {
			swept[h] = true
		}
		agree := true
		for h := range guard.SpiralSeq(radius) {
			agree = agree && guard.HasLineOfSight(h, blocked) == swept[h]
		}

		asked := median(func(b *testing.B) {
			for b.Loop() {
				sinkCount = 0
				for h := range guard.SpiralSeq(radius) {
					if guard.HasLineOfSight(h, blocked) {
						sinkCount++
					}
				}
			}
		})
		cast := median(func(b *testing.B) {
			for b.Loop() {
				sinkCount = 0
				for range guard.FieldOfViewSeq(radius, blocked) {
					sinkCount++
				}
			}
		})
		fmt.Printf("  %6d %6d %6d %6t %9.1f µs %9.1f µs\n", radius, hex.RangeLen(radius), len(swept), agree, microseconds(asked), microseconds(cast))
	}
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

func cone() {
	ahead := guard.Neighbor(hex.QPlus)
	behind := guard.Neighbor(hex.QMinus)
	fmt.Println("a cone of radius 6 facing QPlus, two sixth-turns wide:")
	fmt.Println("  hexes:", len(guard.Sector(6, hex.QPlus, 2)))
	fmt.Println("  contains the hex ahead:", guard.SectorContains(6, hex.QPlus, 2, ahead))
	fmt.Println("  contains the hex behind:", guard.SectorContains(6, hex.QPlus, 2, behind))
	fmt.Println("  seen past a wall ahead:", len(guard.FieldOfViewSector(6, hex.QPlus, 2, among(ahead))))
	fmt.Println("  seen with no wall:", len(guard.FieldOfViewSector(6, hex.QPlus, 2, among())))
}

func chunks() {
	const radius = 8
	fled := hex.Pt(20, 5)
	fmt.Println("the intruder at", fled, "in chunks of radius 8:")
	fmt.Println("  Chunk:     ", fled.Chunk(radius))
	fmt.Println("  ChunkIndex:", fled.ChunkIndex(radius))
	fmt.Println("  ChunkLocal:", fled.ChunkLocal(radius))
	type slot struct {
		chunk hex.Hex
		index int
	}
	seen, held, back := map[slot]bool{}, map[hex.Hex]int{}, 0
	for h := range guard.RangeSeq(50) {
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
