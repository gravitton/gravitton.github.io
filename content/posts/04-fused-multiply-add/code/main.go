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
	statements()
	lerp()
	trigonometry()
	fmt.Println("what rounding costs:")
	lerpCost()
	rotateCost()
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

func statements() {
	random := rand.New(rand.NewPCG(5, 6))
	differs := 0
	for range 1_000_000 {
		a, b, t := random.Float64()*1000, random.Float64()*1000, random.Float64()
		if geom.Lerp(a, b, t) != a+float64((b-a)*t) {
			differs++
		}
	}
	fmt.Println("one million calls with inputs left unrounded, a + float64((b-a)*t) differs from geom.Lerp:", differs)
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
	random := rand.New(rand.NewPCG(5, 6))
	sines, lengths, angles, shown := 0, 0, 0, false
	for range 1_000_000 {
		angle := float64(random.Float64()*2000) - 1000
		sin, cos := math.Sincos(angle)
		turned := geom.Vec(1.0, 0.0).Rotate(angle)
		if turned.X != cos || turned.Y != sin {
			sines++
			if !shown {
				fmt.Printf("math.Sincos(%v):\n", angle)
				fmt.Printf("  math.Sincos:                 %.17g, %.17g\n", sin, cos)
				fmt.Printf("  geom.Vec(1, 0).Rotate, y, x: %.17g, %.17g\n", turned.Y, turned.X)
				shown = true
			}
		}
		vector := geom.Vec(float64(random.Float64()*1000), float64(random.Float64()*1000))
		if math.Hypot(vector.X, vector.Y) != vector.Length() {
			lengths++
		}
		if math.Atan2(vector.Y, vector.X) != vector.Angle() {
			angles++
		}
	}
	fmt.Println("one million calls, the math package differs from geom:")
	fmt.Println("  math.Sincos from Rotate:", sines)
	fmt.Println("  math.Hypot from Length: ", lengths)
	fmt.Println("  math.Atan2 from Angle:  ", angles)
}

var (
	sink       float64
	sinkVector geom.Vector[float64]
)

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

func rotateCost() {
	vector, angle := geom.Vec(13.5, 1.9), 0.8931921076265523
	for _, r := range []struct {
		name   string
		rotate func(vector geom.Vector[float64], angle float64) geom.Vector[float64]
	}{{"math.Sincos", mathRotate}, {"geom.Rotate", geom.Vector[float64].Rotate}} {
		result := testing.Benchmark(func(bench *testing.B) {
			for bench.Loop() {
				sinkVector = r.rotate(vector, angle)
			}
		})
		fmt.Printf("  %-12s %.2f ns\n", r.name, float64(result.T.Nanoseconds())/float64(result.N))
	}
}

//go:noinline
func mathRotate(vector geom.Vector[float64], angle float64) geom.Vector[float64] {
	sin, cos := math.Sincos(angle)

	return geom.Vec(float64(vector.X*cos)-float64(vector.Y*sin), float64(vector.X*sin)+float64(vector.Y*cos))
}
