package main

import (
	"fmt"
	"slices"

	"github.com/gravitton/ecs"
	geom "github.com/gravitton/geometry"
)

const (
	sheetRow    = 22.0
	sheetEntity = 56.0
	sheetColumn = 76.0
	sheetGap    = 13.0
	sheetPt     = 11.0
)

func sheets(t theme, caption string) *panel {
	p := newPanel(t, caption)
	p.cell = 1

	return p
}

func (p *panel) sheets(sheets []sheet, returned []ecs.Entity) {
	top := 0.0
	for _, s := range sheets {
		top = p.sheet(top, s, returned) + sheetGap
	}
}

func (p *panel) sheet(top float64, s sheet, returned []ecs.Entity) float64 {
	matched := slices.ContainsFunc(s.entities, func(e ecs.Entity) bool {
		return slices.Contains(returned, e)
	})
	ink := p.theme.muted
	if matched {
		ink = p.theme.ink
	}

	shown := len(s.entities)
	if shown > s.limit {
		shown = s.limit - 1
	}

	x := 0.0
	p.field(geom.Pt(x, top), sheetEntity, "entity", p.theme.cell, p.theme.muted)
	for i, e := range s.entities[:shown] {
		fill := p.theme.cell
		if slices.Contains(returned, e) {
			fill = p.theme.accentSoft
		}
		p.field(geom.Pt(x, top+float64(i+1)*sheetRow), sheetEntity, e.String(), fill, ink)
	}
	x += sheetEntity

	for _, c := range s.columns {
		width := max(sheetColumn, widthOf(c.name, sheetPt)+16)
		p.field(geom.Pt(x, top), width, c.name, c.color, p.theme.ink)
		for i, value := range c.values[:shown] {
			fill := p.theme.shade
			if matched {
				fill = c.color
			}
			p.field(geom.Pt(x, top+float64(i+1)*sheetRow), width, value, fill, ink)
		}
		x += width
	}

	bottom := top + float64(shown+1)*sheetRow
	if shown < len(s.entities) {
		p.field(geom.Pt(0, bottom), x, fmt.Sprintf("… %d more", len(s.entities)-shown), p.theme.cell, p.theme.muted)
		bottom += sheetRow
	}
	if matched {
		p.box(geom.Bx(geom.Pt(0, top), geom.Pt(x, bottom)), style{stroke: p.theme.accent, width: 2.5})
	}

	return bottom
}

func (p *panel) field(at point, width float64, text, fill, color string) {
	p.box(geom.BoxFromMin(at, geom.Sz(width, sheetRow)), style{fill: fill, stroke: p.theme.edge, width: 1})
	if text != "" {
		p.canvas.text(at.AddXY(width/2, sheetRow/2), font{size: sheetPt}, span{text, color})
	}
}

func (s *shooter) sheetsOf(t theme, tables [][]ecs.Entity, limit int) []sheet {
	headings := []heading{
		{"Position", t.sectors[4], pairOf(s.w, position.point)},
		{"Velocity", t.sectors[2], pairOf(s.w, velocity.point)},
		{"Health", t.sectors[3], valueOf[health](s.w)},
		{"Wall", t.sectors[1], tagOf[solid](s.w)},
		{"Goal", t.sectors[5], tagOf[target](s.w)},
		{"Explosive", t.sectors[0], tagOf[explosive](s.w)},
		{"(Chases, goal)", t.sectors[1], s.chasing},
	}

	result := make([]sheet, 0, len(tables))
	for _, entities := range tables {
		var columns []column
		for _, h := range headings {
			if _, ok := h.value(entities[0]); !ok {
				continue
			}

			values := make([]string, len(entities))
			for i, e := range entities {
				values[i], _ = h.value(e)
			}
			columns = append(columns, column{name: h.name, color: h.color, values: values})
		}
		result = append(result, sheet{entities: entities, columns: columns, limit: limit})
	}

	return result
}

func (s *shooter) chasing(e ecs.Entity) (string, bool) {
	return "", s.w.HasPair[chases](e, s.goal)
}

func pairOf[T any](w *ecs.World, pointOf func(T) point) func(ecs.Entity) (string, bool) {
	return func(e ecs.Entity) (string, bool) {
		if !w.Has[T](e) {
			return "", false
		}

		value := pointOf(*w.Get[T](e))

		return fmt.Sprintf("%.3g %.3g", value.X, value.Y), true
	}
}

func valueOf[T any](w *ecs.World) func(ecs.Entity) (string, bool) {
	return func(e ecs.Entity) (string, bool) {
		if !w.Has[T](e) {
			return "", false
		}

		return fmt.Sprint(*w.Get[T](e)), true
	}
}

func tagOf[T any](w *ecs.World) func(ecs.Entity) (string, bool) {
	return func(e ecs.Entity) (string, bool) {
		return "", w.Has[T](e)
	}
}

func entitiesIn[T interface{ Entities() []ecs.Entity }](tables func(func(T) bool)) [][]ecs.Entity {
	var entities [][]ecs.Entity
	for t := range tables {
		entities = append(entities, slices.Clone(t.Entities()))
	}

	return entities
}

func entitiesOf(tables [][]ecs.Entity) []ecs.Entity {
	return slices.Concat(tables...)
}

type sheet struct {
	entities []ecs.Entity
	columns  []column
	limit    int
}

type column struct {
	name   string
	color  string
	values []string
}

type heading struct {
	name  string
	color string
	value func(ecs.Entity) (string, bool)
}
