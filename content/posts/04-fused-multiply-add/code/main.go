//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	geom "github.com/gravitton/geometry"
)

func main() {
	fmt.Printf("%s/%s, %s\n", runtime.GOOS, runtime.GOARCH, runtime.Version())
	sum()
	instructions()
	selfCross()
	sweep()
	rounding()
	interpolation()
	statements()
	trigonometry()
	cost()
}

//go:noinline
func dot(a, x, b, y float64) float64 {
	return a*x + b*y
}

//go:noinline
func dotRounded(a, x, b, y float64) float64 {
	return float64(a*x) + float64(b*y)
}

func sum() {
	fmt.Println("a*x + b*y of the vector (0.1, 0.3) with itself:")
	fmt.Println("  a*x + b*y:                        ", dot(0.1, 0.1, 0.3, 0.3))
	fmt.Println("  float64(a*x) + float64(b*y):      ", dotRounded(0.1, 0.1, 0.3, 0.3))
	fmt.Printf("  bits of a*x + b*y:                 %#x\n", math.Float64bits(dot(0.1, 0.1, 0.3, 0.3)))
	fmt.Printf("  bits of float64(a*x) + float64(b*y): %#x\n", math.Float64bits(dotRounded(0.1, 0.1, 0.3, 0.3)))
}

type target struct {
	name    string
	goarch  string
	goamd64 string
}

var targets = []target{
	{"arm64", "arm64", ""},
	{"amd64 v1", "amd64", "v1"},
	{"amd64 v3", "amd64", "v3"},
}

func instructions() {
	for _, function := range []struct {
		expression string
		name       string
	}{
		{"a*x + b*y", "dot"},
		{"a + (b-a)*t", "lerp"},
	} {
		fmt.Println("the instructions of", function.expression+":")
		for _, t := range targets {
			fmt.Printf("  %-9s %s\n", t.name, strings.Join(mnemonics(t.goarch, t.goamd64, function.name), " "))
		}
	}
}

func mnemonics(goarch, goamd64, function string) []string {
	directory, err := os.MkdirTemp("", "fma")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(directory)

	binary := filepath.Join(directory, "program")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Env = append(os.Environ(), "GOARCH="+goarch, "GOAMD64="+goamd64)
	if output, err := build.CombinedOutput(); err != nil {
		panic(string(output))
	}

	output, err := exec.Command("go", "tool", "objdump", "-s", `^main\.`+function+`$`, binary).Output()
	if err != nil {
		panic(err)
	}

	var result []string
	for line := range strings.Lines(string(output)) {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		if !strings.HasPrefix(fields[0], "main.go:") {
			continue
		}
		instruction := strings.Fields(fields[len(fields)-1])[0]
		if strings.Contains(instruction, "MUL") || strings.Contains(instruction, "ADD") || strings.Contains(instruction, "SUB") {
			result = append(result, instruction)
		}
	}

	return result
}

func selfCross() {
	fmt.Println("the cross product of a vector with itself:")
	fmt.Println("  x*y - y*x:                    ", plain(13.5, 1.9))
	fmt.Println("  float64(x*y) - float64(y*x):  ", rounded(13.5, 1.9))
	fmt.Println("  geom.Vec(x, y).Cross(same):   ", geom.Vec(13.5, 1.9).Cross(geom.Vec(13.5, 1.9)))
}

//go:noinline
func plain(x, y float64) float64 {
	return x*y - y*x
}

//go:noinline
func rounded(x, y float64) float64 {
	return float64(x*y) - float64(y*x)
}

func sweep() {
	nonzero := 0
	for i := range 1_000_000 {
		x := float64(float64(i%1000)*0.37) + 0.1
		y := float64(float64(i/1000)*0.53) + 0.3
		if plain(x, y) != 0 {
			nonzero++
		}
	}
	fmt.Println("one million vectors crossed with themselves:")
	fmt.Println("  x*y - y*x is not zero:", nonzero)
}

func rounding() {
	fmt.Println("the same sweep, every product rounded:")
	nonzero := 0
	for i := range 1_000_000 {
		x := float64(float64(i%1000)*0.37) + 0.1
		y := float64(float64(i/1000)*0.53) + 0.3
		if rounded(x, y) != 0 {
			nonzero++
		}
	}
	fmt.Println("  float64(x*y) - float64(y*x) is not zero:", nonzero)
}

//go:noinline
func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func interpolation() {
	random := rand.New(rand.NewPCG(5, 6))
	differs, shown := 0, false
	for range 1_000_000 {
		a, b, t := float64(random.Float64()*1000), float64(random.Float64()*1000), random.Float64()
		library, written := geom.Lerp(a, b, t), lerp(a, b, t)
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

	random = rand.New(rand.NewPCG(5, 6))
	differs = 0
	for range 1_000_000 {
		a, b, t := float64(random.Float64()*1000), float64(random.Float64()*1000), random.Float64()
		if geom.Lerp(a, b, t) != a+float64((b-a)*t) {
			differs++
		}
	}
	fmt.Println("the same calls with the inputs rounded:", differs)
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

func cost() {
	a, b, t := 839.510565690623, 553.9749730153114, 0.8931921076265523
	vector, angle := geom.Vec(13.5, 1.9), 0.8931921076265523
	fmt.Println("what rounding costs, the median of", runs, "runs:")
	for _, m := range []struct {
		name string
		run  func()
	}{
		{"a + (b-a)*t, fused", func() {
			sink = lerp(a, b, t)
		}},
		{"geom.Lerp, rounded", func() {
			sink = geom.Lerp(a, b, t)
		}},
		{"a rotation through math.Sincos", func() {
			sinkVector = mathRotate(vector, angle)
		}},
		{"geom.Vector.Rotate, rounded", func() {
			sinkVector = vector.Rotate(angle)
		}},
	} {
		time, allocs := median(m.run)
		fmt.Printf("  %-32s %5.2f ns, %d allocations\n", m.name, time, allocs)
	}
}

const runs = 5

func median(run func()) (float64, int64) {
	times, allocs := make([]float64, runs), int64(0)
	for i := range times {
		result := testing.Benchmark(func(bench *testing.B) {
			for bench.Loop() {
				run()
			}
		})
		times[i] = float64(result.T.Nanoseconds()) / float64(result.N)
		allocs = max(allocs, result.AllocsPerOp())
	}
	slices.Sort(times)

	return times[runs/2], allocs
}

//go:noinline
func mathRotate(vector geom.Vector[float64], angle float64) geom.Vector[float64] {
	sin, cos := math.Sincos(angle)

	return geom.Vec(float64(vector.X*cos)-float64(vector.Y*sin), float64(vector.X*sin)+float64(vector.Y*cos))
}
