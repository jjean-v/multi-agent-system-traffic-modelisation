package gui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"project/internal/com"
	"project/internal/graph"
	"project/internal/obj"
)

var wallColor = color.RGBA{80, 80, 80, 255}

func (g *Game) handleWallInput(pos graph.Vec2f) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.wallStart = &pos
	}
	if g.wallStart == nil || !inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		return
	}
	left, top, w, h := rectBetween(*g.wallStart, pos)
	if w > 5 && h > 5 {
		g.askSimu(com.SIMU_AddWall, com.AddWallParams{
			Pos: graph.NewVec2f(left+w/2, top+h/2), Width: w, Height: h,
		})
	}
	g.wallStart = nil
}

func rectBetween(a, b graph.Vec2f) (left, top, w, h float32) {
	left, top = min(a.GetX(), b.GetX()), min(a.GetY(), b.GetY())
	w = max(a.GetX(), b.GetX()) - left
	h = max(a.GetY(), b.GetY()) - top
	return
}

func drawWall(screen *ebiten.Image, wall *obj.Wall) {
	w, h := wall.GetWidth(), wall.GetHeight()
	pos := wall.GetPos()
	x, y := pos.GetX()-w/2, pos.GetY()-h/2
	vector.FillRect(screen, x, y, w, h, wallColor, true)
}

func (g *Game) drawWallPreview(screen *ebiten.Image, x, y float32) {
	if g.wallStart == nil {
		return
	}
	left, top, w, h := rectBetween(*g.wallStart, graph.NewVec2f(x, y))
	vector.StrokeRect(screen, left, top, w, h, 2, wallColor, true)
}
