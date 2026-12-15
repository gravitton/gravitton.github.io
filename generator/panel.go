package main

import (
	"fmt"
	"math"

	geom "github.com/gravitton/geometry"
)

const (
	unit      = 20.0
	yardScale = 2.25
	laneScale = 6.0
)

type sizes struct {
	small  float64
	medium float64
	large  float64
}

var (
	squareCells = sizes{small: 17, medium: 28, large: 48}
	hexCells    = sizes{small: 14, medium: 17, large: 32}
)

type panel struct {
	canvas
	cell float64
}

func newPanel(t theme, caption string) *panel {
	return &panel{canvas: newCanvas(t, caption), cell: unit}
}

func paper(t theme, caption string, area geom.Box[float64]) *panel {
	p := newPanel(t, caption)
	p.rules(area)

	return p
}

func (p *panel) rules(area geom.Box[float64]) {
	if !area.Min.IsZero() || math.Mod(area.Max.X, 5) != 0 || math.Mod(area.Max.Y, 5) != 0 {
		panic(fmt.Sprintf("diagrams: paper %s is not a multiple of 5 from the origin", area))
	}

	for x := area.Min.X; x <= area.Max.X; x++ {
		p.line(geom.Pt(x, area.Min.Y), geom.Pt(x, area.Max.Y), style{stroke: p.theme.edge, width: ruleWidth(x)})
	}
	for y := area.Min.Y; y <= area.Max.Y; y++ {
		p.line(geom.Pt(area.Min.X, y), geom.Pt(area.Max.X, y), style{stroke: p.theme.edge, width: ruleWidth(y)})
	}
}

func ruleWidth(at float64) float64 {
	if math.Mod(at, 5) == 0 {
		return 1
	}

	return 0.4
}

func (p *panel) area(points []point, s style) {
	p.polygon(p.scaledOf(points), s)
}

func (p *panel) path(points []point, s style) {
	p.polyline(p.scaledOf(points), s)
}

func (p *panel) line(a, b point, s style) {
	p.canvas.line(p.scaled(a), p.scaled(b), s)
}

func (p *panel) pointer(from, to point, color string) {
	p.arrow(p.scaled(from), p.scaled(to), style{stroke: color, width: 1.5})
}

func (p *panel) text(at point, anchor, text, color string) {
	p.canvas.text(p.scaled(at), font{size: 12, anchor: anchor, halo: true}, span{text, color})
}

func (p *panel) named(at point, text string, dx, dy float64) {
	p.text(at.AddXY(dx, dy), anchorOf(dx), text, p.theme.ink)
}

func (p *panel) result(at point, text string, dx, dy float64) {
	p.dot(at, p.theme.accent)
	p.text(at.AddXY(dx, dy), anchorOf(dx), text, p.theme.accent)
}

func (p *panel) box(box geom.Box[float64], s style) {
	p.area(box.Polygon().Points, s)
}

func (p *panel) disc(circle geom.Circle[float64], s style) {
	p.circle(p.scaled(circle.Center), circle.Radius*p.cell, s)
}

func (p *panel) dot(at point, color string) {
	p.circle(p.scaled(at), 4, style{fill: color})
}

func (p *panel) ring(at point, color string) {
	p.circle(p.scaled(at), 4, style{fill: p.theme.cell, stroke: color, width: 1.5})
}

func (p *panel) body(at point, radius float64, color string) {
	p.circle(p.scaled(at), radius*p.cell, style{fill: color})
}

func (p *panel) scaled(at point) point {
	return at.Multiply(p.cell)
}

func (p *panel) scaledOf(points []point) []point {
	result := make([]point, len(points))
	for i, at := range points {
		result[i] = p.scaled(at)
	}

	return result
}

func anchorOf(dx float64) string {
	switch {
	case dx > 0:
		return "start"
	case dx < 0:
		return "end"
	default:
		return "middle"
	}
}
