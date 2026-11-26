//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"testing"

	geom "github.com/gravitton/geometry"
)

func main() {
	fmt.Printf("%s/%s, %s\n", runtime.GOOS, runtime.GOARCH, runtime.Version())
	selfCross()
	sweep()
	lerp()
	fmt.Println("what rounding costs:")
	lerpCost()
	trigonometry()
}

func selfCross() {
	x, y := 13.5, 1.9
	fmt.Println("the cross product of a vector with itself:")
	fmt.Println("  x*y - y*x:                    ", plain(x, y, x, y))
	fmt.Println("  float64(x*y) - float64(y*x):  ", rounded(x, y, x, y))
	fmt.Println("  geom.Vec(x, y).Cross(same):   ", geom.Vec(x, y).Cross(geom.Vec(x, y)))
}

//go:noinline
func plain(ax, ay, bx, by float64) float64 {
	return ax*by - ay*bx
}

//go:noinline
func rounded(ax, ay, bx, by float64) float64 {
	return float64(ax*by) - float64(ay*bx)
}

func sweep() {
	nonzero := 0
	for i := range 1_000_000 {
		x := float64(float64(i%1000)*0.37) + 0.1
		y := float64(float64(i/1000)*0.53) + 0.3
		if plain(x, y, x, y) != 0 {
			nonzero++
		}
	}
	fmt.Println("one million vectors crossed with themselves:")
	fmt.Println("  x*y - y*x is not zero:", nonzero)
}

func lerp() {
	random := rand.New(rand.NewPCG(5, 6))
	differs, shown := 0, false
	for range 1_000_000 {
		a, b, t := float64(random.Float64()*1000), float64(random.Float64()*1000), random.Float64()
		library, written := geom.Lerp(a, b, t), plainLerp(a, b, t)
		if library == written {
			continue
		}
		differs++
		if !shown {
			fmt.Printf("lerp(%v, %v, %v):\n", a, b, t)
			fmt.Println("  a + (b-a)*t:", written)
			fmt.Println("  geom.Lerp:  ", library)
			shown = true
		}
	}
	fmt.Println("one million calls, a + (b-a)*t differs from geom.Lerp:", differs)
}

//go:noinline
func plainLerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func trigonometry() {
	fmt.Println("what the rule does not cover:")
	fmt.Printf("  math.Sincos(1e6) = %.17g, %.17g\n", sin(1e6), cos(1e6))
	turned := geom.Vec(1.0, 0.0).Rotate(1e6)
	fmt.Printf("  geom.Vec(1, 0).Rotate(1e6) = %.17g, %.17g\n", turned.X, turned.Y)
}

func sin(x float64) float64 {
	s, _ := math.Sincos(x)
	return s
}

func cos(x float64) float64 {
	_, c := math.Sincos(x)
	return c
}

var sink float64

func lerpCost() {
	a, b, t := 839.510565690623, 553.9749730153114, 0.8931921076265523
	for _, l := range []struct {
		name string
		lerp func(a, b, t float64) float64
	}{{"a + (b-a)*t", plainLerp}, {"geom.Lerp", geom.Lerp[float64]}} {
		result := testing.Benchmark(func(bench *testing.B) {
			for bench.Loop() {
				sink = l.lerp(a, b, t)
			}
		})
		fmt.Printf("  %-12s %.2f ns\n", l.name, float64(result.T.Nanoseconds())/float64(result.N))
	}
}
