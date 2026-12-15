package main

import (
	"fmt"
	"math"

	geom "github.com/gravitton/geometry"
)

type position struct {
	X, Y float64
}

func (p position) cross(q position) float64 {
	return float64(p.X*q.Y) - float64(p.Y*q.X)
}

func (p position) add(q position) position {
	return position{p.X + q.X, p.Y + q.Y}
}

func (p position) multiply(factor float64) position {
	return position{p.X * factor, p.Y * factor}
}

func (p position) normalize() position {
	length := math.Sqrt(float64(p.X*p.X) + float64(p.Y*p.Y))
	if length == 0 {
		return p
	}

	return position{p.X / length, p.Y / length}
}

type mutablePosition struct {
	X, Y float64
}

func (p *mutablePosition) add(q mutablePosition) {
	p.X += q.X
	p.Y += q.Y
}

func (p *mutablePosition) multiply(factor float64) {
	p.X = float64(p.X * factor)
	p.Y = float64(p.Y * factor)
}

func (p *mutablePosition) normalize() {
	length := math.Sqrt(float64(p.X*p.X) + float64(p.Y*p.Y))
	if length == 0 {
		return
	}

	p.X /= length
	p.Y /= length
}

type vector[T geom.Number] struct {
	X, Y T
}

func (v vector[T]) String() string {
	return fmt.Sprintf("⟨%v,%v⟩", v.X, v.Y)
}

func (v vector[T]) multiply(factor float64) vector[T] {
	return vector[T]{
		cast[T](float64(v.X) * factor),
		cast[T](float64(v.Y) * factor),
	}
}

func (v vector[T]) multiplyWith(factor float64, cast func(float64) T) vector[T] {
	return vector[T]{
		cast(float64(v.X) * factor),
		cast(float64(v.Y) * factor),
	}
}

func castConverted[T geom.Number](value float64) T {
	return T(value)
}

func castRounded[T geom.Number](value float64) T {
	return T(math.Round(value))
}

func castBranched[T geom.Number](value float64) T {
	if isInteger[T]() {
		return T(math.Round(value))
	}

	return T(value)
}

func cast[T geom.Number](value float64) T {
	if isInteger[T]() {
		if !geom.IsFinite(value) {
			panic(geom.ErrNonFinite)
		}

		return T(math.Round(value))
	}

	return T(value)
}

func isInteger[T geom.Number]() bool {
	return T(1)/T(2) == 0
}

var (
	nan = math.NaN()
	inf = math.Inf(1)
)

func story() {
	tile := vector[int]{3, 4}
	at := vector[float64]{3, 4}
	fmt.Println("one generic type, cast four ways, and the plain struct it is measured against:")
	fmt.Println("  converted: tile, position", tile.multiplyWith(1.5, castConverted[int]), at.multiplyWith(1.5, castConverted[float64]))
	fmt.Println("  rounded:   tile, position", tile.multiplyWith(1.5, castRounded[int]), at.multiplyWith(1.5, castRounded[float64]))
	fmt.Println("  branched:  tile, position", tile.multiplyWith(1.5, castBranched[int]), at.multiplyWith(1.5, castBranched[float64]))
	fmt.Println("  cast:      tile, position", tile.multiply(1.5), at.multiply(1.5))
	fmt.Println("  position{3, 4}.multiply(1.5)         ", position{3, 4}.multiply(1.5))
	fmt.Println("  geom.Vec(3, 4).Multiply(1.5)         ", geom.Vec(3, 4).Multiply(1.5))
	fmt.Println("  geom.Vec(3.0, 4.0).Multiply(1.5)     ", geom.Vec(3.0, 4.0).Multiply(1.5))
	fmt.Println("  isInteger[int](), isInteger[float64]()", isInteger[int](), isInteger[float64]())
	fmt.Println("  int of NaN, +Inf, -Inf, converted    ", int(nan), int(inf), int(-inf))
}
