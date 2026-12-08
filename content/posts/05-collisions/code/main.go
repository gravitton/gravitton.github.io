//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"slices"
	"testing"

	geom "github.com/gravitton/geometry"
)

func main() {
	tunnel()
	resting()
	overlap()
	bounce()
	interfaces()
	cost()
}

var (
	wall   = geom.Bx(geom.Pt(20.0, 0.0), geom.Pt(22.0, 10.0))
	bullet = geom.Circ(geom.Pt(0.0, 5.0), 0.5)
	flight = geom.Vec(40.0, 0.0)

	floor = geom.Bx(geom.Pt(1.0, 6.0), geom.Pt(9.0, 8.0))
	ball  = geom.Circ(geom.Pt(4.0, 5.0), 1.5)
)

func tunnel() {
	fmt.Println("a bullet of radius 0.5 flying 40 units a frame through a wall 2 units thick:")
	fmt.Println("  intersects the wall before the frame:", bullet.IntersectsBox(wall))
	fmt.Println("  intersects the wall after the frame: ", bullet.Translate(flight).IntersectsBox(wall))
	hit, ok := geom.Sweep[float64](bullet, flight, wall)
	fmt.Printf("  Sweep: %t, touches at %v, normal %v, fraction %.3f of the frame\n", ok, hit.Point, hit.Normal, hit.Fraction)
	fmt.Println("  the bullet stops at:", bullet.Translate(flight.Multiply(hit.Fraction)).Center)
}

func resting() {
	resting := geom.Circ(geom.Pt(4.0, 4.5), 1.5)
	contact, ok := resting.CollideBox(floor)
	fmt.Println("a ball resting on the floor, touching at one point:")
	fmt.Println("  Intersects:", resting.IntersectsBox(floor))
	fmt.Printf("  Collide: %t, normal %v, depth %g\n", ok, contact.Normal, contact.Depth)
}

func overlap() {
	contact, _ := ball.CollideBox(floor)
	moved := ball.Translate(contact.Separation())
	fmt.Println("a ball sunk half a unit into the floor:")
	fmt.Printf("  Collide: normal %v, depth %g, at %v\n", contact.Normal, contact.Depth, contact.Points.Items[0])
	fmt.Println("  Separation:", contact.Separation())
	fmt.Println("  moved out, its center:", moved.Center, "distance to the floor:", geom.Distance[float64](moved, floor))
	fmt.Println("  the same contact through geom.Collide:", must(geom.Collide[float64](ball, floor)).Equal(contact))

	crate := geom.RectangleFromCenter(geom.Pt(5.0, 5.0), geom.Sz(3.0, 2.5))
	contact, _ = crate.CollideBox(floor)
	fmt.Printf("a crate lying flat on the floor: %d contact points, %v and %v\n", contact.Points.Count, contact.Points.Items[0], contact.Points.Items[1])
}

func bounce() {
	mirror := geom.Rect(geom.Pt(10.0, 5.0), geom.Sz(2.0, 6.0), 0.35)
	ray := geom.Ry(geom.Pt(1.0, 7.0), geom.Vec(3.0, -1.0))
	hit, ok := ray.HitRectangle(mirror)
	fmt.Println("a ray against a turned rectangle:")
	fmt.Printf("  HitRectangle: %t, at %v, normal %v, %.2f lengths of the direction along the ray\n", ok, hit.Point, hit.Normal, hit.Fraction)
	fmt.Println("  Reflect:", ray.Vector.Reflect(hit.Normal))
	fmt.Println("  the same through Raycast:", must(geom.Raycast[float64](ray, mirror)).Equal(hit))
}

func must[T any](value T, _ bool) T {
	return value
}

var (
	sinkBool    bool
	sinkHit     geom.Hit[float64]
	sinkContact geom.Contact[float64]
)

func interfaces() {
	var a, b geom.Shape[float64] = ball, floor
	fmt.Println("allocations of one test, the shapes known and as Shape values:")
	fmt.Println("  ball.IntersectsBox(floor):            ", testing.AllocsPerRun(100, func() {
		sinkBool = ball.IntersectsBox(floor)
	}))
	fmt.Println("  geom.Intersects[float64](ball, floor):", testing.AllocsPerRun(100, func() {
		sinkBool = geom.Intersects[float64](ball, floor)
	}))
	fmt.Println("  geom.Intersects(a, b) of Shape values:", testing.AllocsPerRun(100, func() {
		sinkBool = geom.Intersects(a, b)
	}))
}

func cost() {
	mirror := geom.Rect(geom.Pt(10.0, 5.0), geom.Sz(2.0, 6.0), 0.35)
	ray := geom.Ry(geom.Pt(1.0, 7.0), geom.Vec(3.0, -1.0))
	fmt.Println("what each answer costs, the median of", runs, "runs:")
	for _, m := range []struct {
		name string
		run  func()
	}{
		{"ball.IntersectsBox(floor)", func() {
			sinkBool = ball.IntersectsBox(floor)
		}},
		{"ball.CollideBox(floor)", func() {
			sinkContact, sinkBool = ball.CollideBox(floor)
		}},
		{"geom.Collide(ball, floor)", func() {
			sinkContact, sinkBool = geom.Collide[float64](ball, floor)
		}},
		{"geom.Sweep(bullet, flight, wall)", func() {
			sinkHit, sinkBool = geom.Sweep[float64](bullet, flight, wall)
		}},
		{"ray.HitRectangle(mirror)", func() {
			sinkHit, sinkBool = ray.HitRectangle(mirror)
		}},
		{"geom.Raycast(ray, mirror)", func() {
			sinkHit, sinkBool = geom.Raycast[float64](ray, mirror)
		}},
	} {
		fmt.Printf("  %-34s %6.1f ns, %g allocations\n", m.name, median(m.run), testing.AllocsPerRun(100, m.run))
	}
}

const runs = 5

func median(run func()) float64 {
	times := make([]float64, runs)
	for i := range times {
		result := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				run()
			}
		})
		times[i] = float64(result.T.Nanoseconds()) / float64(result.N)
	}
	slices.Sort(times)

	return times[runs/2]
}
