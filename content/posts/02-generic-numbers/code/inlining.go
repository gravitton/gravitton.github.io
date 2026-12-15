package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
)

var costPattern = regexp.MustCompile(`inline (\S+?):? (?:with cost|function too complex: cost) (\d+)`)

var quoted = []struct {
	architecture string
	function     string
	cost         int
}{
	{"arm64", "Cast[go.shape.float64]", 38},
	{"arm64", "Vector[float64].Multiply", 63},
	{"arm64", "Vector[go.shape.float64].Cross", 97},
	{"arm64", "Vector[go.shape.float64].Multiply", 120},
	{"amd64", "Cast[go.shape.float64]", 109},
	{"amd64", "Vector[float64].Multiply", 63},
	{"amd64", "Vector[go.shape.float64].Cross", 116},
	{"amd64", "Vector[go.shape.float64].Multiply", 158},
}

func inlining() {
	fmt.Println("what the inliner charges, from go build -gcflags=-m=2, against its budget of 80:")
	reported := map[string]map[string]int{}
	for _, q := range quoted {
		if reported[q.architecture] == nil {
			reported[q.architecture] = costsOf(q.architecture)
		}
		cost, ok := reported[q.architecture][q.function]
		if !ok || cost != q.cost {
			fmt.Fprintf(os.Stderr, "%s on %s: the post and its figure quote a cost of %d, the compiler reports %d\n", q.function, q.architecture, q.cost, cost)
			os.Exit(1)
		}
		fmt.Printf("  %s %-34s %3d\n", q.architecture, q.function, cost)
	}
}

func costsOf(architecture string) map[string]int {
	build := exec.Command("go", "build", "-pgo=off", "-o", os.DevNull, "-gcflags=github.com/gravitton/geometry=-m=2", ".")
	build.Env = append(os.Environ(), "GOARCH="+architecture)
	out, err := build.CombinedOutput()
	if err != nil {
		panic(fmt.Errorf("go build for %s: %w\n%s", architecture, err, out))
	}

	costs := map[string]int{}
	for _, match := range costPattern.FindAllSubmatch(out, -1) {
		cost, err := strconv.Atoi(string(match[2]))
		if err != nil {
			panic(fmt.Errorf("inlining cost %q: %w", match[2], err))
		}
		costs[string(match[1])] = cost
	}

	return costs
}

func rounding() {
	directory, err := os.MkdirTemp("", "rounding")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(directory)

	path := filepath.Join(directory, "program")
	build := exec.Command("go", "build", "-pgo=off", "-o", path, ".")
	build.Env = append(os.Environ(), "GOARCH=arm64", "GOOS=linux")
	if out, err := build.CombinedOutput(); err != nil {
		panic(fmt.Errorf("go build for arm64: %w\n%s", err, out))
	}

	fmt.Println("rounding instructions in the arm64 bodies of Multiply:")
	for _, shape := range []string{"float64", "int"} {
		symbol := fmt.Sprintf(`Vector\[go.shape.%s\].Multiply$`, shape)
		out, err := exec.Command("go", "tool", "objdump", "-s", symbol, path).CombinedOutput()
		if err != nil {
			panic(fmt.Errorf("go tool objdump: %w\n%s", err, out))
		}
		if len(out) == 0 {
			panic(fmt.Errorf("go tool objdump: no symbol matches %s", symbol))
		}
		fmt.Printf("  %-8s %d FRINTA\n", shape, bytes.Count(out, []byte("FRINTA")))
	}
}
