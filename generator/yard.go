package main

import (
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/spatial"
)

const yardCell = 32.0

var yard = []geom.Box[float64]{
	geom.BoxFromMin(geom.Pt(8.0, 8.0), geom.Sz(20.0, 16.0)),
	geom.BoxFromMin(geom.Pt(24.0, 16.0), geom.Sz(20.0, 20.0)),
	geom.BoxFromMin(geom.Pt(60.0, 10.0), geom.Sz(16.0, 14.0)),
	geom.BoxFromMin(geom.Pt(100.0, 12.0), geom.Sz(24.0, 24.0)),
	geom.BoxFromMin(geom.Pt(112.0, 30.0), geom.Sz(20.0, 22.0)),
	geom.BoxFromMin(geom.Pt(20.0, 60.0), geom.Sz(26.0, 20.0)),
}

func yardIndex() *spatial.Hash[int, float64] {
	index := spatial.NewHash[int](yardCell)
	for key, box := range yard {
		index.Set(key+1, box)
	}

	return index
}
