package gui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"project/internal/com"
	"project/internal/graph"
)

const (
	LabelRoundaboutOn       = "Roundabout : ON"
	LabelRoundaboutOff      = "Roundabout : OFF"
	ButtonRoundaboutX       = ButtonX + 6*StepBetweenButtons
	RoundaboutPreviewRadius = 150
)

func (g *Game) setRoundaboutMode(state bool) {
	g.placingRoundabout = state
	g.nodeSelected = nil
	g.nodeStart = nil
	g.arcSelected = nil
	if state {
		g.roundaboutButton.SetLabel(LabelRoundaboutOn)
		if g.deleteMode {
			g.setDeleteMode()
		}
		if !g.carGraphMode {
			g.setGraphMode()
		}
	} else {
		g.roundaboutButton.SetLabel(LabelRoundaboutOff)
	}
}

func (g *Game) handleRoundaboutInput() {
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	x, y := ebiten.CursorPosition()
	g.askSimu(com.SIMU_AddRoundabout, com.AddRoundaboutParams{
		Pos: graph.NewVec2f(float32(x), float32(y)),
	})
}

func (g *Game) drawRoundaboutPreview(screen *ebiten.Image) {
	x, y := ebiten.CursorPosition()
	vector.StrokeCircle(screen, float32(x), float32(y), RoundaboutPreviewRadius, 3, carArcPreviewColor, true)
}
