//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	geom "github.com/gravitton/geometry"
)

const rectangles = 1_000_000

var sinkBool bool

func main() {
	inside()
	onTheWall()
	oneCorner()
	cornersBuiltFrom()
	toleranceBand()
	agreement()
	cost()
	farAway()
	integers()
	notANumber()
}

func inside() {
	left := geom.Bx(geom.Pt(0.0, 2.0), geom.Pt(10.0, 8.0))
	click := geom.Pt(4.0, 5.0)
	byHand := click.X >= left.Min.X && click.X <= left.Max.X && click.Y >= left.Min.Y && click.Y <= left.Max.Y

	fmt.Println("a click inside a room:")
	fmt.Println("  by hand:", byHand)
	fmt.Println("  Contains:", left.Contains(click))
}

func onTheWall() {
	left := geom.Bx(geom.Pt(0.0, 2.0), geom.Pt(10.0, 8.0))
	right := geom.Bx(geom.Pt(10.0, 2.0), geom.Pt(20.0, 8.0))
	door := geom.Pt(10.0, 5.0)
	shared, _ := left.ClipBox(right)

	fmt.Println("a unit on the wall between two rooms:")
	fmt.Println("  left.Contains(door):", left.Contains(door))
	fmt.Println("  right.Contains(door):", right.Contains(door))
	fmt.Println("  the rooms intersect:", left.IntersectsBox(right))
	fmt.Println("  their common part:", shared.Size(), "area", shared.Area())
}

func oneCorner() {
	low := geom.Pt(851.43, 30.29)
	high := geom.Pt(1274.32, 989.16)
	rectangle := geom.RectangleFromMinMax(low, high)
	corner := rectangle.TopLeft()

	fmt.Printf("a rectangle from (%v, %v) to (%v, %v):\n", low.X, low.Y, high.X, high.Y)
	fmt.Printf("  TopLeft: (%v, %v)\n", corner.X, corner.Y)
	fmt.Printf("  TopLeft - low: %g, %g\n", corner.X-low.X, corner.Y-low.Y)
	fmt.Println("  low inside by <=:", low.X >= corner.X && low.Y >= corner.Y)
	fmt.Println("  low inside by Contains:", rectangle.Contains(low))

	w, h := high.X-low.X, high.Y-low.Y
	center := geom.Pt(low.X+w/2, low.Y+h/2)
	byHand := geom.Pt(center.X-w/2, center.Y-h/2)
	if byHand != corner || center != rectangle.Center {
		panic("the corner by hand is no longer the corner TopLeft returns")
	}
	fmt.Printf("  by hand, center then corner: (%v, %v), (%v, %v)\n", center.X, center.Y, byHand.X, byHand.Y)
}

func cornersBuiltFrom() {
	random := rand.New(rand.NewPCG(1, 2))
	drifted, lostByExact, keptByContains := 0, 0, 0

	for range rectangles {
		low := geom.Pt(float64(random.Float64()*1000), float64(random.Float64()*1000))
		high := geom.Pt(low.X+float64(random.Float64()*1000), low.Y+float64(random.Float64()*1000))
		rectangle := geom.RectangleFromMinMax(low, high)

		if rectangle.TopLeft() != low || rectangle.BottomRight() != high {
			drifted++
		}
		if !containsExactly(rectangle, low) || !containsExactly(rectangle, high) {
			lostByExact++
		}
		if rectangle.Contains(low) && rectangle.Contains(high) {
			keptByContains++
		}
	}

	fmt.Println("rectangles built from two corners:", rectangles)
	fmt.Println("  TopLeft or BottomRight differs from the corner given:", drifted)
	fmt.Println("  a given corner is outside by exact <=:", lostByExact)
	fmt.Println("  both given corners inside by Contains:", keptByContains)
}

func containsExactly(rectangle geom.Rectangle[float64], point geom.Point[float64]) bool {
	low, high := rectangle.TopLeft(), rectangle.BottomRight()

	return point.X >= low.X && point.Y >= low.Y && point.X <= high.X && point.Y <= high.Y
}

func toleranceBand() {
	hall := geom.RectangleFromMinMax(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0))

	fmt.Println("tolerance:", geom.Epsilon[int](), geom.Epsilon[float32](), geom.Epsilon[float64]())
	for _, overshoot := range []float64{5e-7, 5e-6} {
		point := geom.Pt(10+overshoot, 5.0)
		fmt.Printf("  %g past the edge: Contains %t, DistanceTo %g\n", overshoot, hall.Contains(point), hall.DistanceTo(point))
	}
}

func agreement() {
	hall := geom.RectangleFromMinMax(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0))
	random := rand.New(rand.NewPCG(5, 6))
	disagreeing := 0

	for range rectangles {
		point := geom.Pt(10+(random.Float64()-0.5)*4e-6, random.Float64()*10)
		if hall.Contains(point) != (hall.DistanceTo(point) == 0) {
			disagreeing++
		}
	}

	fmt.Println("points within 2e-6 of an edge where Contains and DistanceTo == 0 disagree:", disagreeing, "of", rectangles)
}

func farAway() {
	const base = 10000
	random := rand.New(rand.NewPCG(7, 8))
	beyondFixed, keptByContains := 0, 0

	for range rectangles {
		low := geom.Pt(base+float32(random.Float64()*1000), base+float32(random.Float64()*1000))
		high := geom.Pt(low.X+float32(random.Float64()*1000), low.Y+float32(random.Float64()*1000))
		rectangle := geom.RectangleFromMinMax(low, high)

		if max(drift(rectangle.TopLeft(), low), drift(rectangle.BottomRight(), high)) > geom.Epsilon[float32]() {
			beyondFixed++
		}
		if rectangle.Contains(low) && rectangle.Contains(high) {
			keptByContains++
		}
	}

	away := geom.Vec[float32](base, base)
	farLow := geom.Pt[float32](851.43, 30.29).Add(away)
	farHigh := geom.Pt[float32](1274.32, 989.16).Add(away)
	far := geom.RectangleFromMinMax(farLow, farHigh)

	fmt.Println("far from the origin in float32, at", base)
	fmt.Println("  one room: TopLeft().Y - farLow.Y:", far.TopLeft().Y-farLow.Y, "Contains(farLow):", far.Contains(farLow))
	fmt.Println("  the gap to the next float32:", math.Nextafter32(base, float32(math.Inf(1)))-base)
	fmt.Println("  EpsilonAt float32 there:", geom.EpsilonAt[float32](base))
	fmt.Println("  EpsilonAt float32 near the origin:", geom.EpsilonAt[float32](1))
	fmt.Println("  EpsilonRelative at 1000, in tolerances:", geom.EpsilonRelative[float32](1000, 1000)/geom.Epsilon[float32]())
	fmt.Println("  the tolerance stays at its fixed value up to:", float64(geom.Epsilon[float32]())/0x1p-22, "for float32,", geom.Epsilon[float64]()/0x1p-51, "for float64")
	fmt.Println("  rectangles whose corner drifted past the fixed tolerance:", beyondFixed, "of", rectangles)
	fmt.Println("  both given corners inside by Contains:", keptByContains)
}

func drift(corner, given geom.Point[float32]) float64 {
	return max(math.Abs(float64(corner.X-given.X)), math.Abs(float64(corner.Y-given.Y)))
}

func integers() {
	rectangle := geom.RectangleFromMinMax(geom.Pt(0, 0), geom.Pt(10, 10))

	fmt.Println("integer rectangle 0..10:")
	fmt.Println("  contains (10,10):", rectangle.Contains(geom.Pt(10, 10)))
	fmt.Println("  contains (11,10):", rectangle.Contains(geom.Pt(11, 10)))

	tiles := geom.RectangleFromMinMax(geom.Pt(2, 2), geom.Pt(8, 8))
	pixels := tiles.Rectangle()
	columns := 0
	for x := -20; x <= 20; x++ {
		if tiles.Contains(geom.Pt(x, tiles.Center.Y)) {
			columns++
		}
	}
	corner := tiles.BottomRight()
	fmt.Printf("a rectangle of tiles, %v, and its image.Rectangle, %v:\n", tiles, pixels)
	fmt.Printf("  width %d, lattice columns it contains: %d, pixel columns of the image.Rectangle: %d\n", tiles.Size.Width, columns, pixels.Dx())
	fmt.Printf("  the corner %v: Contains %t, In the image.Rectangle %t\n", corner, tiles.Contains(corner), image.Pt(corner.X, corner.Y).In(pixels))
}

func notANumber() {
	point := geom.Pt(math.NaN(), 5.0)
	hall := geom.RectangleFromMinMax(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0))
	circle := geom.Circ(geom.Pt(5.0, 5.0), 5.0)
	rejectedOutside := !(point.X < 0 || point.X > 10 || point.Y < 0 || point.Y > 10)

	fmt.Println("a point with a NaN coordinate:")
	fmt.Println("  inside by \"not outside\":", rejectedOutside)
	fmt.Println("  inside the rectangle:", hall.Contains(point))
	fmt.Println("  inside the circle:", circle.Contains(point))
	fmt.Println("  inside the polygon:", hall.Polygon().Contains(point))
}

func cost() {
	fmt.Println("what each answer costs, the median of", runs, "runs:")
	for _, m := range []struct {
		name  string
		bench func(*testing.B)
	}{
		{"EqualDelta", equalDelta},
		{"Equal", equal},
		{"EqualRelative", equalRelative},
		{"hall.Contains, a hair past the edge", hallContains},
		{"left.IntersectsBox(right)", roomsIntersect},
	} {
		time, allocs := median(m.bench)
		fmt.Printf("  %-38s %6.2f ns, %d allocations\n", m.name, time, allocs)
	}
}

const runs = 5

func median(bench func(*testing.B)) (float64, int64) {
	times, allocs := make([]float64, runs), int64(0)
	for i := range times {
		result := testing.Benchmark(bench)
		times[i] = float64(result.T.Nanoseconds()) / float64(result.N)
		allocs = max(allocs, result.AllocsPerOp())
	}
	slices.Sort(times)

	return times[runs/2], allocs
}

func equalDelta(bench *testing.B) {
	for i := range bench.N {
		sinkBool = geom.EqualDelta(float64(i), float64(i), geom.Delta)
	}
}

func equal(bench *testing.B) {
	for i := range bench.N {
		sinkBool = geom.Equal(float64(i), float64(i))
	}
}

func equalRelative(bench *testing.B) {
	for i := range bench.N {
		sinkBool = geom.EqualRelative(float64(i), float64(i))
	}
}

func hallContains(bench *testing.B) {
	hall := geom.RectangleFromMinMax(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0))
	point := geom.Pt(10+5e-7, 5.0)
	for bench.Loop() {
		sinkBool = hall.Contains(point)
	}
}

func roomsIntersect(bench *testing.B) {
	left := geom.Bx(geom.Pt(0.0, 2.0), geom.Pt(10.0, 8.0))
	right := geom.Bx(geom.Pt(10.0, 2.0), geom.Pt(20.0, 8.0))
	for bench.Loop() {
		sinkBool = left.IntersectsBox(right)
	}
}
