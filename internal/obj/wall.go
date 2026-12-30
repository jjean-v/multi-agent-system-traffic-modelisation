package obj

import "project/internal/graph"

// Wall représente un mur invisible (centré sur pos).
type Wall struct {
	BaseObject
	width  float32
	height float32
}

func NewWall(id int, pos graph.Vec2f, width, height float32) *Wall {
	return &Wall{
		BaseObject: NewBaseObject(id, pos, "Wall"),
		width:      width,
		height:     height,
	}
}

func (w *Wall) GetWidth() float32 {
	return w.width
}

func (w *Wall) GetHeight() float32 {
	return w.height
}

func (w *Wall) Contains(pos graph.Vec2f) bool {
	halfW := w.width / 2
	halfH := w.height / 2

	minX := w.pos.GetX() - halfW
	maxX := w.pos.GetX() + halfW
	minY := w.pos.GetY() - halfH
	maxY := w.pos.GetY() + halfH

	return pos.GetX() >= minX && pos.GetX() <= maxX && pos.GetY() >= minY && pos.GetY() <= maxY
}
