package main

import (
	"math"

	"github.com/gravitton/ecs"
	geom "github.com/gravitton/geometry"
)

const volley = 11

type position point

func (p position) point() point {
	return point(p)
}

type velocity point

func (v velocity) point() point {
	return point(v)
}

type health int

type solid struct{}

type target struct{}

type explosive struct{}

type chases struct{}

type shooter struct {
	w       *ecs.World
	scout   ecs.Entity
	goal    ecs.Entity
	spawner *ecs.Mapper2[position, velocity]
	movers  *ecs.Query2[position, velocity]
	bullets *ecs.Query2[position, velocity]
	walls   *ecs.Query1[position]
	fired   []ecs.Entity
	trails  map[ecs.Entity][]point
}

func newShooter() *shooter {
	w := ecs.NewWorld()
	s := &shooter{w: w, trails: map[ecs.Entity][]point{}}

	walls := ecs.NewMapper2[position, solid](w)
	for y, row := range seriesMap {
		for x, r := range row {
			at := position{X: float64(x) + 0.5, Y: float64(y) + 0.5}
			switch r {
			case '#':
				walls.New(at, solid{})
			case 'S':
				s.scout = ecs.NewMapper2[position, health](w).New(at, 3)
			case 'G':
				s.goal = ecs.NewMapper3[position, velocity, target](w).New(at, velocity{Y: 0.4}, target{})
				s.trails[s.goal] = []point{point(at)}
			}
		}
	}

	s.spawner = ecs.NewMapper2[position, velocity](w)
	s.movers = ecs.NewQuery2[position, velocity](w)
	s.bullets = ecs.NewQuery2[position, velocity](w).Without[target]()
	s.walls = ecs.NewQuery1[position](w).With[solid]()

	return s
}

func (s *shooter) fire() {
	from := *s.w.Get[position](s.scout)
	for i := range volley {
		bullet := s.spawner.New(from, velocity{X: 0.8, Y: 0.15 * float64(i-volley/2)})
		s.fired = append(s.fired, bullet)
		s.trails[bullet] = []point{point(from)}
	}
}

func (s *shooter) move() {
	for row := range s.movers.All() {
		p, v := row.Get()
		p.X += v.X
		p.Y += v.Y
		s.trails[row.Entity()] = append(s.trails[row.Entity()], point(*p))
	}
}

func (s *shooter) blocked(at position) bool {
	size := mapSize()
	if at.X <= 0 || at.Y <= 0 || at.X >= float64(size.Width) || at.Y >= float64(size.Height) {
		return true
	}

	for wall := range s.walls.All() {
		if center := wall.Get(); math.Abs(at.X-center.X) <= 0.5 && math.Abs(at.Y-center.Y) <= 0.5 {
			return true
		}
	}

	return false
}

func (s *shooter) tick() int {
	s.move()
	hit := 0
	for row := range s.bullets.All() {
		if p, _ := row.Get(); s.blocked(*p) {
			s.w.Delete(row.Entity())
			hit++
		}
	}

	return hit
}

func (s *shooter) level(t theme, caption string, cell float64) *panel {
	p := newPanel(t, caption)
	p.cell = cell
	for y, row := range seriesMap {
		for x, r := range row {
			fill := t.cell
			switch r {
			case '#':
				fill = t.wall
			case '~':
				fill = t.leafSoft
			}
			p.box(geom.BoxFromMin(geom.Pt(float64(x), float64(y)), geom.SzU(1.0)), style{fill: fill, stroke: t.edge, width: 1})
		}
	}

	return p
}

func (s *shooter) flight(p *panel) {
	for _, e := range s.fired {
		trail := s.trails[e]
		p.path(trail, style{stroke: p.theme.accent, width: 1.5})
		end := trail[len(trail)-1]
		if s.w.Contains(e) {
			p.dot(end, p.theme.accent)

			continue
		}
		p.ring(end, p.theme.accent)
	}
}

func (s *shooter) actors(p *panel) {
	p.path(s.trails[s.goal], style{stroke: p.theme.cool, width: 1.5})
	p.body(point(*s.w.Get[position](s.scout)), bodySize, p.theme.accent)
	if s.w.Contains(s.goal) {
		p.body(point(*s.w.Get[position](s.goal)), bodySize, p.theme.cool)
	}
}
