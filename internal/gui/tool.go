package gui

import (
	"github.com/hajimehoshi/ebiten/v2"

	"project/internal/com"
	"project/internal/graph"
	"project/internal/obj"
)

type tool int

const (
	toolNone tool = iota
	toolRoundabout
	toolWall
	toolStop
	toolYield
	toolLight
	toolRoadOneWay
	toolRoadTwoWay
	toolCrosswalk
	toolCount
)

var toolLabels = [toolCount]string{"Tool : none", "Roundabout", "Wall", "Stop", "Yield", "Traffic Light", "Road One Way", "Road Two Way", "Crosswalk"}

const ButtonToolX = ButtonX + 6*StepBetweenButtons

func (g *Game) setTool(t tool) {
	if t != toolNone {
		if g.deleteMode {
			g.setDeleteMode()
		}
		if !g.carGraphMode {
			g.setGraphMode()
		}
	}
	g.tool = t
	g.wallStart = nil
	g.nodeSelected = nil
	g.nodeStart = nil
	g.arcSelected = nil
	g.toolButton.SetLabel(toolLabels[t])
}

func (g *Game) removeObjectAt(pos graph.Vec2f) {
	for _, object := range g.getObjects() {
		hit := false
		switch o := object.(type) {
		case *obj.Wall:
			hit = o.Contains(pos)
		case *obj.RoadSign:
			hit = o.GetPos().GetDistanceWith(pos) <= SignRadius
		case *obj.Roundabout:
			hit = o.GetPos().GetDistanceWith(pos) <= Radius
		}
		if hit {
			g.askSimu(com.SIMU_RemoveObject, com.RemoveObjectParams{ID: object.GetId()})
			return
		}
	}
}

func (g *Game) drawObjects(screen *ebiten.Image) {
	for _, object := range g.getObjects() {
		switch o := object.(type) {
		case *obj.Wall:
			drawWall(screen, o)
		case *obj.RoadSign:
			drawRoadSign(screen, o)
		}
	}
}

func (g *Game) drawToolPreview(screen *ebiten.Image) {
	mx, my := ebiten.CursorPosition()
	x, y := float32(mx), float32(my)
	switch g.tool {
	case toolRoundabout:
		drawRoundaboutPreview(screen, x, y)
	case toolWall:
		g.drawWallPreview(screen, x, y)
	case toolStop, toolYield, toolLight, toolCrosswalk:
		drawRoadSignPreview(screen, x, y)
	}
}
