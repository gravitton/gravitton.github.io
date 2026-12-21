//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
	hex "github.com/gravitton/hexagon"
)

const size = 20.0

var (
	guard    = hex.Pt(0, 0)
	intruder = hex.Pt(3, 1)
	fled     = hex.Pt(20, 5)
)

func main() {
	rows()
	axes()
	areas()
	cursor()
	storage()
	turns()
	chunks()
	cost()
}

func northEast(column, row int) (int, int) {
	if row%2 != 0 {
		return column + 1, row - 1
	}

	return column, row - 1
}

func rows() {
	fmt.Println("a step northeast on rows and columns, odd rows shifted right:")
	for _, row := range []int{2, 3} {
		column, up := northEast(2, row)
		fmt.Printf("  from (2,%d): (%d,%d)\n", row, column, up)
	}
	fmt.Println("the same two steps on the two axes:")
	for _, row := range []int{2, 3} {
		from := hex.OffsetOddR.From(geom.Pt(2, row))
		to := from.Neighbor(hex.QPlus)
		column, up := northEast(2, row)
		fmt.Printf("  from %v: %v, the same cell: %t\n", from, to, hex.OffsetOddR.To(to) == geom.Pt(column, up))
	}
}

func axes() {
	fmt.Println("the guard at", guard, "and the intruder at", intruder)
	fmt.Println("  S of the intruder:", intruder.S())
	fmt.Println("  Neighbors:", guard.Neighbors())
	fmt.Println("  DistanceTo:", guard.DistanceTo(intruder))
	q, r, s := intruder.Subtract(guard).QRS()
	fmt.Println("  by hand, half the sum of the three:", (geom.Abs(q)+geom.Abs(r)+geom.Abs(s))/2)
	fmt.Println("  as a map key:", map[hex.Hex]string{intruder: "intruder"}[hex.Pt(3, 1)])
}

func areas() {
	fmt.Println("around the guard:")
	fmt.Println("  Range(2):", len(guard.Range(2)), "RangeLen(2):", hex.RangeLen(2))
	fmt.Println("  Ring(2):", len(guard.Ring(2)), "RingLen(2):", hex.RingLen(2))
	fmt.Println("  Spiral(2):", guard.Spiral(2))
	taken := map[hex.Hex]bool{}
	for _, h := range guard.Range(1) {
		taken[h] = true
	}
	taken[hex.Pt(2, 0)] = true
	asked := 0
	var spawn hex.Hex
	for h := range guard.SpiralSeq(8) {
		asked++
		if !taken[h] {
			spawn = h

			break
		}
	}
	fmt.Printf("  the nearest free hex, by SpiralSeq(8): %v, after %d of %d hexes\n", spawn, asked, hex.RangeLen(8))
	fmt.Printf("  Range(3): %d hexes, Circle(3.5): %d hexes, Range(4): %d hexes\n", len(guard.Range(3)), len(guard.Circle(3.5)), len(guard.Range(4)))
	corner, side := hex.Pt(4, 0), hex.Pt(2, 2)
	fmt.Printf("  %v is %d steps and %.2f away, %v is %d steps and %.2f away\n", corner, guard.DistanceTo(corner), away(corner), side, guard.DistanceTo(side), away(side))
}

func away(h hex.Hex) float64 {
	return center(h.Float()).DistanceTo(center(guard.Float())) / spacing()
}

func spacing() float64 {
	return center(hex.FracPt(1, 0)).DistanceTo(center(hex.FracPt(0, 0)))
}

func center(h hex.FractionalHex) geom.Point[float64] {
	root := math.Sqrt(3)

	return geom.Pt(size*(float64(root*h.Q)+float64(root/2*h.R)), size*1.5*h.R)
}

func fractional(pixel geom.Point[float64]) hex.FractionalHex {
	q := (float64(math.Sqrt(3)*pixel.X) - pixel.Y) / (3 * size)
	r := 2 * pixel.Y / (3 * size)

	return hex.FracPt(q, r)
}

func cursor() {
	layout := grid.NewHexPointyTopLayout(geom.SzU(size), hex.Axial)
	mouse := geom.Pt(30.0, 18.0)
	at := fractional(mouse)
	alone := hex.Pt(int(math.Round(at.Q)), int(math.Round(at.R)))
	fmt.Println("the mouse at", mouse, "on pointy-top hexes of size", size)
	fmt.Printf("  fractional: (%.2f,%.2f), s %.2f\n", at.Q, at.R, at.S())
	fmt.Printf("  each coordinate rounded alone: %v, whose center is %.1f pixels away\n", alone, center(alone.Float()).DistanceTo(mouse))
	fmt.Printf("  Round: %v, whose center is %.1f pixels away\n", at.Round(), center(at.Round().Float()).DistanceTo(mouse))
	fmt.Printf("  no point of a hex is farther from its center than %g pixels\n", size)
	fmt.Println("  the layout of grid names:", hex.Axial.From(layout.IndexAt(mouse)))

	random := rand.New(rand.NewPCG(1, 2))
	wrong, parted := 0, 0
	const points = 1_000_000
	for range points {
		pixel := geom.Pt(float64(random.Float64()*400)-200, float64(random.Float64()*400)-200)
		position := fractional(pixel)
		rounded := position.Round()
		if hex.Pt(int(math.Round(position.Q)), int(math.Round(position.R))) != rounded {
			wrong++
		}
		if hex.Axial.From(layout.IndexAt(pixel)) != rounded {
			parted++
		}
	}
	fmt.Printf("  of %d points, rounding each coordinate alone names another hex for %d, one in %.1f\n", points, wrong, float64(points)/float64(wrong))
	fmt.Println("  points where the conversion by hand and the layout of grid part:", parted)
	edge := hex.FracPt(0.5, 0)
	fmt.Println("  a point on the edge between (0,0) and (1,0) rounds to", edge.Round(), "and moved by (3,1) to", edge.Add(hex.Pt(3, 1).Float()).Round())
}

func storage() {
	fmt.Println("a level of 7 columns by 5 rows, kept in OffsetOddR:")
	index := geom.Pt(6, 4)
	h := hex.OffsetOddR.From(index)
	fmt.Printf("  the last cell %v is the hex %v, and back: %v\n", index, h, hex.OffsetOddR.To(h))
	low, high := 0, 0
	for row := range 5 {
		for column := range 7 {
			q := hex.OffsetOddR.From(geom.Pt(column, row)).Q
			low, high = min(low, q), max(high, q)
		}
	}
	fmt.Printf("  its hexes span q from %d to %d, %d columns of axial storage for 7\n", low, high, high-low+1)
	fmt.Println("  Neighbors of the cell (2,2):", hex.OffsetOddR.Neighbors(geom.Pt(2, 2)))
	fmt.Println("  Neighbors of the cell (2,3):", hex.OffsetOddR.Neighbors(geom.Pt(2, 3)))
	fmt.Println("  Neighbor northeast of (2,2) and (2,3):", hex.OffsetOddR.Neighbor(geom.Pt(2, 2), hex.PointyTopNorthEast), hex.OffsetOddR.Neighbor(geom.Pt(2, 3), hex.PointyTopNorthEast))
	for _, system := range hex.CoordinateSystems() {
		fmt.Printf("  %-12v the intruder %v is %v\n", system, intruder, system.To(intruder))
	}
	trips := 0
	for h := range guard.RangeSeq(50) {
		for _, system := range hex.CoordinateSystems() {
			if system.From(system.To(h)) == h {
				trips++
			}
		}
	}
	fmt.Printf("  %d hexes through 7 systems and back: %d of %d\n", hex.RangeLen(50), trips, 7*hex.RangeLen(50))
	fmt.Println("  DoubleWidth neighbors of (2,2) and (3,3):", hex.DoubleWidth.Offsets(geom.Pt(2, 2)) == hex.DoubleWidth.Offsets(geom.Pt(3, 3)))
}

func turns() {
	tower := []hex.Hex{hex.Pt(0, 0), hex.Pt(1, 0), hex.Pt(2, 0), hex.Pt(2, -1)}
	fmt.Println("a tower of four hexes:", tower)
	turned := make([]hex.Hex, len(tower))
	for i, h := range tower {
		turned[i] = h.Turn(1)
	}
	fmt.Println("  Turn(1):", turned)
	site := hex.Pt(4, 2)
	placed := make([]hex.Hex, len(tower))
	for i, h := range tower {
		placed[i] = h.Add(site).TurnAround(site, 2)
	}
	fmt.Println("  moved to", site, "and TurnAround(site, 2):", placed)
	mirrored := make([]hex.Hex, len(tower))
	for i, h := range tower {
		mirrored[i] = h.ReflectQ()
	}
	fmt.Println("  ReflectQ:", mirrored)
	fmt.Println("  six turns bring", hex.Pt(2, -1), "back to", hex.Pt(2, -1).Turn(6), "and Turn(-1) undoes Turn(1):", hex.Pt(2, -1).Turn(1).Turn(-1))
	same := true
	for h := range guard.RangeSeq(50) {
		same = same && h.Turn(1).DistanceTo(guard) == h.DistanceTo(guard)
	}
	fmt.Println("  a turn keeps the distance to the pivot, for every hex within 50:", same)
	fmt.Println("  the direction QPlus turned once:", hex.QPlus.Turn(1), "and the neighbor turned:", guard.Neighbor(hex.QPlus).Turn(1) == guard.Neighbor(hex.QPlus.Turn(1)))
}

func chunks() {
	const radius = 8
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

var (
	sinkHex     hex.Hex
	sinkHexes   []hex.Hex
	sinkSix     [6]hex.Hex
	sinkInt     int
	sinkPoint   geom.Point[int]
	sinkIndexes [6]geom.Point[int]
)

func cost() {
	position := hex.FracPt(1.72, -0.26)
	index := geom.Pt(2, 3)
	buffer := make([]hex.Hex, 0, hex.RangeLen(8))
	fmt.Println("what each answer costs, the median of 5 runs:")
	rows := []struct {
		name string
		run  func()
	}{
		{"guard.Neighbors()", func() { sinkSix = guard.Neighbors() }},
		{"guard.DistanceTo(fled)", func() { sinkInt = guard.DistanceTo(fled) }},
		{"position.Round()", func() { sinkHex = position.Round() }},
		{"fled.Turn(1)", func() { sinkHex = fled.Turn(1) }},
		{"hex.OffsetOddR.To(fled)", func() { sinkPoint = hex.OffsetOddR.To(fled) }},
		{"hex.OffsetOddR.Neighbors(index)", func() { sinkIndexes = hex.OffsetOddR.Neighbors(index) }},
		{"fled.ChunkIndex(8)", func() { sinkInt = fled.ChunkIndex(8) }},
		{"fled.Chunk(8)", func() { sinkHex = fled.Chunk(8) }},
		{"guard.Range(8), 217 hexes", func() { sinkHexes = guard.Range(8) }},
		{"guard.RangeSeq(8), ranged over", func() {
			for h := range guard.RangeSeq(8) {
				sinkHex = h
			}
		}},
		{"slices.AppendSeq(buffer[:0], guard.RangeSeq(8))", func() { sinkHexes = slices.AppendSeq(buffer[:0], guard.RangeSeq(8)) }},
	}
	for _, row := range rows {
		result := median(func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				row.run()
			}
		})
		fmt.Printf("  %-50s %8.1f ns, %d allocations\n", row.name, nanoseconds(result), result.AllocsPerOp())
	}
}

const runs = 5

func median(bench func(*testing.B)) testing.BenchmarkResult {
	results := make([]testing.BenchmarkResult, runs)
	for i := range results {
		results[i] = testing.Benchmark(bench)
	}
	slices.SortFunc(results, func(a, b testing.BenchmarkResult) int {
		return cmp.Compare(nanoseconds(a), nanoseconds(b))
	})

	return results[runs/2]
}

func nanoseconds(result testing.BenchmarkResult) float64 {
	return float64(result.T.Nanoseconds()) / float64(result.N)
}
