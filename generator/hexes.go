package main

import (
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
	hex "github.com/gravitton/hexagon"
)

var (
	origin    = hex.Pt(0, 0)
	hexLayout = grid.NewHexPointyTopLayout(geom.SzU(1.0), hex.Axial)
)

func (p *panel) hexagon(h hex.Hex, s style) {
	p.area(hexLayout.Polygon(h.Point()).Polygon().Points, s)
}

func (p *panel) border(h, neighbor hex.Hex, s style) {
	corners := hexLayout.Polygon(h.Point()).Polygon().Points
	between := hexCenter(h).Lerp(hexCenter(neighbor), 0.5)
	a, b := corners[len(corners)-1], corners[0]
	for i := 1; i < len(corners); i++ {
		if corners[i-1].Lerp(corners[i], 0.5).DistanceSquaredTo(between) < a.Lerp(b, 0.5).DistanceSquaredTo(between) {
			a, b = corners[i-1], corners[i]
		}
	}
	p.line(a, b, s)
}

func hexCenter(h hex.Hex) point {
	return hexLayout.Center(h.Point())
}

func hexPoint(h hex.FractionalHex) point {
	q, r := hexCenter(hex.Pt(1, 0)), hexCenter(hex.Pt(0, 1))

	return geom.Pt(float64(h.Q*q.X)+float64(h.R*r.X), float64(h.Q*q.Y)+float64(h.R*r.Y))
}
