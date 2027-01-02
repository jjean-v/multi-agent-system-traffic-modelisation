package gui

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"project/internal/com"
	"project/internal/graph"
)

func drawNodes(screen *ebiten.Image, nodes map[uint]*graph.Node, colorNode color.Color) {
	for _, n := range nodes {
		drawNode(screen, n, colorNode)
	}
}

func drawArcs(screen *ebiten.Image, arcs map[uint]*graph.Arc, colorArc color.Color) {
	for _, a := range arcs {
		drawArc(screen, a, colorArc)
	}
}

func drawNode(screen *ebiten.Image, n *graph.Node, colorNode color.Color) {
	pos := n.GetPose()
	x, y := pos.GetX(), pos.GetY()
	r := float32(n.GetRadius())
	vector.FillCircle(screen, x, y, r, colorNode, false)
	ebitenutil.DebugPrintAt(screen, fmt.Sprint(n.GetId()), int(x)-3, int(y)-8)
}

func drawArc(screen *ebiten.Image, a *graph.Arc, colorArc color.Color) {
	currentNode := a.GetFrom()
	nextNode := a.GetNextNode()
	posStart := currentNode.GetPose()
	xStart, yStart := posStart.GetX(), posStart.GetY()
	posEnd := nextNode.GetPose()
	xEnd, yEnd := posEnd.GetX(), posEnd.GetY()
	vector.StrokeLine(screen, xStart, yStart, xEnd, yEnd, 3, colorArc, false)

	dir, err := posEnd.Sub(posStart).GetNormalized()
	if err != nil {
		return
	}

	r := float32(nextNode.GetRadius())
	tip := posEnd.Sub(dir.Scale(r))
	base := tip.Sub(dir.Scale(14))
	side := graph.NewVec2f(-dir.GetY(), dir.GetX()).Scale(7)
	left := base.Add(side)
	right := base.Sub(side)

	vector.StrokeLine(screen, tip.GetX(), tip.GetY(), left.GetX(), left.GetY(), 3, colorArc, false)
	vector.StrokeLine(screen, tip.GetX(), tip.GetY(), right.GetX(), right.GetY(), 3, colorArc, false)
	vector.StrokeLine(screen, left.GetX(), left.GetY(), right.GetX(), right.GetY(), 3, colorArc, false)
}

func drawNodePreview(screen *ebiten.Image, carGraphMode bool) {
	mouseX, mouseY := ebiten.CursorPosition()
	if carGraphMode {
		vector.FillCircle(screen, float32(mouseX), float32(mouseY), Radius, carNodePreviewColor, true)
	} else {
		vector.FillCircle(screen, float32(mouseX), float32(mouseY), Radius, pedestrianNodePreviewColor, true)
	}
}

func drawNodeSelected(screen *ebiten.Image, node *graph.Node, color color.Color) {
	pos := node.GetPose()
	x, y := pos.GetX(), pos.GetY()
	r := float32(node.GetRadius())
	vector.StrokeCircle(screen, x, y, r+1, 3, color, true)
}

func drawArcPreview(screen *ebiten.Image, start *graph.Node, color color.Color) {
	pos := start.GetPose()
	x, y := pos.GetX(), pos.GetY()
	drawNodeSelected(screen, start, color)
	mouseX, mouseY := ebiten.CursorPosition()
	vector.StrokeLine(screen, x, y, float32(mouseX), float32(mouseY), 2, color, true)
}

func hoveredNode(screen *ebiten.Image, pos graph.Vec2f, r float32, color color.Color) {
	vector.StrokeCircle(screen, pos.GetX(), pos.GetY(), r+1, 3, color, true)
}

func selectedArc(screen *ebiten.Image, arc *graph.Arc, strokeWidth float32, color color.Color) {
	posArcFrom := arc.GetFrom().GetPose()
	posArcNext := arc.GetNextNode().GetPose()

	xFrom, yFrom := posArcFrom.GetX(), posArcFrom.GetY()
	xNext, yNext := posArcNext.GetX(), posArcNext.GetY()
	vector.StrokeLine(screen, xFrom, yFrom, xNext, yNext, strokeWidth, color, true)
}

func (g *Game) drawConfirm(screen *ebiten.Image) {
	vector.FillRect(screen, ConfirmBoxX, ConfirmBoxY, ConfirmBoxW, ConfirmBoxH, confirmBoxColor, false)
	for i, line := range strings.Split(g.confirmText, "\n") {
		tx := ConfirmBoxX + ConfirmBoxW/2 - len(line)*3
		ty := ConfirmBoxY + 20 + i*16
		ebitenutil.DebugPrintAt(screen, line, tx, ty)
	}
	g.cancelDeleteButton.Draw(screen)
	g.confirmDeleteButton.Draw(screen)
}

func (g *Game) addNode(x, y int) *graph.Node {
	t := com.SIMU_AddNode
	if !g.carGraphMode {
		t = com.SIMU_AddPedestrianNode
	}
	n, _ := g.askSimu(t, com.AddNodeParams{X: x, Y: y, Radius: Radius}).Data.(*graph.Node)
	return n
}

func (g *Game) addArc(from, to uint) {
	t := com.SIMU_AddArc
	if !g.carGraphMode {
		t = com.SIMU_AddPedestrianArc
	}
	g.askSimu(t, com.AddArcParams{InID: from, OutID: to})
}

func (g *Game) deleteInGraph(t com.SimuRequestType, id uint) {
	g.askSimu(t, com.DeleteParams{ID: id, Pedestrian: !g.carGraphMode})
}
