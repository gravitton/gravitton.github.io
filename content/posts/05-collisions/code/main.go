//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	"fmt"
	"math"
	"slices"
	"testing"

	geom "github.com/gravitton/geometry"
)

func main() {
	simple()
	slow()
	tunnel()
	forms()
	resting()
	overlap()
	apart()
	bounce()
	swept()
	interfaces()
	cost()
}

var (
	wall   = geom.Bx(geom.Pt(20.0, 0.0), geom.Pt(22.0, 10.0))
	bullet = geom.Circ(geom.Pt(0.0, 3.0), 0.5)
	step   = geom.Vec(5.2, 0.8)
	flight = step.Multiply(8)

	floor = geom.Bx(geom.Pt(1.0, 6.0), geom.Pt(9.0, 8.0))
	ball  = geom.Circ(geom.Pt(4.0, 5.0), 1.5)
)

func simple() {
	player := geom.Circ(geom.Pt(4.0, 5.0), 2.0)
	coin := geom.Circ(geom.Pt(7.0, 5.0), 1.5)
	fmt.Println("a player and a coin, two circles:")
	fmt.Println("  their centers apart:", player.Center.DistanceTo(coin.Center), "their radii together:", player.Radius+coin.Radius)
	fmt.Println("  by hand, the distance against the radii:", player.Center.DistanceTo(coin.Center) <= player.Radius+coin.Radius)
	fmt.Println("  IntersectsCircle:", player.IntersectsCircle(coin))
}

func slow() {
	landed := bullet.Translate(step.Multiply(4))
	contact, ok := landed.CollideBox(wall)
	out := landed.Translate(contact.Separation())
	fmt.Println("the bullet flying", step, "a frame, four frames on:")
	fmt.Println("  its center:", landed.Center, "intersects the wall:", landed.IntersectsBox(wall), "inside it:", wall.ContainsCircle(landed))
	fmt.Printf("  Collide: %t, normal %v, depth %.1f, %d points, the first %v\n", ok, contact.Normal, contact.Depth, contact.Points.Count, contact.Points.Items[0])
	fmt.Println("  Separation:", contact.Separation(), "moved out, its center:", out.Center)
}

func tunnel() {
	fmt.Println("the same bullet flying", flight, "a frame through a wall 2 units thick:")
	fmt.Println("  intersects the wall before the frame:", bullet.IntersectsBox(wall))
	fmt.Println("  intersects the wall after the frame: ", bullet.Translate(flight).IntersectsBox(wall))
	hit, ok := geom.Sweep[float64](bullet, flight, wall)
	fmt.Printf("  Sweep: %t, touches at %v, normal %v, fraction %.3f of the frame\n", ok, hit.Point, hit.Normal, hit.Fraction)
	fmt.Println("  the bullet stops at:", bullet.Translate(flight.Multiply(hit.Fraction)).Center)
	slow, _ := geom.Sweep[float64](bullet, step.Multiply(4), wall)
	fmt.Println("  the slow bullet swept over its four frames touches at:", slow.Point)
}

func forms() {
	landed := bullet.Translate(step.Multiply(4))
	contact, _ := landed.CollideBox(wall)
	ray := geom.Ry(bullet.Center, flight)
	hit, ok := ray.HitBox(wall)
	fmt.Println("each question as a method and as a function:")
	fmt.Println("  Intersects agrees with IntersectsBox:", geom.Intersects[float64](landed, wall) == landed.IntersectsBox(wall))
	fmt.Println("  Collide agrees with CollideBox:", must(geom.Collide[float64](landed, wall)).Equal(contact))
	fmt.Printf("  the flight as a ray, HitBox: %t, at %v\n", ok, hit.Point)
	fmt.Println("  Raycast agrees with HitBox:", must(geom.Raycast(ray, wall)).Equal(hit))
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

func apart() {
	turret := geom.RegularPolygonWithOrientation(geom.Pt(2.5, 5.0), geom.SzU(1.8), 5, geom.OrientationPointyTop)
	target := geom.Cap(geom.Pt(7.0, 2.0), geom.Pt(8.0, 7.0), 1.0)
	on, at := geom.Nearest[float64](turret, target)
	_, touching := geom.Collide[float64](turret, target)
	fmt.Println("a turret and a target that do not touch:")
	fmt.Println("  Intersects:", geom.Intersects[float64](turret, target), "Collide:", touching)
	fmt.Printf("  Distance: %.2f\n", geom.Distance[float64](turret, target))
	fmt.Printf("  Nearest: (%.2f,%.2f) on the turret, (%.2f,%.2f) on the target\n", on.X, on.Y, at.X, at.Y)
}

func swept() {
	enemy := geom.Cap(geom.Pt(2.0, 3.0), geom.Pt(2.0, 6.0), 1.0)
	crate := geom.Rect(geom.Pt(11.0, 4.5), geom.Sz(3.0, 3.0), 0.5)
	motion := geom.Vec(10.0, 1.0)
	hit, ok := geom.Sweep[float64](enemy, motion, crate)
	fmt.Println("a capsule swept into a turned rectangle:")
	fmt.Printf("  Sweep: %t, touches at %v, normal %v, fraction %.2f of the motion\n", ok, hit.Point, hit.Normal, hit.Fraction)

	const directions = 720
	var difference []geom.Point[float64]
	for i := range directions {
		angle := 2 * math.Pi * float64(i) / directions
		direction := geom.Vec(math.Cos(angle), math.Sin(angle))
		difference = append(difference, geom.Pt(0.0, 0.0).Add(crate.Support(direction).Subtract(enemy.Support(direction.Negate()))))
	}
	cast, ok := geom.Ry(geom.Pt(0.0, 0.0), motion).HitPolygon(geom.Pol(difference))
	fmt.Printf("  the motion as a ray from the origin against their difference: %t, fraction %.2f\n", ok, cast.Fraction)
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
		{"geom.Collide[float64](ball, floor)", func() {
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
		fmt.Printf("  %-34s %7.2f ns, %g allocations\n", m.name, median(m.run), testing.AllocsPerRun(100, m.run))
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
