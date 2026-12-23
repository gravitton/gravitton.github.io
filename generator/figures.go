package main

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/gravitton/ecs"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
	hex "github.com/gravitton/hexagon"
	"github.com/gravitton/spatial"
)

const posts = "content/posts/"

var figures = []figure{
	{posts + "01-gravitton-libraries/moving", moving},
	{posts + "01-gravitton-libraries/cursor", cursor},
	{posts + "01-gravitton-libraries/storage", storage},
	{posts + "01-gravitton-libraries/seen", seen},
	{posts + "01-gravitton-libraries/squares", squares},
	{posts + "01-gravitton-libraries/layouts", layouts},
	{posts + "02-generic-numbers/cast", cast},
	{posts + "02-generic-numbers/inlining", inlining},
	{posts + "02-generic-numbers/profile", profile},
	{posts + "03-closed-boundaries/rooms", rooms},
	{posts + "03-closed-boundaries/corners", corners},
	{posts + "03-closed-boundaries/far", far},
	{posts + "03-closed-boundaries/tiles", tiles},
	{posts + "04-fused-multiply-add/rounding", rounding},
	{posts + "04-fused-multiply-add/drift", drift},
	{posts + "05-collisions/pickup", pickup},
	{posts + "05-collisions/pushed", pushed},
	{posts + "05-collisions/tunnelling", tunnelling},
	{posts + "05-collisions/resting", resting},
	{posts + "05-collisions/contacts", contacts},
	{posts + "05-collisions/apart", apart},
	{posts + "05-collisions/bounce", bounce},
	{posts + "05-collisions/difference", difference},
	{posts + "06-spatial-hash/cells", cells},
	{posts + "06-spatial-hash/once", once},
	{posts + "06-spatial-hash/flight", fastBullet},
	{posts + "06-spatial-hash/sight", sight},
	{posts + "06-spatial-hash/wrapped", wrapped},
	{posts + "07-hex-line-of-sight/line", walked},
	{posts + "07-hex-line-of-sight/sweep", sweep},
	{posts + "07-hex-line-of-sight/cone", cone},
	{posts + "08-hexagonal-grids/steps", steps},
	{posts + "08-hexagonal-grids/areas", areas},
	{posts + "08-hexagonal-grids/picked", picked},
	{posts + "08-hexagonal-grids/rows", rows},
	{posts + "08-hexagonal-grids/turned", turned},
	{posts + "08-hexagonal-grids/chunks", chunks},
	{posts + "09-grid-layouts/square", square},
	{posts + "09-grid-layouts/layouts", isoAndHexes},
	{posts + "09-grid-layouts/picking", picking},
	{posts + "09-grid-layouts/order", drawOrder},
	{posts + "10-grid-pathfinding/searches", searches},
	{posts + "10-grid-pathfinding/cheap-steps", cheapSteps},
	{posts + "10-grid-pathfinding/flow", flowField},
	{posts + "10-grid-pathfinding/reach", reachable},
	{posts + "11-regions/order", order},
	{posts + "11-regions/operations", operations},
	{posts + "11-regions/adjacency", adjacency},
	{posts + "11-regions/fog", fog},
	{posts + "12-curves/walk", walk},
	{posts + "12-curves/corners", roundedCorners},
	{posts + "12-curves/clearance", clearance},
	{posts + "12-curves/curve", handCurve},
	{posts + "12-curves/parameter", parameter},
	{posts + "13-ecs/fan", fan},
	{posts + "13-ecs/tables", archetypes},
	{posts + "13-ecs/deferred", deferred},
	{posts + "13-ecs/batch", batched},
	{posts + "13-ecs/chasers", chasers},
}

func moving(t theme) []*panel {
	area := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0))
	soft := style{fill: t.cell, stroke: t.muted, width: 1.5, dashed: true}
	solid := style{fill: t.accentSoft, stroke: t.accent, width: 2}

	velocity := geom.Vec(3.0, -2.0)
	player := geom.Circ(geom.Pt(2.0, 7.0), 1.5)
	moved := paper(t, "player.Translate(velocity)", area)
	moved.disc(player, soft)
	moved.disc(player.Translate(velocity), solid)
	moved.pointer(player.Center, player.Center.Add(velocity), t.ink)
	moved.note = "moving it moves one point"

	crate := geom.Rect(geom.Pt(5.0, 5.0), geom.Sz(6.0, 3.0), 0)
	turned := paper(t, "crate.Rotate(math.Pi / 6)", area)
	turned.area(crate.Polygon().Points, soft)
	turned.area(crate.Rotate(math.Pi/6).Polygon().Points, solid)
	turned.dot(crate.Center, t.ink)
	turned.note = "turned about its center"

	ship := geom.Pol([]point{{X: 0, Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}})
	place := geom.TRSMatrix(5.0, 5.0, math.Pi/2, 2.0, 3.0)
	placed := paper(t, "ship.Transform(place)", area)
	placed.area(ship.Translate(geom.Vec(1.5, 1.5)).Points, soft)
	placed.area(ship.Transform(place).Points, solid)
	placed.named(geom.Pt(1.5, 3.2), "ship", 0, 0)
	placed.note = "scaled, turned and moved"

	return []*panel{moved, turned, placed}
}

func cursor(t theme) []*panel {
	const post = "01-gravitton-libraries"
	at := hex.FracPt(0.48, 0.3)
	alone := hex.Pt(int(math.Round(at.Q)), int(math.Round(at.R)))
	rounded := at.Round()
	if alone == rounded {
		panic("diagrams: rounding each coordinate alone no longer names another hex")
	}

	drawn := func(caption string, named hex.Hex) *panel {
		p := newPanel(t, caption)
		p.cell = hexCells.large
		for _, h := range origin.Range(1) {
			s := style{fill: t.cell, stroke: t.edge, width: 1}
			if h == named {
				s = style{fill: t.accentSoft, stroke: t.accent, width: 2}
			}
			p.hexagon(h, s)
			p.canvas.text(p.scaled(hexCenter(h).AddXY(0, 0.55)), font{size: 10}, span{fmt.Sprintf("%d,%d", h.Q, h.R), t.muted})
		}
		away := fmt.Sprintf("%g", math.Round(hexPoint(at).DistanceTo(hexCenter(named))*100)/100)
		p.line(hexCenter(named), hexPoint(at), style{stroke: t.accent, width: 1.5, dashed: true})
		p.dot(hexCenter(named), t.accent)
		p.dot(hexPoint(at), t.ink)
		p.note = fmt.Sprintf("the cursor is %s from the center of (%d,%d)", away, named.Q, named.R)
		quoted(post, away)

		return p
	}

	naive := drawn("hex.Pt(int(math.Round(cursor.X)), int(math.Round(cursor.Y)))", alone)
	corners := []hex.FractionalHex{hex.FracPt(-0.5, -0.5), hex.FracPt(0.5, -0.5), hex.FracPt(0.5, 0.5), hex.FracPt(-0.5, 0.5)}
	cell := make([]point, len(corners))
	for i, corner := range corners {
		cell[i] = hexPoint(corner)
	}
	naive.area(cell, style{stroke: t.ink, width: 1.5, dashed: true})

	return []*panel{naive, drawn("hex.FracPt(cursor.X, cursor.Y).Round()", rounded)}
}

func storage(t theme) []*panel {
	const (
		post    = "01-gravitton-libraries"
		columns = 5
		rows    = 4
	)
	marked := hex.OffsetOddR.From(geom.Pt(columns-1, rows-1))

	block := func(caption string, hexOf func(x, y int) hex.Hex) *panel {
		p := newPanel(t, caption)
		p.cell = hexCells.large
		for y := range rows {
			for x := range columns {
				h := hexOf(x, y)
				s := style{fill: t.cell, stroke: t.edge, width: 1}
				color := t.muted
				if h == marked {
					s = style{fill: t.accentSoft, stroke: t.accent, width: 2}
					color = t.ink
				}
				p.hexagon(h, s)
				p.canvas.text(p.scaled(hexCenter(h)), font{size: 10}, span{fmt.Sprintf("%d,%d", h.Q, h.R), color})
			}
		}

		return p
	}

	axial := block("hex.Pt(q, r)", hex.Pt)
	axial.note = "axial coordinates from zero: a slanted block"
	offset := block("hex.OffsetOddR.From(geom.Pt(x, y))", func(x, y int) hex.Hex {
		return hex.OffsetOddR.From(geom.Pt(x, y))
	})
	offset.note = fmt.Sprintf("columns and rows of an array: column %d of row %d is the hex (%d,%d)", columns-1, rows-1, marked.Q, marked.R)
	quoted(post, fmt.Sprintf("(%d,%d)", marked.Q, marked.R))

	return []*panel{axial, offset}
}

func seen(t theme) []*panel {
	const (
		post   = "01-gravitton-libraries"
		radius = 6
	)
	var scout, goal hex.Hex
	walls := map[hex.Hex]bool{}
	level := make([]hex.Hex, 0, mapSize().Area())
	for y, row := range seriesMap {
		for x, r := range row {
			h := hex.OffsetOddR.From(geom.Pt(x, y))
			level = append(level, h)
			switch r {
			case '#':
				walls[h] = true
			case 'S':
				scout = h
			case 'G':
				goal = h
			}
		}
	}
	blocked := func(h hex.Hex) bool {
		return walls[h]
	}
	if scout.HasLineOfSight(goal, blocked) {
		panic("diagrams: the scout sees the goal")
	}
	visible := map[hex.Hex]bool{}
	for _, h := range scout.FieldOfView(radius, blocked) {
		visible[h] = true
	}

	p := newPanel(t, fmt.Sprintf("scout.FieldOfView(%d, blocked)", radius))
	p.cell = hexCells.medium
	count := 0
	for _, h := range level {
		fill := t.cell
		switch {
		case walls[h]:
			fill = t.wall
		case visible[h]:
			fill = t.accentSoft
		case scout.DistanceTo(h) <= radius:
			fill = t.shade
		}
		if visible[h] {
			count++
		}
		p.hexagon(h, style{fill: fill, stroke: t.edge, width: 1})
	}
	p.hexagon(scout, style{fill: t.accent, stroke: t.edge, width: 1})
	p.hexagon(goal, style{fill: t.cool, stroke: t.edge, width: 1})
	p.line(hexCenter(scout), hexCenter(goal), style{stroke: t.muted, width: 1.5, dashed: true})
	p.note = fmt.Sprintf("%d hexes of the map seen within %d steps; the goal is behind a wall", count, radius)
	quoted(post, fmt.Sprintf("%d hexes", count))

	return []*panel{p}
}

func squares(t theme) []*panel {
	return []*panel{
		mapped(t, "grid.NewRect", grid.NewRect[tile](mapSize(), grid.RectCellScale(squareCells.small))),
	}
}

func layouts(t theme) []*panel {
	return []*panel{
		mapped(t, "grid.NewIsometric", grid.NewIsometric[tile](mapSize(), grid.IsometricCellScale(squareCells.small))),
		mapped(t, "grid.NewHexFlatTop", grid.NewHexFlatTop[tile](mapSize(), grid.HexFlatTopCellScale(squareCells.small))),
		mapped(t, "grid.NewHexPointyTop", grid.NewHexPointyTop[tile](mapSize(), grid.HexPointyTopCellScale(squareCells.small))),
	}
}

func mapped(t theme, caption string, g *grid.Grid[tile]) *panel {
	const post = "01-gravitton-libraries"
	cursor := geom.Pt(120.0, 60.0)
	scout, goal := painted(g)
	path := g.Path(scout, goal, walkable, stepCost)
	under := g.IndexAt(cursor)

	p := newPanel(t, caption)
	p.cell = 1
	for cell := range g.All() {
		fill := t.cell
		switch {
		case cell.Value().wall:
			fill = t.wall
		case cell.Value().cost > 1:
			fill = t.leafSoft
		}
		p.area(cell.Polygon().Polygon().Points, style{fill: fill, stroke: t.edge, width: 1})
	}
	p.area(g.Cell(under).Polygon().Polygon().Points, style{stroke: t.ink, width: 2})
	centers := make([]point, len(path))
	for i, index := range path {
		centers[i] = g.Cell(index).Center()
	}
	p.path(centers, style{stroke: t.accent, width: 2.5})
	p.body(g.Cell(scout).Center(), squareCells.small*bodySize, t.accent)
	p.body(g.Cell(goal).Center(), squareCells.small*bodySize, t.cool)
	p.ring(cursor, t.ink)
	p.note = fmt.Sprintf("(%d,%d) under the cursor, a path of %d cells", under.X, under.Y, len(path))
	quoted(post, fmt.Sprintf("(%d,%d)", under.X, under.Y), fmt.Sprintf("%d cells", len(path)))

	return p
}

func cast(t theme) []*panel {
	const (
		post   = "02-generic-numbers"
		factor = 1.5
	)
	area := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0))
	start := geom.Pt(3.0, 4.0)
	exact := start.Multiply(factor)
	rounded := geom.Pt(math.Round(exact.X), math.Round(exact.Y))
	tile, position := geom.Vec(3, 4).Multiply(factor), geom.Vec(3.0, 4.0).Multiply(factor)
	if tile.Float().Point() != rounded || position.Point() != exact {
		panic("diagrams: the tile is no longer rounded or the position no longer kept")
	}
	tries := []struct {
		caption  string
		tile     point
		position point
		note     string
	}{
		{"T(value)", geom.Pt(math.Trunc(exact.X), math.Trunc(exact.Y)), exact, "the tile drops its half"},
		{"T(math.Round(value))", rounded, rounded, "the position loses its half"},
		{"cast[T](value)", rounded, exact, "each keeps what its type holds"},
	}

	panels := make([]*panel, len(tries))
	for i, try := range tries {
		p := paper(t, try.caption, area)
		p.pointer(geom.Pt(0.0, 0.0), start, t.muted)
		p.line(start, exact, style{stroke: t.muted, width: 1.5, dashed: true})
		p.box(geom.BoxFromCenter(try.tile, geom.SzU(0.8)), style{fill: t.coolSoft, stroke: t.cool, width: 2})
		p.dot(try.position, t.accent)
		p.named(start, angled(start), 0.5, -0.5)
		p.text(try.tile.AddXY(0, 1.5), "middle", "tile "+angled(try.tile), t.cool)
		p.text(try.position.AddXY(0, 2.5), "middle", "position "+angled(try.position), t.accent)
		p.note = try.note
		quoted(post, angled(try.tile), angled(try.position))
		panels[i] = p
	}

	return panels
}

func angled(at point) string {
	return fmt.Sprintf("⟨%g,%g⟩", at.X, at.Y)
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

func profile(t theme) []*panel {
	const (
		post  = "02-generic-numbers"
		scale = 50.0
		pitch = 30.0
		bar   = 16.0
	)
	labels := []string{"plain struct", "Vector, no profile", "Vector, default.pgo"}
	fills := [][2]string{{t.coolSoft, t.cool}, {t.accentSoft, t.accent}, {t.leafSoft, t.leaf}}
	calls := []struct {
		caption string
		times   []string
	}{
		{"v.Cross(w)", []string{"0.72", "1.17", "0.80"}},
		{"v.Multiply(1.5)", []string{"0.75", "3.32", "0.73"}},
	}

	var panels []*panel
	for _, call := range calls {
		p := newPanel(t, call.caption)
		for i, text := range call.times {
			quoted(post, text)
			nanoseconds, err := strconv.ParseFloat(text, 64)
			if err != nil {
				panic(fmt.Sprintf("diagrams: %v", err))
			}
			y := float64(i) * pitch
			width := nanoseconds * scale
			p.polygon(geom.BoxFromMin(geom.Pt(0.0, y), geom.Sz(width, bar)).Polygon().Points, style{fill: fills[i][0], stroke: fills[i][1], width: 1.5})
			p.canvas.text(geom.Pt(-10.0, y+bar/2), font{size: 11, anchor: "end"}, span{labels[i], t.ink})
			p.canvas.text(geom.Pt(width+8, y+bar/2), font{size: 11, anchor: "start"}, span{text + " ns", fills[i][1]})
		}
		p.canvas.cover(geom.Pt(3.32*scale+60, 0.0))
		p.note = "ns a vector, median of five runs"
		panels = append(panels, p)
	}

	return panels
}

func rooms(t theme) []*panel {
	left := geom.Bx(geom.Pt(0.0, 2.0), geom.Pt(10.0, 8.0))
	right := geom.Bx(geom.Pt(10.0, 2.0), geom.Pt(20.0, 8.0))
	door := geom.Pt(10.0, 5.0)
	if !left.Contains(door) || !right.Contains(door) {
		panic("diagrams: the door is no longer in both rooms")
	}

	p := paper(t, "left.Contains(door), right.Contains(door)", geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(20.0, 10.0)))
	p.box(left, style{fill: t.coolSoft, stroke: t.cool, width: 2})
	p.box(right, style{fill: t.leafSoft, stroke: t.leaf, width: 2})
	p.named(geom.Pt(5.0, 4.5), "left", 0, 0)
	p.named(geom.Pt(15.0, 4.5), "right", 0, 0)
	p.result(door, "door", 0.5, -0.6)
	p.note = "the unit on the wall is in both rooms"

	return []*panel{p}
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

func far(t theme) []*panel {
	const (
		post  = "03-closed-boundaries"
		base  = 10000
		gap   = 60.0
		reach = 2
	)
	quoted(post, "9.8e-4", "2.4e-3", "1e-4")
	spacing := float64(math.Nextafter32(base, float32(math.Inf(1))) - base)
	if fmt.Sprintf("%.1e", spacing) != "9.8e-04" || fmt.Sprintf("%.1e", geom.EpsilonAt[float32](base)) != "2.4e-03" {
		panic("diagrams: the float32 values far from the origin are no longer 9.8e-4 apart or the tolerance 2.4e-3")
	}
	away := geom.Vec[float32](base, base)
	low := geom.Pt[float32](851.43, 30.29).Add(away)
	rectangle := geom.RectangleFromMinMax(low, geom.Pt[float32](1274.32, 989.16).Add(away))
	drift := float64(rectangle.TopLeft().Y-low.Y) / spacing
	if drift != -1 || !rectangle.Contains(low) {
		panic("diagrams: the corner far from the origin is no longer one float below low and inside")
	}
	pixels := gap / spacing

	line := func(caption string, tolerance float64, note string) *panel {
		p := newPanel(t, caption)
		half := tolerance * pixels
		p.canvas.polygon([]point{geom.Pt(-half, -18.0), geom.Pt(half, -18.0), geom.Pt(half, 18.0), geom.Pt(-half, 18.0)}, style{fill: t.leafSoft, stroke: t.leaf, width: 1.5})
		p.canvas.line(geom.Pt(-(reach+0.6)*gap, 0.0), geom.Pt((reach+0.6)*gap, 0.0), style{stroke: t.edge, width: 1.5})
		for i := -reach; i <= reach; i++ {
			p.canvas.line(geom.Pt(float64(i)*gap, -7.0), geom.Pt(float64(i)*gap, 7.0), style{stroke: t.muted, width: 1.5})
		}
		p.canvas.circle(geom.Pt(0.0, 0.0), 4.5, style{fill: t.cell, stroke: t.ink, width: 1.5})
		p.canvas.text(geom.Pt(0.0, 34.0), font{size: 12}, span{"low", t.ink})
		p.canvas.circle(geom.Pt(drift*gap, 0.0), 4.5, style{fill: t.accent})
		p.canvas.text(geom.Pt(drift*gap, 34.0), font{size: 12}, span{"TopLeft()", t.accent})
		p.note = note

		return p
	}

	fixed := line("tolerance 1e-4", geom.Epsilon[float32](), "green is within the tolerance of low; the next float32 is not")
	widened := line("geom.EpsilonAt[float32](10000)", geom.EpsilonAt[float32](base), "green is within 2.4e-3 of low, two floats each side")

	return []*panel{fixed, widened}
}

func tiles(t theme) []*panel {
	area := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0))
	rectangle := geom.RectangleFromMinMax(geom.Pt(2, 2), geom.Pt(8, 8))
	pixels := rectangle.Rectangle()
	corner := rectangle.BottomRight()
	if !rectangle.Contains(corner) || image.Pt(corner.X, corner.Y).In(pixels) {
		panic("diagrams: the corner no longer parts the tiles from the pixels")
	}
	lo, hi := geom.Pt(float64(pixels.Min.X), float64(pixels.Min.Y)), geom.Pt(float64(pixels.Max.X), float64(pixels.Max.Y))
	at := geom.Pt(float64(corner.X), float64(corner.Y))

	closed := paper(t, "tiles.Contains(geom.Pt(8, 8))", area)
	closed.box(geom.Bx(lo, hi), style{fill: t.coolSoft, stroke: t.cool, width: 2})
	for y := lo.Y; y <= hi.Y; y++ {
		for x := lo.X; x <= hi.X; x++ {
			closed.dot(geom.Pt(x, y), t.cool)
		}
	}
	closed.result(at, "(8,8)", 0.5, 0.8)
	closed.note = "seven points a side, the corner among them"

	half := paper(t, "image.Pt(8, 8).In(pixels)", area)
	for y := pixels.Min.Y; y < pixels.Max.Y; y++ {
		for x := pixels.Min.X; x < pixels.Max.X; x++ {
			half.box(geom.BoxFromMin(geom.Pt(float64(x), float64(y)), geom.SzU(1.0)), style{fill: t.leafSoft, stroke: t.leaf, width: 1})
		}
	}
	half.box(geom.BoxFromMin(at, geom.SzU(1.0)), style{stroke: t.accent, width: 2, dashed: true})
	half.result(at.AddXY(0.5, 0.5), "(8,8)", 0.8, 0.8)
	half.note = "six pixels a side, the corner outside"

	return []*panel{closed, half}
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

func drift(t theme) []*panel {
	const (
		post  = "04-fused-multiply-add"
		scale = 0.004
		pitch = 30.0
		bar   = 16.0
	)
	calls := []struct {
		label string
		count int
	}{
		{"math.Sincos from Rotate", 20310},
		{"math.Hypot from Length", 42920},
		{"math.Atan2 from Angle", 11950},
	}
	fills := [][2]string{{t.coolSoft, t.cool}, {t.accentSoft, t.accent}, {t.leafSoft, t.leaf}}

	p := newPanel(t, "math.Sincos, math.Hypot and math.Atan2 against geom")
	widest := 0.0
	for i, call := range calls {
		text := spaced(call.count)
		quoted(post, text)
		y := float64(i) * pitch
		width := float64(call.count) * scale
		widest = max(widest, width)
		p.polygon(geom.BoxFromMin(geom.Pt(0.0, y), geom.Sz(width, bar)).Polygon().Points, style{fill: fills[i][0], stroke: fills[i][1], width: 1.5})
		p.canvas.text(geom.Pt(-10.0, y+bar/2), font{size: 11, anchor: "end"}, span{call.label, t.ink})
		p.canvas.text(geom.Pt(width+8, y+bar/2), font{size: 11, anchor: "start"}, span{text, fills[i][1]})
	}
	p.canvas.cover(geom.Pt(widest+60, 0.0))
	p.note = "calls of a million that give another last bit, on an Apple M3"

	return []*panel{p}
}

func pickup(t theme) []*panel {
	const post = "05-collisions"
	player := geom.Circ(geom.Pt(4.0, 5.0), 2.0)
	coin := geom.Circ(geom.Pt(7.0, 5.0), 1.5)
	apart := player.Center.DistanceTo(coin.Center)
	reach := player.Radius + coin.Radius
	if !player.IntersectsCircle(coin) {
		panic("diagrams: the player no longer reaches the coin")
	}

	p := paper(t, "player.IntersectsCircle(coin)", geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0)))
	p.disc(player, style{fill: t.accentSoft, stroke: t.accent, width: 2})
	p.disc(coin, style{fill: t.coolSoft, stroke: t.cool, width: 2})
	p.line(player.Center, coin.Center, style{stroke: t.ink, width: 1.5})
	p.dot(player.Center, t.ink)
	p.dot(coin.Center, t.ink)
	p.named(player.Center, "player", 0, -2.6)
	p.named(coin.Center, "coin", 0, -2.1)
	p.note = fmt.Sprintf("centers %g apart, radii %g together", apart, reach)
	quoted(post, fmt.Sprintf("%g apart", apart), fmt.Sprintf("add up to %g", reach))

	return []*panel{p}
}

func pushed(t theme) []*panel {
	const (
		post   = "05-collisions"
		frames = 4
	)
	landed := bullet.Translate(step.Multiply(frames))
	contact, ok := landed.CollideBox(wall)
	if !ok || !wall.ContainsCircle(landed) {
		panic("diagrams: the slow bullet no longer lands inside the wall")
	}
	out := landed.Translate(contact.Separation())
	mark := contact.Points.Items[0]

	p := paper(t, "landed.CollideBox(wall)", range45)
	p.note = "four frames on the bullet is inside the wall, and the contact brings it back to the surface"
	p.box(wall, style{fill: t.coolSoft, stroke: t.cool, width: 2})
	p.line(bullet.Center, landed.Center, style{stroke: t.muted, width: 2, dashed: true})
	for frame := range frames {
		p.disc(bullet.Translate(step.Multiply(float64(frame))), style{fill: t.cell, stroke: t.muted, width: 2})
	}
	p.disc(landed, style{fill: t.cell, stroke: t.ink, width: 1.5, dashed: true})
	p.disc(out, style{fill: t.accentSoft, stroke: t.accent, width: 2})
	p.pointer(mark, mark.Add(contact.Normal.Multiply(2.5)), t.leaf)
	p.dot(mark, t.accent)
	p.named(bullet.Center, "start", 0.2, 1.4)
	p.named(landed.Center, "landed", 1.6, 0)
	p.text(out.Center.AddXY(0, 1.6), "end", fmt.Sprintf("mark at %s", brief(mark)), t.accent)
	p.text(mark.Add(contact.Normal.Multiply(0.5)).AddXY(0, -2.2), "end", fmt.Sprintf("Normal, Depth %.1f", contact.Depth), t.leaf)
	quoted(post, fmt.Sprintf("contact.Depth  // %.1f", contact.Depth), brief(mark))

	return []*panel{p}
}

func tunnelling(t theme) []*panel {
	const post = "05-collisions"
	end := bullet.Translate(flight)
	hit, ok := geom.Sweep[float64](bullet, flight, wall)
	if !ok || bullet.IntersectsBox(wall) || end.IntersectsBox(wall) {
		panic("diagrams: the fast bullet no longer tunnels through the wall")
	}
	stopped := bullet.Translate(flight.Multiply(hit.Fraction))

	p := paper(t, "Sweep(bullet, flight, wall)", range45)
	p.note = fmt.Sprintf("IntersectsBox is %t at the start of the frame and %t at its end", bullet.IntersectsBox(wall), end.IntersectsBox(wall))
	p.box(wall, style{fill: t.coolSoft, stroke: t.cool, width: 2})
	p.line(bullet.Center, end.Center, style{stroke: t.muted, width: 2, dashed: true})
	p.disc(bullet, style{fill: t.cell, stroke: t.muted, width: 2})
	p.disc(end, style{fill: t.cell, stroke: t.muted, width: 2})
	p.disc(stopped, style{fill: t.accentSoft, stroke: t.accent, width: 2})
	p.pointer(hit.Point, hit.Point.Add(hit.Normal.Multiply(2.5)), t.leaf)
	p.dot(hit.Point, t.accent)
	p.named(bullet.Center, "start", 0.2, 1.4)
	p.named(end.Center, "end", -0.2, -1.2)
	p.text(stopped.Center.AddXY(0, 1.6), "end", fmt.Sprintf("hit at %s, Fraction %.2f", brief(hit.Point), hit.Fraction), t.accent)
	p.text(hit.Point.Add(hit.Normal.Multiply(1.6)).AddXY(0, -1.0), "end", "Normal", t.leaf)
	quoted(post, brief(hit.Point), fmt.Sprintf("%.2f of the way", hit.Fraction))

	return []*panel{p}
}

func resting(t theme) []*panel {
	const post = "05-collisions"
	floor := geom.Bx(geom.Pt(1.0, 6.0), geom.Pt(9.0, 8.0))
	ball := geom.Circ(geom.Pt(4.0, 4.5), 1.5)
	contact, ok := ball.CollideBox(floor)
	if !ok {
		panic("diagrams: the resting ball is no longer a contact")
	}
	at := contact.Points.Items[0]

	p := paper(t, "ball.CollideBox(floor)", geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0)))
	p.box(floor, style{fill: t.coolSoft, stroke: t.cool, width: 2})
	p.disc(ball, style{fill: t.accentSoft, stroke: t.accent, width: 2})
	p.pointer(at, at.Add(contact.Normal.Multiply(2)), t.leaf)
	p.dot(at, t.accent)
	p.text(at.Add(contact.Normal.Multiply(1)).AddXY(0.4, 0), "start", "Normal", t.leaf)
	p.text(at.AddXY(0, 2.8), "middle", fmt.Sprintf("Depth %g", contact.Depth), t.accent)
	p.note = "a touch: the ball and the floor share one point"
	quoted(post, fmt.Sprintf("depth %g", contact.Depth))

	return []*panel{p}
}

func contacts(t theme) []*panel {
	area := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0))
	floor := geom.Bx(geom.Pt(1.0, 6.0), geom.Pt(9.0, 8.0))
	ball := geom.Circ(geom.Pt(4.0, 5.0), 1.5)
	crate := geom.RectangleFromCenter(geom.Pt(5.0, 5.0), geom.Sz(3.0, 2.5))

	collide := func(caption string, shape geom.Shape[float64], contact geom.Contact[float64], moved geom.Shape[float64]) *panel {
		p := paper(t, caption, area)
		p.box(floor, style{fill: t.coolSoft, stroke: t.cool, width: 2})
		p.area(hull(shape.Support), style{fill: t.accentSoft, stroke: t.accent, width: 2})
		p.area(hull(moved.Support), style{stroke: t.accent, width: 1.5, dashed: true})
		for at := range contact.Points.All() {
			p.pointer(at, at.Add(contact.Normal.Multiply(2)), t.leaf)
			p.dot(at, t.ink)
		}
		p.note = fmt.Sprintf("%d of contact.Points, and the outline it is moved out to", contact.Points.Count)

		return p
	}

	round, _ := ball.CollideBox(floor)
	flat, _ := crate.CollideBox(floor)

	return []*panel{
		collide("ball.CollideBox(floor)", ball, round, ball.Translate(round.Separation())),
		collide("crate.CollideBox(floor)", crate, flat, crate.Translate(flat.Separation())),
	}
}

func apart(t theme) []*panel {
	const post = "05-collisions"
	turret := geom.RegularPolygonWithOrientation(geom.Pt(2.5, 5.0), geom.SzU(1.8), 5, geom.OrientationPointyTop)
	target := geom.Cap(geom.Pt(7.0, 2.0), geom.Pt(8.0, 7.0), 1.0)
	on, at := geom.Nearest[float64](turret, target)
	distance := fmt.Sprintf("%.2f", geom.Distance[float64](turret, target))

	p := paper(t, "Nearest(turret, target)", geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0)))
	p.area(hull(turret.Support), style{fill: t.accentSoft, stroke: t.accent, width: 2})
	p.area(hull(target.Support), style{fill: t.coolSoft, stroke: t.cool, width: 2})
	p.line(on, at, style{stroke: t.leaf, width: 2, dashed: true})
	p.dot(on, t.leaf)
	p.dot(at, t.leaf)
	p.text(on.Lerp(at, 0.5).AddXY(0, -0.7), "middle", distance, t.leaf)
	p.named(geom.Pt(2.5, 8.0), "turret", 0, 0)
	p.named(geom.Pt(8.0, 9.2), "target", 0, 0)
	p.note = "the nearest points of the two, and the Distance between them"
	quoted(post, distance)

	return []*panel{p}
}

func bounce(t theme) []*panel {
	mirror := geom.Rect(geom.Pt(10.0, 5.0), geom.Sz(2.0, 6.0), 0.35)
	ray := geom.Ry(geom.Pt(1.0, 7.0), geom.Vec(3.0, -1.0))
	hit, ok := ray.HitRectangle(mirror)
	if !ok {
		panic("diagrams: the laser no longer hits the mirror")
	}
	bounced := hit.Point.Add(ray.Vector.Reflect(hit.Normal).Resize(4))

	p := paper(t, "ray.HitRectangle(mirror)", geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(15.0, 10.0)))
	p.area(hull(mirror.Support), style{fill: t.coolSoft, stroke: t.cool, width: 2})
	p.pointer(ray.Origin, hit.Point, t.accent)
	p.line(hit.Point, bounced, style{stroke: t.accent, width: 1.5, dashed: true})
	p.pointer(hit.Point, hit.Point.Add(hit.Normal.Multiply(2)), t.leaf)
	p.dot(hit.Point, t.accent)
	p.dot(ray.Origin, t.ink)
	p.named(ray.Origin, "laser", 0, 0.8)
	p.named(geom.Pt(12.0, 8.6), "mirror", 0, 0)
	p.text(hit.Point.Add(hit.Normal.Multiply(2)).AddXY(-0.3, 0.2), "end", "Normal", t.leaf)
	p.text(bounced.AddXY(0, -0.6), "middle", "Reflect", t.accent)
	p.note = "the hit, the normal of the edge that was hit, and the bounce"

	return []*panel{p}
}

func difference(t theme) []*panel {
	const post = "05-collisions"
	area := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(15.0, 10.0))
	enemy := geom.Cap(geom.Pt(2.0, 3.0), geom.Pt(2.0, 6.0), 1.0)
	crate := geom.Rect(geom.Pt(11.0, 4.5), geom.Sz(3.0, 3.0), 0.5)
	motion := geom.Vec(10.0, 1.0)
	hit, ok := geom.Sweep[float64](enemy, motion, crate)
	if !ok {
		panic("diagrams: the enemy no longer sweeps into the crate")
	}
	middle := geom.Pt(2.0, 4.5)
	stopped := enemy.Translate(motion.Multiply(hit.Fraction))

	sweep := paper(t, "Sweep(enemy, motion, crate)", area)
	sweep.area(hull(crate.Support), style{fill: t.coolSoft, stroke: t.cool, width: 2})
	sweep.area(hull(enemy.Translate(motion).Support), style{stroke: t.muted, width: 1.5, dashed: true})
	sweep.area(hull(enemy.Support), style{fill: t.cell, stroke: t.muted, width: 2})
	sweep.area(hull(stopped.Support), style{fill: t.accentSoft, stroke: t.accent, width: 2})
	sweep.pointer(middle, middle.Add(motion), t.muted)
	sweep.dot(hit.Point, t.accent)
	sweep.named(geom.Pt(2.0, 8.0), "enemy", 0, 0)
	sweep.named(geom.Pt(11.0, 1.4), "crate", 0, 0)
	sweep.text(middle.Add(motion.Multiply(hit.Fraction)).AddXY(0, 3.5), "middle", fmt.Sprintf("Fraction %.2f", hit.Fraction), t.accent)
	sweep.note = "what the game asks: where does the enemy first touch the crate?"

	origin := geom.Pt(1.0, 5.0)
	outline := hull(func(direction geom.Vector[float64]) point {
		return origin.Add(crate.Support(direction).Subtract(enemy.Support(direction.Negate())))
	})
	cast, ok := geom.Ry(origin, motion).HitPolygon(geom.Pol(outline))
	if !ok || math.Abs(cast.Fraction-hit.Fraction) > 0.005 {
		panic("diagrams: the ray against the difference no longer agrees with the sweep")
	}

	ray := paper(t, "ray.HitPolygon(difference)", area)
	ray.area(outline, style{fill: t.leafSoft, stroke: t.leaf, width: 2})
	shift := origin.Subtract(middle)
	ray.area(hull(crate.Translate(shift).Support), style{stroke: t.cool, width: 1.5, dashed: true})
	for _, corner := range crate.Polygon().Points {
		ray.area(hull(enemy.Translate(shift.Add(corner.Subtract(middle))).Support), style{stroke: t.muted, width: 1, dashed: true})
	}
	ray.pointer(origin, origin.Add(motion), t.muted)
	ray.ring(origin, t.ink)
	ray.dot(cast.Point, t.accent)
	ray.named(origin, "origin", 0.2, 1.2)
	ray.named(geom.Pt(10.5, 8.2), "crate − enemy", 0, 0)
	ray.text(cast.Point.AddXY(-0.4, -1.0), "end", fmt.Sprintf("Fraction %.2f", cast.Fraction), t.accent)
	ray.note = "how it is answered: the crate grown by the enemy, and the motion as a ray"
	quoted(post, fmt.Sprintf("%.2f of the way", hit.Fraction))

	return []*panel{sweep, ray}
}

func hull(support func(geom.Vector[float64]) point) []point {
	const directions = 720
	points := make([]point, directions)
	for i := range points {
		angle := 2 * math.Pi * float64(i) / directions
		points[i] = support(geom.Vec(math.Cos(angle), math.Sin(angle)))
	}

	return points
}

func brief(at point) string {
	return fmt.Sprintf("(%g,%g)", at.X, at.Y)
}

var (
	range45 = geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(45.0, 10.0))
	wall    = geom.Bx(geom.Pt(20.0, 0.0), geom.Pt(22.0, 10.0))
	bullet  = geom.Circ(geom.Pt(0.0, 3.0), 0.5)
	step    = geom.Vec(5.2, 0.8)
	flight  = step.Multiply(8)
)

func cells(t theme) []*panel {
	pairs := yardIndex().Pairs()
	if len(pairs) != 2 || pairs[0] != (spatial.Pair[int]{A: 1, B: 2}) || pairs[1] != (spatial.Pair[int]{A: 4, B: 5}) {
		panic(fmt.Sprintf("diagrams: the yard's Pairs are %v, not [{1 2} {4 5}]", pairs))
	}
	quoted("06-spatial-hash", "[{1 2} {4 5}]")

	touching := map[int]bool{}
	for _, pair := range pairs {
		touching[pair.A], touching[pair.B] = true, true
	}
	view := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(160.0, 96.0))
	p := newPanel(t, "yard.Pairs()")
	p.cell = yardScale
	for _, c := range lattice(view, yardCell) {
		fill := t.cell
		if reaching(c) > 1 {
			fill = t.shade
		}
		p.box(c, style{fill: fill, stroke: t.edge, width: 1})
	}
	for k, box := range yard {
		s := style{stroke: t.muted, width: 1.5}
		if touching[k+1] {
			s = style{fill: t.accentSoft, stroke: t.accent, width: 2}
		}
		p.box(box, s)
		p.canvas.text(p.scaled(box.Center()), font{size: 11}, span{fmt.Sprint(k + 1), t.ink})
	}
	p.note = "cells that hold two keys are shaded; only keys 1 and 2, 4 and 5 touch"

	return []*panel{p}
}

func reaching(cell geom.Box[float64]) int {
	count := 0
	for _, box := range yard {
		if cell.IntersectsBox(box) {
			count++
		}
	}

	return count
}

func once(t theme) []*panel {
	const key = 2
	query := geom.BoxFromMin(geom.Pt(30.0, 18.0), geom.Sz(24.0, 20.0))
	if keys := yardIndex().QueryBox(query); len(keys) != 1 || keys[0] != key {
		panic(fmt.Sprintf("diagrams: QueryBox(%s) returned %v, not key %d once", query, keys, key))
	}
	quoted("06-spatial-hash", "[2]")

	stored := yard[key-1]
	view := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(160.0, 96.0))
	p := newPanel(t, "yard.QueryBox(query)")
	p.cell = yardScale

	var shared []geom.Box[float64]
	for _, cell := range lattice(view, yardCell) {
		fill := t.cell
		if cell.IntersectsBox(stored) && cell.IntersectsBox(query) {
			fill = t.shade
			overlap, _ := cell.ClipBox(stored)
			overlap, _ = overlap.ClipBox(query)
			shared = append(shared, overlap)
		}
		p.box(cell, style{fill: fill, stroke: t.edge, width: 1})
	}
	if len(shared) != 4 {
		panic(fmt.Sprintf("diagrams: the key shares %d cells with the query, not four", len(shared)))
	}
	for k, other := range yard {
		if k != key-1 {
			p.box(other, style{stroke: t.muted, width: 1.5})
		}
	}
	p.box(stored, style{fill: t.accentSoft, stroke: t.accent, width: 2})
	p.box(shared[0], style{fill: t.accent})
	p.box(query, style{stroke: t.cool, width: 2.5, dashed: true})
	p.note = "key 2 is in four of the cells the query covers, and is reported in the first"

	return []*panel{p}
}

func fastBullet(t theme) []*panel {
	const (
		wall   = 1
		bullet = 2
	)
	block := geom.Bx(geom.Pt(20.0, 0.0), geom.Pt(22.0, 10.0))
	shot := geom.Circ(geom.Pt(0.0, 3.0), 0.5)
	motion := geom.Vec(41.6, 6.4)
	arrived := shot.Translate(motion)
	whole := shot.Bounds().Union(arrived.Bounds())

	lane := spatial.NewHash[int](yardCell)
	lane.Set(wall, block)
	lane.Set(bullet, shot.Bounds())
	if pairs := lane.Pairs(); len(pairs) != 0 {
		panic(fmt.Sprintf("diagrams: the box of the bullet where it is pairs with %v", pairs))
	}
	lane.Set(bullet, whole)
	if pairs := lane.Pairs(); len(pairs) != 1 {
		panic(fmt.Sprintf("diagrams: the box of the whole flight pairs with %v, not the wall", pairs))
	}
	quoted("06-spatial-hash", "[{1 2}]")

	view := geom.Bx(geom.Pt(-1.0, -1.0), geom.Pt(43.0, 11.0))
	p := newPanel(t, "lane.Pairs()")
	p.clip(geom.Bx(p.scaled(view.Min), p.scaled(view.Max)))
	for _, c := range lattice(view, yardCell) {
		p.box(c, style{fill: t.cell, stroke: t.edge, width: 1})
	}
	p.box(whole, style{fill: t.accentSoft, stroke: t.accent, width: 2, dashed: true})
	p.box(block, style{fill: t.coolSoft, stroke: t.cool, width: 2})
	p.line(shot.Center, arrived.Center, style{stroke: t.muted, width: 1.5, dashed: true})
	p.disc(shot, style{fill: t.accent})
	p.disc(arrived, style{fill: t.accent})
	p.box(shot.Bounds(), style{stroke: t.ink, width: 1.5})
	p.text(block.Center().AddXY(0, -3.5), "middle", "wall", t.cool)
	p.text(shot.Center.AddXY(0, 1.6), "middle", "start", t.accent)
	p.text(arrived.Center.AddXY(0, -1.2), "middle", "end", t.accent)
	p.note = "the box of the whole flight pairs with the wall, the box at the start with nothing"

	return []*panel{p}
}

func sight(t theme) []*panel {
	const (
		world = 2000.0
		cell  = 32.0
	)
	random := rand.New(rand.NewPCG(42, 43))
	entities := make([]geom.Box[float64], 1000)
	index := spatial.NewHash[int](cell)
	for i := range entities {
		size := geom.Sz(8+random.Float64()*24, 8+random.Float64()*24)
		min := geom.Pt(random.Float64()*(world-size.Width), random.Float64()*(world-size.Height))
		entities[i] = geom.BoxFromMin(min, size)
		index.Set(i, entities[i])
	}
	segment := geom.Seg(geom.Pt(10.0, 10.0), geom.Pt(1990.0, 1990.0))
	order := slices.Collect(index.QuerySegment(segment))
	for _, key := range order {
		if !segment.IntersectsBox(entities[key]) {
			panic(fmt.Sprintf("diagrams: QuerySegment yielded %d, whose box the segment misses", key))
		}
	}

	view := geom.Box[float64]{}
	shown := -1
	for at := 0.0; at+192 <= world; at += cell {
		window := geom.BoxFromMin(geom.Pt(at-cell, at), geom.Sz(256.0, 192.0))
		count := 0
		for _, key := range order {
			if entities[key].IntersectsBox(window) {
				count++
			}
		}
		if count > shown {
			view, shown = window, count
		}
	}
	p := newPanel(t, "index.QuerySegment(sight)")
	p.cell = yardScale
	p.clip(geom.Bx(p.scaled(view.Min), p.scaled(view.Max)))
	for _, c := range lattice(view, cell) {
		fill := t.cell
		if segment.IntersectsBox(c) {
			fill = t.shade
		}
		p.box(c, style{fill: fill, stroke: t.edge, width: 1})
	}
	for _, box := range entities {
		if box.IntersectsBox(view) {
			p.box(box, style{stroke: t.muted, width: 1.5})
		}
	}
	p.line(segment.Start, segment.End, style{stroke: t.cool, width: 2})
	for n, key := range order {
		if !entities[key].IntersectsBox(view) {
			continue
		}
		p.box(entities[key], style{fill: t.accentSoft, stroke: t.accent, width: 2})
		p.canvas.text(p.scaled(entities[key].Center()), font{size: 11}, span{fmt.Sprint(n + 1), t.ink})
	}
	p.note = fmt.Sprintf("a stretch of the line: %d of the %d keys, numbered in the order they are yielded", shown, len(order))
	quoted("06-spatial-hash", fmt.Sprintf("%d keys", len(order)))

	return []*panel{p}
}

func wrapped(t theme) []*panel {
	const (
		ship = 1
		rock = 2
		cell = 64.0
	)
	world := geom.BoxFromSize(geom.Sz(1600.0, 900.0))
	shipBox := geom.BoxFromMin(geom.Pt(1590.0, 400.0), geom.Sz(20.0, 20.0))
	rockBox := geom.BoxFromMin(geom.Pt(4.0, 410.0), geom.Sz(30.0, 30.0))
	index := spatial.NewWrappedHash[int](cell, world)
	index.Set(ship, shipBox)
	index.Set(rock, rockBox)
	shot := geom.Ry(geom.Pt(1600.0, 415.0), geom.Vec(1.0, 0.0))
	if pairs := index.Pairs(); len(pairs) != 1 {
		panic(fmt.Sprintf("diagrams: WrappedHash.Pairs returned %v, not the ship and the rock", pairs))
	}
	if hit := slices.Sorted(index.QueryRay(shot)); !slices.Equal(hit, []int{ship, rock}) {
		panic(fmt.Sprintf("diagrams: WrappedHash.QueryRay returned %v, not the ship and the rock", hit))
	}

	seam := world.Max.X
	across := func(box geom.Box[float64]) geom.Box[float64] {
		return box.Translate(geom.Vec(seam, 0.0))
	}
	view := geom.Bx(geom.Pt(seam-128, 352.0), geom.Pt(seam+128, 480.0))
	p := newPanel(t, "index.Pairs(), index.QueryRay(shot)")
	p.cell = yardScale
	p.clip(geom.Bx(p.scaled(view.Min), p.scaled(view.Max)))
	for _, c := range lattice(view, cell) {
		p.box(c, style{fill: t.cell, stroke: t.edge, width: 1})
	}
	p.line(geom.Pt(seam, view.Min.Y), geom.Pt(seam, view.Max.Y), style{stroke: t.muted, width: 1.5, dashed: true})
	p.text(geom.Pt(seam-6, view.Min.Y+10), "end", "the right edge", t.muted)
	p.text(geom.Pt(seam+6, view.Min.Y+10), "start", "the left edge", t.muted)
	p.box(shipBox, style{fill: t.accentSoft, stroke: t.accent, width: 2})
	p.box(across(rockBox), style{fill: t.accentSoft, stroke: t.accent, width: 2})
	p.text(shipBox.Center().AddXY(-8, -16), "middle", "ship", t.accent)
	p.text(across(rockBox).Center().AddXY(0, 22), "middle", "rock", t.accent)
	p.pointer(shot.Origin, geom.Pt(view.Max.X-4, shot.Origin.Y), t.cool)
	p.dot(shot.Origin, t.cool)
	p.note = "the two touch across the edge, and the shot meets both"

	return []*panel{p}
}

func walked(t theme) []*panel {
	const post = "07-hex-line-of-sight"
	intruder := hex.Pt(3, 1)
	path := origin.LineTo(intruder)
	cases := []struct {
		caption string
		walls   []hex.Hex
		seen    bool
	}{
		{"seenAlong(guard, intruder, among(hex.Pt(1, 1)))", []hex.Hex{hex.Pt(1, 1)}, false},
		{"seenAlong(guard, intruder, among())", nil, true},
	}

	var panels []*panel
	for _, c := range cases {
		quoted(post, c.caption)
		if slices.ContainsFunc(path[1:len(path)-1], func(h hex.Hex) bool {
			return slices.Contains(c.walls, h)
		}) == c.seen {
			panic(fmt.Sprintf("diagrams: %s no longer answers %t", c.caption, c.seen))
		}

		p := newPanel(t, c.caption)
		p.cell = hexCells.medium
		for _, h := range hex.Pt(1, 1).Range(3) {
			p.hexagon(h, style{fill: t.cell, stroke: t.edge, width: 1})
		}
		for _, h := range c.walls {
			p.hexagon(h, style{fill: t.wall, stroke: t.edge, width: 1})
		}
		for _, h := range path {
			p.hexagon(h, style{fill: "none", stroke: t.cool, width: 2})
		}
		p.hexagon(origin, style{fill: t.accent, stroke: t.edge, width: 1})
		p.hexagon(intruder, style{fill: t.accentSoft, stroke: t.edge, width: 1})
		if c.seen {
			p.line(hexCenter(origin), hexCenter(intruder), style{stroke: t.accent, width: 2})
			p.note = "every hex between the ends is open: seen"
		} else {
			p.line(hexCenter(origin), hexCenter(intruder), style{stroke: t.muted, width: 1.5, dashed: true})
			p.note = "the line crosses the wall: hidden"
		}
		p.canvas.text(p.scaled(hexCenter(origin)), font{size: 11}, span{"a", t.onAccent})
		p.canvas.text(p.scaled(hexCenter(intruder)), font{size: 11}, span{"b", t.ink})
		panels = append(panels, p)
	}

	return panels
}

func sweep(t theme) []*panel {
	const (
		post   = "07-hex-line-of-sight"
		radius = 40
		window = 10
	)
	random := rand.New(rand.NewPCG(9, 10))
	walls := map[hex.Hex]bool{}
	for _, h := range origin.Range(radius) {
		if h != origin && random.IntN(12) == 0 {
			walls[h] = true
		}
	}
	blocked := func(h hex.Hex) bool {
		return walls[h]
	}
	seen := map[hex.Hex]bool{}
	for h := range origin.FieldOfViewSeq(radius, blocked) {
		seen[h] = true
	}

	for h := range origin.SpiralSeq(radius) {
		if origin.HasLineOfSight(h, blocked) != seen[h] {
			panic(fmt.Sprintf("diagrams: the sweep and the line of sight part at %v", h))
		}
	}

	p := newPanel(t, fmt.Sprintf("guard.FieldOfView(%d, blocked)", radius))
	p.cell = hexCells.small
	shown := 0
	for _, h := range origin.Range(window) {
		fill := t.shade
		switch {
		case h == origin:
			fill = t.accent
		case walls[h]:
			fill = t.wall
		case seen[h]:
			fill = t.accentSoft
			shown++
		}
		p.hexagon(h, style{fill: fill, stroke: t.edge, width: 1})
	}
	p.note = fmt.Sprintf("the %d nearest rings: %d of %d hexes seen", window, shown, hex.RangeLen(window)-1)
	quoted(post, spaced(len(seen)), spaced(hex.RangeLen(radius)), fmt.Sprintf("%d of %d", shown, hex.RangeLen(window)-1))

	return []*panel{p}
}

func cone(t theme) []*panel {
	const (
		post   = "07-hex-line-of-sight"
		radius = 6
	)
	notes := map[int]string{
		1: "half a turn either side, 30°: the borders run through hex centers",
		2: "one turn either side: the borders run through hex centers",
	}
	quoted(post, "30°", fmt.Sprintf("guard.Sector(%d, hex.QPlus, 2)", radius))

	var panels []*panel
	for _, turns := range []int{2, 1} {
		p := newPanel(t, fmt.Sprintf("guard.Sector(%d, hex.QPlus, %d)", radius, turns))
		p.cell = hexCells.medium
		p.note = notes[turns]
		for _, h := range origin.Range(radius) {
			p.hexagon(h, style{fill: t.cell, stroke: t.edge, width: 1})
		}
		for _, h := range origin.Sector(radius, hex.QPlus, turns) {
			p.hexagon(h, style{fill: t.accentSoft, stroke: t.edge, width: 1})
		}
		p.hexagon(origin, style{fill: t.accent, stroke: t.edge, width: 1})
		reach := radius * math.Cos(float64(turns%2)*math.Pi/6)
		along := hexCenter(origin.Neighbor(hex.QPlus)).Subtract(hexCenter(origin)).Multiply(reach)
		for _, side := range []float64{-1, 1} {
			border := along.Rotate(side * float64(turns) * math.Pi / 6)
			p.line(hexCenter(origin), hexCenter(origin).Add(border), style{stroke: t.muted, width: 1.2, dashed: true})
		}
		panels = append(panels, p)
	}

	return panels
}

func steps(t theme) []*panel {
	const post = "08-hexagonal-grids"
	starts := []geom.Point[int]{geom.Pt(2, 2), geom.Pt(2, 3)}

	drawn := func(caption string, label func(hex.Hex) geom.Point[int]) *panel {
		p := newPanel(t, caption)
		p.cell = hexCells.large
		var labels []func()
		for row := 1; row <= 3; row++ {
			for column := 0; column <= 4; column++ {
				h := hex.OffsetOddR.From(geom.Pt(column, row))
				at := label(h)
				p.hexagon(h, style{fill: t.cell, stroke: t.edge, width: 1})
				labels = append(labels, func() {
					p.canvas.text(p.scaled(hexCenter(h).AddXY(0, 0.55)), font{size: 10}, span{fmt.Sprintf("%d,%d", at.X, at.Y), t.muted})
				})
			}
		}
		text := make([]string, len(starts))
		for i, start := range starts {
			from := hex.OffsetOddR.From(start)
			to := from.Neighbor(hex.PointyTopNorthEast)
			step := label(to).Subtract(label(from))
			p.hexagon(from, style{fill: t.accentSoft, stroke: t.accent, width: 2})
			labels = append(labels, func() {
				p.pointer(hexCenter(from), hexCenter(to), t.accent)
				p.dot(hexCenter(from), t.accent)
			})
			text[i] = fmt.Sprintf("(%+d,%+d)", step.X, step.Y)
			if step.X == 0 {
				text[i] = fmt.Sprintf("(0,%+d)", step.Y)
			}
			quoted(post, text[i])
		}
		for _, draw := range labels {
			draw()
		}
		p.note = fmt.Sprintf("the step is %s from the upper hex and %s from the lower", text[0], text[1])

		return p
	}

	offset := drawn("northEast(column, row)", hex.OffsetOddR.To)
	axial := drawn("h.Neighbor(hex.QPlus)", hex.Hex.Point)

	return []*panel{offset, axial}
}

func areas(t theme) []*panel {
	const post = "08-hexagonal-grids"
	taken := map[hex.Hex]bool{hex.Pt(1, 1): true}
	for _, h := range origin.Range(1) {
		taken[h] = true
	}

	spiral := newPanel(t, "guard.Spiral(2)")
	spiral.cell = hexCells.medium
	first := 0
	walk := origin.Spiral(2)
	centers := make([]point, len(walk))
	for i, h := range walk {
		centers[i] = hexCenter(h)
		s := style{fill: t.cell, stroke: t.edge, width: 1}
		switch {
		case taken[h]:
			s.fill = t.shade
		case first == 0:
			first = i + 1
			s = style{fill: t.accentSoft, stroke: t.accent, width: 2}
		}
		spiral.hexagon(h, s)
	}
	spiral.path(centers, style{stroke: t.accent, width: 1.5})
	for i, at := range centers {
		spiral.canvas.text(spiral.scaled(at), font{size: 10, halo: true}, span{fmt.Sprint(i + 1), t.ink})
	}
	spiral.note = fmt.Sprintf("the taken hexes shaded: the first free one is hex %d of the walk", first)
	if first != 9 {
		panic("diagrams: the first free hex of the spiral is no longer the ninth")
	}
	quoted(post, "ninth hex", fmt.Sprintf("spawn = h // %v", walk[first-1]))

	within, blast := origin.Range(3), origin.Circle(3.5)
	circle := newPanel(t, "guard.Circle(3.5)")
	circle.cell = hexCells.medium
	for _, h := range origin.Range(4) {
		circle.hexagon(h, style{fill: t.cell, stroke: t.edge, width: 1})
	}
	for _, h := range blast {
		s := style{fill: t.accentSoft, stroke: t.edge, width: 1}
		if origin.DistanceTo(h) > 3 {
			s = style{fill: t.accentSoft, stroke: t.accent, width: 2}
		}
		circle.hexagon(h, s)
	}
	circle.disc(geom.Circ(hexCenter(origin), 3.5*hexCenter(hex.Pt(1, 0)).DistanceTo(hexCenter(origin))), style{stroke: t.ink, width: 1.5, dashed: true})
	for _, h := range []hex.Hex{hex.Pt(2, 2), hex.Pt(4, 0)} {
		circle.canvas.text(circle.scaled(hexCenter(h)), font{size: 10}, span{fmt.Sprintf("%d,%d", h.Q, h.R), t.ink})
	}
	circle.dot(hexCenter(origin), t.accent)
	circle.note = fmt.Sprintf("%d hexes: the %d within three steps and %d more, outlined", len(blast), len(within), len(blast)-len(within))
	quoted(post, fmt.Sprintf("// %d hexes", len(blast)), fmt.Sprintf("// %d hexes", len(within)), "(2,2)", "(4,0)")

	return []*panel{spiral, circle}
}

func picked(t theme) []*panel {
	const (
		post = "08-hexagonal-grids"
		size = 20.0
	)
	mouse := geom.Pt(30.0, 18.0)
	at := hex.FracPt((float64(math.Sqrt(3)*mouse.X)-mouse.Y)/(3*size), 2*mouse.Y/(3*size))
	alone := hex.Pt(int(math.Round(at.Q)), int(math.Round(at.R)))
	rounded := at.Round()
	if alone == rounded {
		panic("diagrams: rounding each coordinate alone no longer names another hex")
	}
	if hexPoint(at).Multiply(size).DistanceTo(mouse) > 1e-9 {
		panic("diagrams: the conversion by hand no longer places the mouse where the layout does")
	}

	drawn := func(caption string, named hex.Hex) *panel {
		p := newPanel(t, caption)
		p.cell = hexCells.large
		for _, h := range rounded.Range(1) {
			s := style{fill: t.cell, stroke: t.edge, width: 1}
			if h == named {
				s = style{fill: t.accentSoft, stroke: t.accent, width: 2}
			}
			p.hexagon(h, s)
			p.canvas.text(p.scaled(hexCenter(h).AddXY(0, 0.55)), font{size: 10}, span{fmt.Sprintf("%d,%d", h.Q, h.R), t.muted})
		}
		away := fmt.Sprintf("%g", math.Round(hexPoint(at).DistanceTo(hexCenter(named))*size*10)/10)
		p.line(hexCenter(named), hexPoint(at), style{stroke: t.accent, width: 1.5, dashed: true})
		p.dot(hexCenter(named), t.accent)
		p.dot(hexPoint(at), t.ink)
		p.note = fmt.Sprintf("the mouse is %s pixels from the center of (%d,%d)", away, named.Q, named.R)
		quoted(post, away)

		return p
	}

	naive := drawn("hex.Pt(int(math.Round(q)), int(math.Round(r)))", alone)
	corners := []hex.FractionalHex{hex.FracPt(-0.5, -0.5), hex.FracPt(0.5, -0.5), hex.FracPt(0.5, 0.5), hex.FracPt(-0.5, 0.5)}
	cell := make([]point, len(corners))
	for i, corner := range corners {
		cell[i] = hexPoint(corner.Add(alone.Float()))
	}
	naive.area(cell, style{stroke: t.ink, width: 1.5, dashed: true})

	return []*panel{naive, drawn("hex.FracPt(q, r).Round()", rounded)}
}

func rows(t theme) []*panel {
	const (
		post    = "08-hexagonal-grids"
		columns = 7
		height  = 5
	)
	last := hex.OffsetOddR.From(geom.Pt(columns-1, height-1))
	level := map[hex.Hex]bool{}
	low, high := 0, 0
	for row := range height {
		for column := range columns {
			h := hex.OffsetOddR.From(geom.Pt(column, row))
			level[h] = true
			low, high = min(low, h.Q), max(high, h.Q)
		}
	}

	drawn := func(caption string, label func(hex.Hex) geom.Point[int], spare bool) *panel {
		p := newPanel(t, caption)
		p.cell = hexCells.medium
		for r := 0; spare && r < height; r++ {
			for q := low; q <= high; q++ {
				if h := hex.Pt(q, r); !level[h] {
					p.hexagon(h, style{fill: t.shade, stroke: t.edge, width: 1})
				}
			}
		}
		for row := range height {
			for column := range columns {
				h := hex.OffsetOddR.From(geom.Pt(column, row))
				s := style{fill: t.cell, stroke: t.edge, width: 1}
				color := t.muted
				if h == last {
					s = style{fill: t.accentSoft, stroke: t.accent, width: 2}
					color = t.ink
				}
				at := label(h)
				p.hexagon(h, s)
				p.canvas.text(p.scaled(hexCenter(h)), font{size: 9}, span{fmt.Sprintf("%d,%d", at.X, at.Y), color})
			}
		}

		return p
	}

	axial := drawn("hex.OffsetOddR.From(geom.Pt(column, row))", hex.Hex.Point, true)
	axial.note = fmt.Sprintf("along the two axes: q from %d to %d, %d columns for %d", low, high, high-low+1, columns)
	offset := drawn("hex.OffsetOddR.To(hex.Pt(q, r))", hex.OffsetOddR.To, false)
	offset.note = fmt.Sprintf("columns and rows: the last tile, (%d,%d), is the hex (%d,%d)", columns-1, height-1, last.Q, last.R)
	quoted(post, fmt.Sprintf("(%d,%d)", last.Q, last.R), fmt.Sprintf("(%d,%d)", columns-1, height-1), fmt.Sprintf("`q` of %d to %d", low, high))

	return []*panel{axial, offset}
}

func turned(t theme) []*panel {
	const post = "08-hexagonal-grids"
	tower := []hex.Hex{hex.Pt(0, 0), hex.Pt(1, 0), hex.Pt(2, 0), hex.Pt(2, -1)}
	site := hex.Pt(4, 2)

	drawn := func(caption string, pivot hex.Hex, change func(hex.Hex) hex.Hex) *panel {
		p := newPanel(t, caption)
		p.cell = hexCells.medium
		for _, h := range pivot.Range(3) {
			p.hexagon(h, style{fill: t.cell, stroke: t.edge, width: 1})
		}
		text := ""
		for _, h := range tower {
			moved := change(h.Add(pivot))
			p.hexagon(moved, style{fill: t.accentSoft, stroke: t.accent, width: 2})
			text += " " + moved.String()
		}
		for _, h := range tower {
			p.hexagon(h.Add(pivot), style{stroke: t.ink, width: 1.5, dashed: true})
		}
		p.dot(hexCenter(pivot), t.ink)
		quoted(post, text[1:])

		return p
	}

	about := drawn("h.Turn(1)", origin, func(h hex.Hex) hex.Hex {
		return h.Turn(1)
	})
	about.note = "a sixth of a turn about the origin"
	placed := drawn("h.Add(site).TurnAround(site, 2)", site, func(h hex.Hex) hex.Hex {
		return h.TurnAround(site, 2)
	})
	placed.note = fmt.Sprintf("two sixths about the site, %v", site)
	mirrored := drawn("h.ReflectQ()", origin, hex.Hex.ReflectQ)
	mirrored.line(hexPoint(hex.FracPt(-3.5, 1.75)), hexPoint(hex.FracPt(3.5, -1.75)), style{stroke: t.muted, width: 1.5, dashed: true})
	mirrored.note = "across the q-axis, dashed"

	return []*panel{about, placed, mirrored}
}

func chunks(t theme) []*panel {
	const (
		post   = "08-hexagonal-grids"
		radius = 8
	)
	fills := [3]string{t.accentSoft, t.coolSoft, t.leafSoft}
	tiled := func(caption string, chunk hex.Hex, beside ...hex.Hex) *panel {
		p := newPanel(t, caption)
		p.cell = hexCells.small
		center := chunk.ChunkCenter(radius)
		for _, h := range append(center.Range(radius), beside...) {
			of := h.Chunk(radius)
			p.hexagon(h, style{fill: fills[geom.FloorMod(of.Q-of.R, len(fills))], stroke: t.edge, width: 1})
		}
		for _, h := range center.Ring(radius) {
			for _, neighbor := range h.Neighbors() {
				if neighbor.Chunk(radius) != chunk {
					p.border(h, neighbor, style{stroke: t.ink, width: 2})
				}
			}
		}

		return p
	}

	fled := hex.Pt(20, 5)
	chunk, local := fled.Chunk(radius), fled.ChunkLocal(radius)
	center := chunk.ChunkCenter(radius)
	holding := tiled(fmt.Sprintf("fled.Chunk(%d)", radius), chunk, center.Ring(radius+1)...)
	holding.line(hexCenter(center), hexCenter(fled), style{stroke: t.accent, width: 2})
	holding.hexagon(center, style{fill: t.cool, stroke: t.edge, width: 1})
	holding.hexagon(fled, style{fill: t.accent, stroke: t.edge, width: 1})
	holding.note = fmt.Sprintf("the chunk %v: the intruder is %v from its center, in slot %d", chunk, local, fled.ChunkIndex(radius))
	quoted(post, chunk.String(), local.String(), fmt.Sprint(fled.ChunkIndex(radius)))

	edge := hex.Pt(radius, 0)
	step := edge.Add(hex.Pt(1, 0))
	landed := step.ChunkLocal(radius)
	wrap := tiled(fmt.Sprintf("step.ChunkLocal(%d)", radius), origin, step)
	wrap.hexagon(step, style{fill: t.cool, stroke: t.edge, width: 1})
	wrap.hexagon(landed, style{fill: t.accent, stroke: t.edge, width: 1})
	wrap.pointer(hexCenter(step), hexCenter(landed), t.ink)
	wrap.note = fmt.Sprintf("one step past %v is read at %v, on the far side", edge, landed)
	quoted(post, edge.String(), landed.String())

	return []*panel{holding, wrap}
}

func square(t theme) []*panel {
	const post = "09-grid-layouts"
	g := grid.NewRect[tile](mapSize(), grid.RectCellScale(squareCells.small))
	p := newPanel(t, "squares.FieldOfView(scout, 6, opaque)")
	p.cell = 1
	visible, path := explored(p, g, 6)
	p.note = fmt.Sprintf("sees %d, a path of %d cells at a cost of %g", visible.Len(), len(path), costOf(g, path))
	quoted(post, fmt.Sprintf("// %d cells", visible.Len()), fmt.Sprintf("// %d cells, at a cost of %g", len(path), costOf(g, path)))

	return []*panel{p}
}

func isoAndHexes(t theme) []*panel {
	const post = "09-grid-layouts"
	layouts := []struct {
		name string
		grid *grid.Grid[tile]
	}{
		{"iso", grid.NewIsometric[tile](mapSize(), grid.IsometricPixelCellScale(squareCells.medium))},
		{"hexes", grid.NewHexPointyTop[tile](mapSize(), grid.HexPointyTopCellScale(hexCells.medium))},
	}

	panels := make([]*panel, 0, len(layouts))
	for _, l := range layouts {
		p := newPanel(t, l.name+".FieldOfView(scout, 6, opaque)")
		p.cell = 1
		visible, path := explored(p, l.grid, 6)
		p.note = fmt.Sprintf("sees %d, a path of %d cells at a cost of %g", visible.Len(), len(path), costOf(l.grid, path))
		quoted(post, fmt.Sprintf("// %d cells", visible.Len()), fmt.Sprintf("// %d cells, at a cost of %g", len(path), costOf(l.grid, path)))
		panels = append(panels, p)
	}

	return panels
}

func picking(t theme) []*panel {
	const post = "09-grid-layouts"
	mouse := geom.Pt(120.0, 60.0)
	iso := grid.NewIsometric[tile](mapSize(), grid.IsometricPixelCellScale(squareCells.medium))
	hexes := grid.NewHexPointyTop[tile](mapSize(), grid.HexPointyTopCellScale(hexCells.medium))

	diamonds := sampled(t, "iso.IndexAt(point)", iso)
	under := iso.CellAt(mouse)
	diamonds.area(under.Polygon().Polygon().Points, style{stroke: t.ink, width: 2})
	diamonds.circle(mouse, 4, style{fill: t.cell, stroke: t.ink, width: 1.5})
	diamonds.note = fmt.Sprintf("the mouse over %v; the corners of the box pick no cell", under.Index())
	quoted(post, fmt.Sprintf("// %v", under.Index()))

	pointy := sampled(t, "hexes.IndexAt(point)", hexes)
	pointy.note = "every point in the hexagon of the cell it picks"

	return []*panel{diamonds, pointy}
}

func drawOrder(t theme) []*panel {
	const post = "09-grid-layouts"
	squares := grid.NewRect[tile](mapSize(), grid.RectCellScale(squareCells.small))
	iso := grid.NewIsometric[tile](mapSize(), grid.IsometricPixelCellScale(squareCells.medium))

	var panels []*panel
	for _, g := range []*grid.Grid[tile]{squares, iso} {
		bounds := g.Bounds()
		viewport := geom.BoxFromMin(bounds.Min, geom.Sz(bounds.Width()/2, bounds.Height()/2))
		p := newPanel(t, "g.DrawOrder(viewport)")
		p.cell = 1
		for cell := range g.All() {
			p.area(cell.Polygon().Polygon().Points, style{fill: t.cell, stroke: t.edge, width: 1})
		}
		drawn := 0
		for cell := range g.DrawOrder(viewport) {
			p.area(cell.Polygon().Polygon().Points, style{fill: t.accentSoft, stroke: t.edge, width: 1})
			if drawn < 4 {
				p.canvas.text(cell.Center(), font{size: 10}, span{strconv.Itoa(drawn), t.ink})
			}
			drawn++
		}
		p.box(viewport, style{stroke: t.accent, width: 1.5, dashed: true})
		p.note = fmt.Sprintf("%d of %d cells in view of the dashed box", drawn, g.Size().Area())
		quoted(post, fmt.Sprintf("%d of %d", drawn, g.Size().Area()))
		panels = append(panels, p)
	}
	panels[0].note = "row by row, " + panels[0].note
	panels[1].note = "by depth, " + panels[1].note

	return panels
}

func explored(p *panel, g *grid.Grid[tile], radius int) (grid.Region, []grid.Index) {
	t := p.theme
	scout, goal := painted(g)
	visible := g.FieldOfView(scout, radius, opaque)
	path := g.Path(scout, goal, walkable, stepCost)
	for cell := range g.All() {
		fill := t.cell
		switch {
		case cell.Value().wall:
			fill = t.wall
		case cell.Value().cost > 1:
			fill = t.leafSoft
		case visible.Contains(cell.Index()):
			fill = t.accentSoft
		case g.Distance(scout, cell.Index()) <= radius:
			fill = t.shade
		}
		p.area(cell.Polygon().Polygon().Points, style{fill: fill, stroke: t.edge, width: 1})
	}
	centers := make([]point, len(path))
	for i, index := range path {
		centers[i] = g.Cell(index).Center()
	}
	p.path(centers, style{stroke: t.accent, width: 2.5})
	size := g.Cell(scout).Size()
	p.body(g.Cell(scout).Center(), min(size.Width, size.Height)*bodySize, t.accent)
	p.body(g.Cell(goal).Center(), min(size.Width, size.Height)*bodySize, t.cool)

	return visible, path
}

func sampled(t theme, caption string, g *grid.Grid[tile]) *panel {
	const spacing = 6.0
	colors := []string{t.accent, t.cool, t.leaf, t.muted}
	p := newPanel(t, caption)
	p.cell = 1
	bounds := g.Bounds()
	for cell := range g.All() {
		p.area(cell.Polygon().Polygon().Points, style{fill: t.cell, stroke: t.edge, width: 1})
	}
	for y := bounds.Min.Y + spacing/2; y < bounds.Max.Y; y += spacing {
		for x := bounds.Min.X + spacing/2; x < bounds.Max.X; x += spacing {
			at := geom.Pt(x, y)
			index := g.IndexAt(at)
			if !g.Contains(index) {
				continue
			}
			p.circle(at, 1.2, style{fill: colors[geom.FloorMod(index.X, 2)+2*geom.FloorMod(index.Y, 2)]})
		}
	}
	p.box(bounds, style{stroke: t.muted, width: 1, dashed: true})

	return p
}

func costOf(g *grid.Grid[tile], path []grid.Index) float64 {
	sum := 0.0
	for i := 1; i < len(path); i++ {
		sum += stepCost(g.Cell(path[i-1]), g.Cell(path[i]))
	}

	return sum
}

func searches(t theme) []*panel {
	const (
		post = "10-grid-pathfinding"
	)
	cell := squareCells.medium
	w := worldOf(seriesMap)
	fewest := w.grid.PathBreadthFirst(w.scout, w.goal, walkable)
	cheapest := w.grid.PathUniformCost(w.scout, w.goal, walkable, stepCost)

	steps := w.backdrop(t, "g.PathBreadthFirst(scout, goal, walkable)", cell)
	steps.path(w.centers(fewest), style{stroke: t.accent, width: 2.5})
	w.actors(steps)
	steps.note = fmt.Sprintf("the fewest steps: %d cells at a cost of %g", len(fewest), w.cost(fewest))

	costs := w.backdrop(t, "g.PathUniformCost(scout, goal, walkable, cost)", cell)
	costs.path(w.centers(cheapest), style{stroke: t.accent, width: 2.5})
	w.actors(costs)
	costs.note = fmt.Sprintf("the cheapest: %d cells at a cost of %g", len(cheapest), w.cost(cheapest))
	quoted(post, fmt.Sprintf("%d cells at a cost of %g", len(fewest), w.cost(fewest)), fmt.Sprintf("%d cells at a cost of %g", len(cheapest), w.cost(cheapest)))

	return []*panel{steps, costs}
}

func cheapSteps(t theme) []*panel {
	const (
		post = "10-grid-pathfinding"
		side = 40
	)
	random := rand.New(rand.NewPCG(11, 12))
	w := world{grid: grid.NewRect[tile](geom.SzU(side), grid.RectCellScale(1)), goal: geom.Pt(side-1, side-1)}
	w.grid.Fill(tile{cost: 1})
	for cell := range w.grid.All() {
		if random.IntN(3) == 0 {
			cell.Set(tile{cost: 0.1})
		}
	}
	guessed := w.grid.Path(w.scout, w.goal, walkable, stepCost)
	cheapest := w.grid.PathUniformCost(w.scout, w.goal, walkable, stepCost)

	p := newPanel(t, "roads.Path(corner, far, walkable, cost)")
	p.cell = squareCells.small
	p.note = fmt.Sprintf("Path at a cost of %.1f; in blue, PathUniformCost at %.1f", w.cost(guessed), w.cost(cheapest))
	for cell := range w.grid.All() {
		fill := t.cell
		if cell.Value().cost < 1 {
			fill = t.edge
		}
		p.box(cell.Bounds(), style{fill: fill})
	}
	p.path(w.centers(cheapest), style{stroke: t.cool, width: 2.5})
	p.path(w.centers(guessed), style{stroke: t.accent, width: 2.5})
	w.actors(p)
	quoted(post, fmt.Sprintf("%.1f", w.cost(guessed)), fmt.Sprintf("%.1f", w.cost(cheapest)))

	return []*panel{p}
}

func flowField(t theme) []*panel {
	cell := squareCells.medium
	w := worldOf(seriesMap)
	flow := w.grid.Field(w.goal, walkable, stepCost)

	steer := w.backdrop(t, "flow.Next(unit)", cell)
	for index := range flow.All() {
		next, ok := flow.Next(index)
		if !ok {
			continue
		}
		at := w.grid.Cell(index).Center()
		along := w.grid.Cell(next).Center().Subtract(at)
		steer.pointer(at.Add(along.Multiply(-0.3)), at.Add(along.Multiply(0.35)), t.accent)
	}
	w.actors(steer)
	steer.note = "in every cell, one step toward the goal"

	return []*panel{steer}
}

func reachable(t theme) []*panel {
	const (
		post   = "10-grid-pathfinding"
		budget = 6
	)
	cell := squareCells.medium
	w := worldOf(seriesMap)
	reach := w.grid.Reachable(w.scout, budget, walkable, stepCost)
	bySteps := w.grid.Reachable(w.scout, budget, walkable, nil)

	turn := w.backdrop(t, fmt.Sprintf("g.Reachable(scout, %d, walkable, cost)", budget), cell)
	for index := range bySteps.All() {
		fill := t.accentSoft
		if !reach.Contains(index) {
			fill = t.shade
		}
		turn.box(w.grid.Cell(index).Bounds(), style{fill: fill, stroke: t.edge, width: 1})
	}
	for _, patch := range w.rough {
		turn.box(patch, style{stroke: t.leaf, width: 1.5})
	}
	for index := range reach.All() {
		if index == w.scout {
			continue
		}
		paid, _ := reach.CostTo(index)
		turn.canvas.text(turn.scaled(w.grid.Cell(index).Center()), font{size: 11}, span{fmt.Sprint(paid), t.ink})
	}
	w.actors(turn)
	turn.note = fmt.Sprintf("%d cells within the budget; shaded, the rest of the %d by steps alone", reach.Len(), bySteps.Len())
	quoted(post, fmt.Sprintf("%d cells for a cost of %d or less", reach.Len(), budget), fmt.Sprintf("%d cells, by steps alone", bySteps.Len()))

	return []*panel{turn}
}

func order(t theme) []*panel {
	w := worldOf(seriesMap)
	seen := w.grid.FieldOfView(w.scout, 6, opaque)

	p := w.floor(t, "seen.All()", squareCells.medium)
	w.fill(p, seen, t.accentSoft)
	w.blocks(p)
	w.actors(p)
	i := 0
	for index := range seen.All() {
		w.number(p, index, i, 11)
		i++
	}
	p.note = "by column, then by row within a column"

	return []*panel{p}
}

func operations(t theme) []*panel {
	const post = "11-regions"
	w := worldOf(seriesMap)
	seen := w.grid.FieldOfView(w.scout, 6, opaque)
	shell := geom.Pt(8, 3)
	blast := w.grid.Range(shell, 3)

	var panels []*panel
	for _, op := range []struct {
		name   string
		result grid.Region
	}{
		{"Intersection", seen.Intersection(blast)},
		{"Union", seen.Union(blast)},
		{"Difference", seen.Difference(blast)},
	} {
		p := w.floor(t, fmt.Sprintf("seen.%s(blast)", op.name), squareCells.small)
		w.fill(p, seen.Union(blast).Difference(op.result), t.shade)
		w.fill(p, op.result, t.accentSoft)
		w.blocks(p)
		p.ring(w.grid.Cell(shell).Center(), t.cool)
		w.actors(p)
		p.note = fmt.Sprintf("%d cells", op.result.Len())
		quoted(post, fmt.Sprintf("// %d cells", op.result.Len()))
		panels = append(panels, p)
	}

	return panels
}

func adjacency(t theme) []*panel {
	const post = "11-regions"
	w := worldOf(seriesMap)
	seen := w.grid.FieldOfView(w.scout, 6, opaque)

	grown := w.grid.Grow(seen, 1)
	grow := w.floor(t, "g.Grow(seen, 1)", squareCells.small)
	w.fill(grow, grown, t.accent)
	w.fill(grow, seen, t.accentSoft)
	w.blocks(grow)
	w.actors(grow)
	grow.note = fmt.Sprintf("%d cells", grown.Len())

	edge := w.grid.Border(seen)
	border := w.floor(t, "g.Border(seen)", squareCells.small)
	w.fill(border, seen, t.accentSoft)
	w.fill(border, edge, t.accent)
	w.blocks(border)
	w.actors(border)
	border.note = fmt.Sprintf("%d cells", edge.Len())

	walls := w.grid.Select(opaque)
	pieces := w.grid.Components(walls)
	parts := w.floor(t, "g.Components(walls)", squareCells.small)
	w.actors(parts)
	for i, piece := range pieces {
		for index := range piece.All() {
			w.number(parts, index, i, 10)
		}
	}
	parts.note = fmt.Sprintf("%d pieces of %d cells", len(pieces), walls.Len())
	quoted(post, fmt.Sprintf("// %d cells", grown.Len()), fmt.Sprintf("// %d cells", edge.Len()),
		fmt.Sprintf("%d pieces", len(pieces)), fmt.Sprintf("%d cells", walls.Len()))

	return []*panel{grow, border, parts}
}

func fog(t theme) []*panel {
	const post = "11-regions"
	w := worldOf(seriesMap)
	seen := w.grid.FieldOfView(w.scout, 6, opaque)
	layer := w.grid.Layer[bool]()
	for index := range seen.All() {
		layer.Cell(index).Set(true)
	}
	revealed := layer.Select(func(cell grid.Cell[bool]) bool {
		return *cell.Value()
	})

	p := w.floor(t, "fog.All()", squareCells.medium)
	w.fill(p, revealed, t.accentSoft)
	w.blocks(p)
	w.actors(p)
	i := 0
	for cell := range layer.All() {
		w.number(p, cell.Index(), i, 10)
		i++
	}
	p.note = fmt.Sprintf("row by row; set, the %d of %d cells seen", revealed.Len(), layer.Size().Area())
	quoted(post, fmt.Sprintf("%d of the %d cells", revealed.Len(), layer.Size().Area()))

	return []*panel{p}
}

func walk(t theme) []*panel {
	const post = "12-curves"
	w := worldOf(seriesMap)
	route := w.route()

	p := w.backdrop(t, "route.Every(0.25)", squareCells.medium)
	p.path(route.Points, style{stroke: t.accent, width: 1.5})
	placed := 0
	for at := range route.Every(0.25) {
		p.circle(p.scaled(at), 2.5, style{fill: t.accent})
		placed++
	}
	w.actors(p)
	p.note = fmt.Sprintf("%d points along a route of length %g", placed, route.Length())
	quoted(post, fmt.Sprintf("// %d points, a quarter of a cell apart", placed), fmt.Sprintf("length %g", route.Length()))

	return []*panel{p}
}

func roundedCorners(t theme) []*panel {
	const post = "12-curves"
	w := worldOf(seriesMap)
	corners := w.route().Simplify(0)

	simple := w.backdrop(t, "route.Simplify(0)", squareCells.small)
	simple.path(corners.Points, style{stroke: t.accent, width: 2.5})
	for _, corner := range corners.Points[1 : len(corners.Points)-1] {
		simple.ring(corner, t.accent)
	}
	w.actors(simple)
	simple.note = fmt.Sprintf("%d points, %d of them corners", len(corners.Points), len(corners.Points)-2)
	quoted(post, fmt.Sprintf("// %d points, length %g", len(corners.Points), corners.Length()))

	wide := rounded(corners, 0.5)
	bent := w.backdrop(t, "rounded(corners, 0.5)", squareCells.small)
	bent.path(corners.Points, style{stroke: t.muted, width: 1.5, dashed: true})
	bent.path(wide.Points, style{stroke: t.accent, width: 2.5})
	w.actors(bent)
	bent.note = fmt.Sprintf("%d points, length %.2f", len(wide.Points), wide.Length())
	quoted(post, fmt.Sprintf("// %d points, length %.2f", len(wide.Points), wide.Length()))

	return []*panel{simple, bent}
}

func clearance(t theme) []*panel {
	const post = "12-curves"
	w := worldOf(seriesMap)
	corners := w.route().Simplify(0)

	turns := w.backdrop(t, "rounded(corners, reach)", squareCells.medium)
	wide, tight := rounded(corners, 0.5), rounded(corners, 0.2)
	wideGap, at := w.clearance(wide)
	tightGap, _ := w.clearance(tight)
	turns.path(wide.Points, style{stroke: t.muted, width: 1.5, dashed: true})
	turns.path(tight.Points, style{stroke: t.accent, width: 2.5})
	turns.ring(at, t.cool)
	w.actors(turns)
	turns.note = fmt.Sprintf("nearest a wall: %.2f from half an edge, %.2f from a fifth", wideGap, tightGap)
	quoted(post, fmt.Sprintf("%.2f", wideGap), fmt.Sprintf("%.2f", tightGap), fmt.Sprintf("%.2f", tight.Length()))

	return []*panel{turns}
}

func handCurve(t theme) []*panel {
	const post = "12-curves"
	w := worldOf(seriesMap)
	blocked := geom.CubBez(w.start(), geom.Pt(6.67, 1.33), geom.Pt(10.67, 1.78), w.end())
	clear := geom.CubBez(w.start(), geom.Pt(9.33, 5.78), geom.Pt(10.67, 3.11), w.end())
	flat := clear.Polyline(0.01)

	p := w.backdrop(t, "first.IntersectionSegment(edge)", squareCells.medium)
	p.path(blocked.Polyline(0.01).Points, style{stroke: t.muted, width: 1.5, dashed: true})
	p.path(flat.Points, style{stroke: t.accent, width: 2.5})
	crossings := 0
	for _, wall := range w.walls {
		for edge := range wall.Edges() {
			for _, crossing := range blocked.IntersectionSegment(edge) {
				p.dot(crossing, t.cool)
				crossings++
			}
		}
	}
	w.actors(p)
	p.note = fmt.Sprintf("the first try crosses walls %d times; the second is %.2f long, %.2f of it on rough ground", crossings, flat.Length(), w.roughLength(flat))
	quoted(post, fmt.Sprintf("%.2f long", flat.Length()), fmt.Sprintf("%.2f units of it", w.roughLength(flat)))

	return []*panel{p}
}

func parameter(t theme) []*panel {
	const post = "12-curves"
	w := worldOf(seriesMap)
	curve := geom.CubBez(w.start(), geom.Pt(9.33, 5.78), geom.Pt(10.67, 3.11), w.end())
	flat := curve.Polyline(0.01)
	coarse := curve.Polyline(0.5)

	halves := w.backdrop(t, "curve.PointAt(0.5)", squareCells.small)
	halves.path(flat.Points, style{stroke: t.muted, width: 1.5})
	byParameter, byLength := curve.PointAt(0.5), flat.PointAt(0.5)
	halves.dot(byParameter, t.accent)
	halves.ring(byLength, t.cool)
	w.actors(halves)
	halves.note = fmt.Sprintf("at %.3f of the length; flat.PointAt(0.5) ringed", flat.NearestFraction(byParameter))
	quoted(post, fmt.Sprint(byParameter), fmt.Sprintf("%.3f of the way along", flat.NearestFraction(byParameter)), fmt.Sprint(byLength))

	edges := w.backdrop(t, "curve.Polyline(0.5)", squareCells.small)
	edges.path(flat.Points, style{stroke: t.muted, width: 1.5})
	edges.path(coarse.Points, style{stroke: t.accent, width: 2.5})
	for _, at := range coarse.Points {
		edges.ring(at, t.accent)
	}
	w.actors(edges)
	edges.note = fmt.Sprintf("%d edges, length %.4f", len(coarse.Points)-1, coarse.Length())
	quoted(post, fmt.Sprintf("| 0.5 | %d | %.4f |", len(coarse.Points)-1, coarse.Length()))

	return []*panel{halves, edges}
}

func rounded(corners geom.Polyline[float64], reach float64) geom.Polyline[float64] {
	points := []point{corners.Points[0]}
	for i := 1; i < len(corners.Points)-1; i++ {
		before := corners.Points[i].Lerp(corners.Points[i-1], reach)
		after := corners.Points[i].Lerp(corners.Points[i+1], reach)
		points = geom.QuadBez(before, corners.Points[i], after).AppendPolyline(points, 0.01)
	}
	points = append(points, corners.Points[len(corners.Points)-1])

	return geom.PolLn(points).Simplify(0)
}

func fan(t theme) []*panel {
	const post = "13-ecs"
	s := newShooter()
	s.fire()

	fired := s.level(t, "spawner.New(Position{4.5, 4.5}, velocity)", squareCells.medium)
	for row := range s.movers.All() {
		p, v := row.Get()
		color := t.accent
		if row.Entity() == s.goal {
			color = t.cool
		}
		fired.pointer(point(*p), point(*p).AddXY(float64(2.2*v.X), float64(2.2*v.Y)), color)
	}
	s.actors(fired)
	fired.note = fmt.Sprintf("%d entities, %d of them with a velocity", s.w.Len(), s.movers.Len())
	quoted(post, fmt.Sprintf("w.Len() // %d", s.w.Len()), fmt.Sprintf("movers.Len() // %d", s.movers.Len()))

	for range 4 {
		if hit := s.tick(); hit != 0 {
			panic(fmt.Sprintf("diagrams: %d bullets hit a wall in the first four ticks of %s", hit, post))
		}
	}
	moved := s.level(t, "for row := range movers.All()", squareCells.medium)
	s.flight(moved)
	s.actors(moved)
	moved.note = "four ticks on: the bullets and the goal moved by one loop"

	return []*panel{fired, moved}
}

func archetypes(t theme) []*panel {
	const post = "13-ecs"
	s := newShooter()
	s.fire()
	for range 4 {
		s.tick()
	}

	all := ecs.NewQuery1[position](s.w)
	count := 0
	for range all.Tables() {
		count++
	}
	quoted(post, fmt.Sprintf("This world has %s", numeral(count)))

	movers := sheets(t, "movers.Tables()")
	movers.sheets(s.sheetsOf(t, entitiesIn(all.Tables()), 3), entitiesOf(entitiesIn(s.movers.Tables())))
	movers.note = fmt.Sprintf("%d entities, in two of the %s tables", s.movers.Len(), numeral(count))

	bullets := sheets(t, "bullets.Tables()")
	bullets.sheets(s.sheetsOf(t, entitiesIn(all.Tables()), 3), entitiesOf(entitiesIn(s.bullets.Tables())))
	bullets.note = fmt.Sprintf("%d entities, in one", s.bullets.Len())
	quoted(post, fmt.Sprintf("bullets.Len() // %d", s.bullets.Len()))

	return []*panel{movers, bullets}
}

func deferred(t theme) []*panel {
	const post = "13-ecs"
	s := newShooter()
	s.fire()
	for range 4 {
		s.tick()
	}

	s.move()
	before := entitiesOf(entitiesIn(s.bullets.Tables()))
	var asked []ecs.Entity
	var during []sheet
	for row := range s.bullets.All() {
		if p, _ := row.Get(); s.blocked(*p) {
			s.w.Delete(row.Entity())
			asked = append(asked, row.Entity())
			during = s.sheetsOf(t, entitiesIn(s.bullets.Tables()), volley)
		}
	}
	queued := sheets(t, "w.Delete(row.Entity())")
	queued.sheets(during, asked)
	queued.note = fmt.Sprintf("in the range: %d asked, %d rows still there", len(asked), len(before))

	after := entitiesOf(entitiesIn(s.bullets.Tables()))
	var shifted []ecs.Entity
	for i, e := range after {
		if before[i] != e {
			shifted = append(shifted, e)
		}
	}
	made := sheets(t, "bullets.Len()")
	made.sheets(s.sheetsOf(t, entitiesIn(s.bullets.Tables()), volley), shifted)
	made.note = fmt.Sprintf("after it: %d rows, %d moved into the gaps", len(after), len(shifted))
	quoted(post, fmt.Sprintf("bullets.Len() // %d", len(after)), fmt.Sprintf("is still %d", len(before)))

	gone := asked[len(asked)-1]
	again := s.spawner.New(*s.w.Get[position](s.scout), velocity{X: 0.8})
	if again == gone || s.w.Contains(gone) {
		panic(fmt.Sprintf("diagrams: the stale handle %v of %s names the entity %v", gone, post, again))
	}
	reused := sheets(t, "spawner.New(…)")
	reused.sheets(s.sheetsOf(t, entitiesIn(s.bullets.Tables()), volley), []ecs.Entity{again})
	reused.note = fmt.Sprintf("%v, in the slot of %v", again, gone)
	quoted(post, fmt.Sprintf("// %v", again), fmt.Sprintf("gone was %v", gone))

	return []*panel{queued, made, reused}
}

func batched(t theme) []*panel {
	const post = "13-ecs"
	s, again := armed()
	tagger := ecs.NewMapper1[explosive](s.w)

	tagger.Add(again)
	one := sheets(t, "explosive.Add(again)")
	one.sheets(s.sheetsOf(t, entitiesIn(s.movers.Tables()), volley), []ecs.Entity{again})
	one.note = "one row moved, to a table made for it"

	tagger.SetBatch(s.bullets.Batch(), explosive{})
	tagged := ecs.NewQuery1[position](s.w).With[explosive]()
	all := sheets(t, "explosive.SetBatch(bullets.Batch(), Explosive{})")
	all.sheets(s.sheetsOf(t, entitiesIn(s.movers.Tables()), volley), entitiesOf(entitiesIn(tagged.Tables())))
	all.note = fmt.Sprintf("%d rows moved together", tagged.Len())
	quoted(post, fmt.Sprintf("movers.Len() // %d", s.movers.Len()), numeral(tagged.Len())+" bullets")

	return []*panel{one, all}
}

func chasers(t theme) []*panel {
	const post = "13-ecs"
	s, again := armed()
	tagger := ecs.NewMapper1[explosive](s.w)
	tagger.Add(again)
	tagger.SetBatch(s.bullets.Batch(), explosive{})

	chasing := entitiesOf(entitiesIn(s.bullets.Tables()))[:3]
	for _, bullet := range chasing {
		s.w.AddPair[chases](bullet, s.goal)
	}
	homing := ecs.NewQuery2[position, velocity](s.w).WithPair[chases](s.goal)
	paired := sheets(t, "homing.Tables()")
	paired.sheets(s.sheetsOf(t, entitiesIn(s.movers.Tables()), volley), entitiesOf(entitiesIn(homing.Tables())))
	paired.note = fmt.Sprintf("%d bullets, in the table of their pair", homing.Len())
	quoted(post, fmt.Sprintf("homing.Len() // %d", homing.Len()))

	s.w.Delete(s.goal)
	if homing.Len() != 0 || s.w.HasPair[chases](chasing[0], s.goal) {
		panic(fmt.Sprintf("diagrams: a bullet of %s chases a goal that ended", post))
	}
	ended := sheets(t, "w.Delete(goal)")
	ended.sheets(s.sheetsOf(t, entitiesIn(s.movers.Tables()), volley), chasing)
	ended.note = fmt.Sprintf("the pair gone with its target: %d bullets in one table", s.bullets.Len())
	quoted(post, fmt.Sprintf("bullets.Len() // %d", s.bullets.Len()))

	return []*panel{paired, ended}
}

func armed() (*shooter, ecs.Entity) {
	s := newShooter()
	s.fire()
	for range 5 {
		s.tick()
	}

	return s, s.spawner.New(*s.w.Get[position](s.scout), velocity{X: 0.8})
}

func numeral(count int) string {
	names := []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}
	if count < 0 || count >= len(names) {
		return fmt.Sprint(count)
	}

	return names[count]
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

func spaced(count int) string {
	text := fmt.Sprint(count)
	if len(text) <= 3 {
		return text
	}

	return spaced(count/1000) + " " + text[len(text)-3:]
}

func lattice(view geom.Box[float64], size float64) []geom.Box[float64] {
	var cells []geom.Box[float64]
	for y := math.Floor(view.Min.Y/size) * size; y < view.Max.Y; y += size {
		for x := math.Floor(view.Min.X/size) * size; x < view.Max.X; x += size {
			cells = append(cells, geom.BoxFromMin(geom.Pt(x, y), geom.SzU(size)))
		}
	}

	return cells
}
