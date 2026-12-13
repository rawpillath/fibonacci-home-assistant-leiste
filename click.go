package main

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }

func (r rect) contains(p point) bool {
	return p.X >= r.L && p.X < r.R && p.Y >= r.T && p.Y < r.B
}

type switchTile struct {
	id, state string
	bounds    rect
}

type switchPress struct {
	tile  switchTile
	start point
}

func (p switchPress) staysInside(at point, slop int32) bool {
	dx, dy := at.X-p.start.X, at.Y-p.start.Y
	return p.tile.id != "" && p.tile.bounds.contains(at) &&
		dx >= -slop && dx <= slop && dy >= -slop && dy <= slop
}

func (p *switchPress) release(painted switchTile, current Entity, at point, slop int32, ready bool) bool {
	down := *p
	*p = switchPress{}
	return ready && down.staysInside(at, slop) && down.tile == painted &&
		current.ID == down.tile.id && current.State == down.tile.state &&
		(current.State == "on" || current.State == "off")
}
