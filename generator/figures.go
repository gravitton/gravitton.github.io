package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	geom "github.com/gravitton/geometry"
)

const posts = "content/posts/"

var figures = []figure{
	{posts + "02-generic-numbers/inlining", inlining},
	{posts + "03-closed-boundaries/corners", corners},
	{posts + "04-fused-multiply-add/rounding", rounding},
}

func inlining(t theme) []*panel {
	const (
		post   = "02-generic-numbers"
		budget = 80
		scale  = 1.5
		pitch  = 30.0
		bar    = 16.0
		widest = 158
	)
	labels := []string{"Cast", "Multiply, the wrapper", "Cross, the body", "Multiply, the body"}
	architectures := []struct {
		name  string
		costs []int
	}{
		{"arm64", []int{38, 63, 97, 120}},
		{"amd64", []int{109, 63, 116, 158}},
	}

	var panels []*panel
	for _, architecture := range architectures {
		p := newPanel(t, fmt.Sprintf("GOARCH=%s go build -gcflags=-m=2", architecture.name))
		over := 0
		for i, cost := range architecture.costs {
			quoted(post, fmt.Sprint(cost))
			fill, stroke := t.coolSoft, t.cool
			if cost > budget {
				fill, stroke = t.accentSoft, t.accent
				over++
			}
			y := float64(i) * pitch
			p.polygon(geom.BoxFromMin(geom.Pt(0.0, y), geom.Sz(float64(cost)*scale, bar)).Polygon().Points, style{fill: fill, stroke: stroke, width: 1.5})
			p.canvas.text(geom.Pt(-10.0, y+bar/2), font{size: 11, anchor: "end"}, span{labels[i], t.ink})
			p.canvas.text(geom.Pt(float64(cost)*scale+8, y+bar/2), font{size: 11, anchor: "start"}, span{fmt.Sprint(cost), stroke})
		}
		limit := float64(budget) * scale
		bottom := float64(len(labels)-1)*pitch + bar + 8
		p.canvas.line(geom.Pt(limit, -22.0), geom.Pt(limit, bottom), style{stroke: t.muted, width: 1.5, dashed: true})
		p.canvas.text(geom.Pt(limit+6, -18.0), font{size: 10, family: sans, anchor: "start"}, span{fmt.Sprintf("budget %d", budget), t.muted})
		p.canvas.cover(geom.Pt(widest*scale+40, 0.0))
		p.note = fmt.Sprintf("the float64 instantiations: %d of %d are over the budget and stay a call", over, len(labels))
		panels = append(panels, p)
	}

	return panels
}

func corners(t theme) []*panel {
	const (
		post      = "03-closed-boundaries"
		shrunk    = 100.0
		magnified = 1e14
	)
	low := geom.Pt(851.43, 30.29)
	high := geom.Pt(1274.32, 989.16)
	rectangle := geom.RectangleFromMinMax(low, high)
	topLeft, bottomRight := rectangle.TopLeft(), rectangle.BottomRight()
	area := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(15.0, 10.0))
	exact := topLeft.X <= low.X && low.X <= bottomRight.X && topLeft.Y <= low.Y && low.Y <= bottomRight.Y
	if exact || !rectangle.Contains(low) {
		panic("diagrams: low is no longer outside by <= and inside by Contains")
	}

	whole := paper(t, "geom.RectangleFromMinMax(low, high)", area)
	whole.box(geom.Bx(topLeft.Divide(shrunk), bottomRight.Divide(shrunk)), style{fill: t.coolSoft, stroke: t.cool, width: 2})
	whole.ring(low.Divide(shrunk), t.ink)
	whole.named(low.Divide(shrunk), "low", -0.8, 0.4)
	whole.ring(high.Divide(shrunk), t.ink)
	whole.named(high.Divide(shrunk), "high", 0.5, 0.4)
	zoom := geom.BoxFromMin(low.Divide(shrunk).AddXY(-0.5, -0.5), geom.SzU(1.0))
	whole.box(zoom, style{stroke: t.accent, width: 1.5, dashed: true})
	whole.note = "a cell is 100 units; the dashed square is the corner beside it"

	given := geom.Pt(2.0, 3.0)
	corner := given.Add(topLeft.Subtract(low).Multiply(magnified))
	close := newPanel(t, "rectangle.TopLeft(), magnified")
	close.box(area, style{fill: t.leafSoft})
	close.box(geom.Bx(corner, area.Max), style{fill: t.coolSoft})
	close.rules(area)
	close.line(corner, geom.Pt(area.Max.X, corner.Y), style{stroke: t.cool, width: 2.5})
	close.line(corner, geom.Pt(corner.X, area.Max.Y), style{stroke: t.cool, width: 2.5})
	close.ring(given, t.ink)
	close.named(given, "low", -0.5, 0.4)
	close.result(corner, "TopLeft()", 0.5, -0.6)
	close.note = "a cell is 1e-14; green, within the tolerance of 1e-6"
	quoted(post, "1e-14", "1e-6")

	return []*panel{whole, close}
}

func rounding(t theme) []*panel {
	const (
		x, y  = 13.5, 1.9
		zoom  = 1200.0
		reach = 190.0
		above = -46.0
	)
	rounded := float64(x * y)
	ulp := math.Nextafter(rounded, math.Inf(1)) - rounded
	result := math.FMA(-y, x, rounded)
	exact := geom.Pt(-result/ulp*zoom, above)
	stored := geom.Pt(0.0, 0.0)

	line := func(caption string) *panel {
		p := newPanel(t, caption)
		p.canvas.arrow(geom.Pt(0.0, 0.0), geom.Pt(reach, 0.0), style{stroke: t.edge, width: 1.5})
		p.canvas.arrow(geom.Pt(0.0, 0.0), geom.Pt(-reach, 0.0), style{stroke: t.edge, width: 1.5})
		p.canvas.line(geom.Pt(0.0, -7.0), geom.Pt(0.0, 7.0), style{stroke: t.ink, width: 1.5})
		p.canvas.text(geom.Pt(0.0, 20.0), font{size: 10}, span{fmt.Sprintf("%.17g", rounded), t.ink})
		p.canvas.text(geom.Pt(0.0, 34.0), font{size: 10, family: sans}, span{fmt.Sprintf("the next float64 is %.1f widths of this picture away", zoom/(2*reach)), t.muted})
		p.canvas.line(geom.Pt(exact.X, above), geom.Pt(exact.X, 0.0), style{stroke: t.edge, width: 1, dashed: true})
		p.canvas.text(geom.Pt(exact.X, above-16), font{size: 11}, span{"x·y, exactly", t.ink})

		return p
	}

	twice := line("float64(x*y) - float64(y*x)")
	twice.canvas.arrow(exact, geom.Pt(-3.0, -5.0), style{stroke: t.cool, width: 2})
	twice.canvas.circle(exact, 4.5, style{fill: t.cell, stroke: t.ink, width: 1.5})
	twice.canvas.circle(stored, 4.5, style{fill: t.cool})
	twice.canvas.text(geom.Pt(-12.0, -16.0), font{size: 10, family: sans, anchor: "end"}, span{"both products round here", t.cool})
	twice.note = fmt.Sprintf("two roundings, then the subtraction: %v", float64(x*y)-float64(y*x))

	fused := line("x*y - y*x, fused")
	fused.canvas.line(exact, geom.Pt(0.0, above), style{stroke: t.accent, width: 2.5})
	fused.canvas.line(geom.Pt(0.0, above-5), geom.Pt(0.0, above+5), style{stroke: t.accent, width: 2.5})
	fused.canvas.line(geom.Pt(0.0, above+5), geom.Pt(0.0, -6.0), style{stroke: t.edge, width: 1, dashed: true})
	fused.canvas.circle(exact, 4.5, style{fill: t.accent})
	fused.canvas.circle(stored, 4.5, style{fill: t.cool})
	fused.canvas.text(geom.Pt(-12.0, above), font{size: 10, family: sans, anchor: "end"}, span{fmt.Sprintf("the result, %.3g", result), t.accent})
	fused.canvas.text(geom.Pt(-12.0, -16.0), font{size: 10, family: sans, anchor: "end"}, span{"the other product, rounded", t.cool})
	fused.note = fmt.Sprintf("one rounding, after the subtraction: %v", result)
	quoted("04-fused-multiply-add", fmt.Sprint(result))

	return []*panel{twice, fused}
}

func quoted(post string, values ...string) {
	text, err := os.ReadFile(filepath.Join(directory, posts, post, "index.md"))
	if err != nil {
		panic(fmt.Sprintf("diagrams: %v", err))
	}
	for _, value := range values {
		if !strings.Contains(string(text), value) {
			panic(fmt.Sprintf("diagrams: a figure of %s draws %s, which its post does not quote", post, value))
		}
	}
}
