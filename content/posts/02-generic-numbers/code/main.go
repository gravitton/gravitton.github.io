//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
	"slices"
	"testing"

	geom "github.com/gravitton/geometry"
)

var (
	sinkFloat   float64
	sinkVector  geom.Vector[float64]
	sinkPlain   position
	sinkMutable mutablePosition
)

func main() {
	profile := flag.String("cpuprofile", "", "write a CPU profile of the measured work")
	flag.Parse()
	if *profile != "" {
		file, err := os.Create(*profile)
		if err != nil {
			panic(err)
		}
		defer file.Close()
		if err := pprof.StartCPUProfile(file); err != nil {
			panic(err)
		}
		defer pprof.StopCPUProfile()
	}

	story()
	inlining()
	rounding()

	fmt.Printf("median of %d runs, over %d vectors:\n", runs, count)
	for _, m := range []struct {
		name  string
		bench func(*testing.B)
	}{
		{"cross, plain struct", crossPlain},
		{"cross, geom.Vector[float64]", crossGeneric},
		{"multiply, geom.Vector[float64]", multiplyFloat},
		{"add, plain struct", addPlain},
		{"add, changed in place", addInPlace},
		{"multiply, plain struct", multiplyPlain},
		{"multiply, changed in place", multiplyInPlace},
		{"normalize, plain struct", normalizePlain},
		{"normalize, changed in place", normalizeInPlace},
	} {
		fmt.Printf("  %-32s %5.2f ns a vector\n", m.name, median(m.bench))
	}
}

const (
	count = 1024
	runs  = 5
)

func median(bench func(*testing.B)) float64 {
	times := make([]float64, runs)
	for i := range times {
		result := testing.Benchmark(bench)
		times[i] = float64(result.T.Nanoseconds()) / float64(result.N) / count
	}
	slices.Sort(times)

	return times[runs/2]
}

func plainVectors() []position {
	vectors := make([]position, count)
	for i := range vectors {
		vectors[i] = position{float64(i%37) * 0.25, float64(i%41) * -0.5}
	}

	return vectors
}

func mutableVectors() []mutablePosition {
	vectors := make([]mutablePosition, count)
	for i, v := range plainVectors() {
		vectors[i] = mutablePosition(v)
	}

	return vectors
}

func geomVectors() []geom.Vector[float64] {
	vectors := make([]geom.Vector[float64], count)
	for i, v := range plainVectors() {
		vectors[i] = geom.Vec(v.X, v.Y)
	}

	return vectors
}

func crossPlain(bench *testing.B) {
	vectors := plainVectors()
	for range bench.N {
		sum := 0.0
		for i := 1; i < len(vectors); i++ {
			sum += vectors[i].cross(vectors[i-1])
		}
		sinkFloat = sum
	}
}

func crossGeneric(bench *testing.B) {
	vectors := geomVectors()
	for range bench.N {
		sum := 0.0
		for i := 1; i < len(vectors); i++ {
			sum += vectors[i].Cross(vectors[i-1])
		}
		sinkFloat = sum
	}
}

func multiplyFloat(bench *testing.B) {
	vectors := geomVectors()
	for range bench.N {
		sum := geom.Vector[float64]{}
		for _, v := range vectors {
			sum = sum.Add(v.Multiply(1.5))
		}
		sinkVector = sum
	}
}

func addPlain(bench *testing.B) {
	vectors := plainVectors()
	for range bench.N {
		sum := position{}
		for _, v := range vectors {
			sum = sum.add(v)
		}
		sinkPlain = sum
	}
}

func addInPlace(bench *testing.B) {
	vectors := mutableVectors()
	for range bench.N {
		sum := mutablePosition{}
		for _, v := range vectors {
			sum.add(v)
		}
		sinkMutable = sum
	}
}

func multiplyPlain(bench *testing.B) {
	vectors := plainVectors()
	for range bench.N {
		sum := position{}
		for _, v := range vectors {
			sum = sum.add(v.multiply(1.5))
		}
		sinkPlain = sum
	}
}

func multiplyInPlace(bench *testing.B) {
	vectors := mutableVectors()
	for range bench.N {
		sum := mutablePosition{}
		for _, v := range vectors {
			v.multiply(1.5)
			sum.add(v)
		}
		sinkMutable = sum
	}
}

func normalizePlain(bench *testing.B) {
	vectors := plainVectors()
	for range bench.N {
		sum := position{}
		for _, v := range vectors {
			sum = sum.add(v.normalize())
		}
		sinkPlain = sum
	}
}

func normalizeInPlace(bench *testing.B) {
	vectors := mutableVectors()
	for range bench.N {
		sum := mutablePosition{}
		for _, v := range vectors {
			v.normalize()
			sum.add(v)
		}
		sinkMutable = sum
	}
}
