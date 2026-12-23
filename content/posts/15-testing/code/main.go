package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gravitton/assert"
	_ "github.com/gravitton/container"
	_ "github.com/gravitton/ecs"
	_ "github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
	_ "github.com/gravitton/grid"
	hex "github.com/gravitton/hexagon"
	_ "github.com/gravitton/spatial"
	testify "github.com/stretchr/testify/assert"
)

var modules = []string{
	"github.com/gravitton/geometry",
	"github.com/gravitton/hexagon",
	"github.com/gravitton/grid",
	"github.com/gravitton/spatial",
	"github.com/gravitton/container",
	"github.com/gravitton/ecs",
	"github.com/gravitton/errors",
	"github.com/gravitton/assert",
}

func main() {
	example()
	assertions()
	properties()
	fuzzing()
	allocations()
	counts()
}

func example() {
	t := printer{}

	fmt.Println("the first test:")
	scout := geom.Pt(4, 4)
	fmt.Println("  passes:", assert.Equal(t, scout.Add(geom.Vec(1, 1)), geom.Pt(5, 5)))

	fmt.Println("the corner of a room:")
	room := geom.RectangleFromMinMax(geom.Pt(851.43, 30.29), geom.Pt(1274.32, 989.16))
	fmt.Println("  passes:", assert.Equal(t, room.TopLeft(), geom.Pt(851.43, 30.29)))
}

func assertions() {
	t := printer{}
	room := geom.RectangleFromMinMax(geom.Pt(851.43, 30.29), geom.Pt(1274.32, 989.16))

	fmt.Println("the corner within the tolerance:")
	fmt.Println("  passes:", geomtest.AssertPoint(t, room.TopLeft(), geom.Pt(851.43, 30.29)))

	fmt.Println("a distance of 5 against the constant 5:")
	distance := geom.Pt(0.0, 0.0).DistanceTo(geom.Pt(3.0, 4.0))
	fmt.Println("  assert passes:", assert.Equal(t, distance, 5))
	fmt.Println("  testify passes:", testify.Equal(t, 5, distance))

	fmt.Println("a message, then a helper that adds its own:")
	assert.Equal(t, geom.Pt(1, 2), geom.Pt(1, 3), "after the move: ")
	assertBox(t, geom.Bx(geom.Pt(1, 2), geom.Pt(3, 4)), geom.Bx(geom.Pt(1, 3), geom.Pt(3, 4)), "the cell: ")
}

func assertBox(t assert.Testing, actual, expected geom.Box[int], messages ...string) bool {
	t.Helper()

	ok := assert.Equal(t, actual.Min, expected.Min, append(messages, "Min: ")...)
	ok = assert.Equal(t, actual.Max, expected.Max, append(messages, "Max: ")...) && ok

	return ok
}

func properties() {
	t := &counter{}
	room := geom.RectangleFromMinMax(geom.Pt(851.43, 30.29), geom.Pt(1274.32, 989.16))
	points := around(room)

	for _, p := range points {
		assert.Equal(t, room.DistanceTo(p) == 0, room.Contains(p))
	}
	fmt.Printf("DistanceTo and Contains: %d points, %d failures\n", len(points), t.failures)

	t = &counter{}
	asserted := 0
	origin := hex.Pt(0, 0)
	systems := hex.CoordinateSystems()

	for h := range origin.RangeSeq(50) {
		for _, system := range systems {
			assert.Equal(t, system.From(system.To(h)), h)
			asserted++
		}
	}
	fmt.Printf("round trips: %d hexes, %d systems, %d assertions, %d failures\n",
		hex.RangeLen(50), len(systems), asserted, t.failures)
}

func around(room geom.Rectangle[float64]) []geom.Point[float64] {
	random := rand.New(rand.NewPCG(13, 13))
	points := []geom.Point[float64]{room.TopLeft(), room.TopRight(), room.BottomLeft(), room.BottomRight(),
		geom.Pt(851.43, 30.29), geom.Pt(1274.32, 989.16)}
	for range 1000 - len(points) {
		points = append(points, geom.Pt(800+random.Float64()*530, random.Float64()*1020))
	}

	return points
}

func fuzzing() {
	t := &counter{}
	inputs := [][6]int{{0, 0, 6, 1, 0, 2}, {-1, 3, 12, 7, 13, 11}, {40, -17, 20, 3, -5, 4}, {-1000000, 999999, 9, 1, 1, 3}}
	random := rand.New(rand.NewPCG(13, 31))
	for len(inputs) < 1000 {
		inputs = append(inputs, [6]int{random.IntN(200) - 100, random.IntN(200) - 100, random.IntN(25),
			random.IntN(41) - 20, random.IntN(41) - 20, 1 + random.IntN(30)})
	}
	seen := 0
	for _, input := range inputs {
		seen += fieldOfView(t, input[0], input[1], input[2], input[3], input[4], input[5])
	}
	fmt.Printf("FieldOfView against HasLineOfSight: %d maps, %d hexes seen, %d failures\n", len(inputs), seen, t.failures)
}

func fieldOfView(t assert.Testing, q, r, radius, factorQ, factorR, modulus int) int {
	source := hex.Pt(q, r)
	blocked := func(h hex.Hex) bool {
		return geom.FloorMod(h.Q*factorQ+h.R*factorR, modulus) == 0
	}

	var expected []hex.Hex
	for distance := range radius + 1 {
		for h := range source.RingSeq(distance) {
			if source.HasLineOfSight(h, blocked) {
				expected = append(expected, h)
			}
		}
	}
	assert.Equal(t, source.FieldOfView(radius, blocked), expected)

	return len(expected)
}

func allocations() {
	t := printer{}
	origin := hex.Pt(0, 0)

	fmt.Println("pins:")
	fmt.Println("  RangeSeq, none:", assert.Allocates(t, func() {
		for h := range origin.RangeSeq(10) {
			sinkHex = h
		}
	}, 0))
	fmt.Println("  Range, one:", assert.Allocates(t, func() {
		sinkHexes = origin.Range(10)
	}, 1))
	fmt.Println("  Range, pinned at none:")
	assert.Allocates(t, func() {
		sinkHexes = origin.Range(10)
	}, 0)
	fmt.Println("  sinks:", sinkHex, len(sinkHexes))
}

type count struct {
	tests, sections, fuzz, benchmarks, examples, pins, statements, missed int
}

func counts() {
	fmt.Printf("%-10s %-8s %6s %8s %5s %10s %8s %5s %10s %6s\n", "module", "version", "tests", "sections", "fuzz", "benchmarks", "examples", "pins", "statements", "missed")
	var total count
	for _, module := range modules {
		dir, version := locate(module)
		c := walk(dir)
		c.statements, c.missed = coverage(module)
		fmt.Printf("%-10s %-8s %6d %8d %5d %10d %8d %5d %10d %6d\n", filepath.Base(module), version, c.tests, c.sections, c.fuzz, c.benchmarks, c.examples, c.pins, c.statements, c.missed)
		total.tests += c.tests
		total.fuzz += c.fuzz
		total.pins += c.pins
		total.statements += c.statements
	}
	fmt.Printf("total: %d tests, %d fuzz targets, %d pins, %d statements\n", total.tests, total.fuzz, total.pins, total.statements)
	fmt.Printf("one statement missed of %d prints %.1f%%, of %d prints %.1f%%\n", 1999, percent(1998, 1999), 2000, percent(1999, 2000))
}

func percent(covered, statements int) float64 {
	return 100 * float64(covered) / float64(statements)
}

func locate(module string) (dir, version string) {
	fields := strings.Fields(run("go", "list", "-m", "-f", "{{.Dir}} {{.Version}}", module))

	return fields[0], fields[1]
}

func coverage(module string) (statements, missed int) {
	profile := filepath.Join(os.TempDir(), "15-testing-"+filepath.Base(module)+".out")
	run("go", "test", "-coverprofile="+profile, module+"/...")
	file, err := os.Open(profile)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	blocks := map[string][2]int{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 3 {
			continue
		}
		size, _ := strconv.Atoi(fields[1])
		hits, _ := strconv.Atoi(fields[2])
		blocks[fields[0]] = [2]int{size, max(blocks[fields[0]][1], hits)}
	}
	for _, block := range blocks {
		statements += block[0]
		if block[1] == 0 {
			missed += block[0]
		}
	}

	return statements, missed
}

func run(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		panic(fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err))
	}

	return string(out)
}

func walk(dir string) count {
	var c count
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}

		return c.parse(path)
	})
	if err != nil {
		panic(err)
	}

	return c
}

func (c *count) parse(path string) error {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return err
	}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil {
			continue
		}
		c.add(function)
	}

	return nil
}

func (c *count) add(function *ast.FuncDecl) {
	name := function.Name.Name
	switch {
	case strings.HasPrefix(name, "Test"):
		c.tests++
	case strings.HasPrefix(name, "Fuzz"):
		c.fuzz++
	case strings.HasPrefix(name, "Benchmark"):
		c.benchmarks++
	case strings.HasPrefix(name, "Example"):
		c.examples++
	}
	ast.Inspect(function.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch callee(call) {
		case "t.Run":
			c.sections++
		case "assert.Allocates", "assert.AllocatesRuns", "assertAllocations":
			if !strings.HasPrefix(name, "Example") {
				c.pins++
			}
		case "testing.AllocsPerRun":
			if name != "assertAllocations" {
				c.pins++
			}
		}

		return true
	})
}

func callee(call *ast.CallExpr) string {
	if function, ok := call.Fun.(*ast.Ident); ok {
		return function.Name
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	receiver, ok := selector.X.(*ast.Ident)
	if !ok {
		return ""
	}

	return receiver.Name + "." + selector.Sel.Name
}

type printer struct{}

func (printer) Helper() {
}

func (printer) Errorf(format string, args ...any) {
	fmt.Printf("  "+strings.ReplaceAll(format, "\n", "\n  ")+"\n", args...)
}

type counter struct {
	failures int
}

func (*counter) Helper() {
}

func (c *counter) Errorf(string, ...any) {
	c.failures++
}

var (
	sinkHex   hex.Hex
	sinkHexes []hex.Hex
)
