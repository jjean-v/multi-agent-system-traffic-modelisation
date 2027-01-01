package gui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"project/internal/com"
	"project/internal/graph"
)

const RoundaboutPreviewRadius = 100

func (g *Game) addRoundabout(pos graph.Vec2f) {
	g.askSimu(com.SIMU_AddRoundabout, com.AddRoundaboutParams{Pos: pos})
}

func drawRoundaboutPreview(screen *ebiten.Image, x, y float32) {
	vector.StrokeCircle(screen, x, y, RoundaboutPreviewRadius, 3, carArcPreviewColor, true)
}
