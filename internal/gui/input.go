package gui

import (
	"project/internal/graph"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *Game) HandleEditInput() {
	if g.creativeMode != true {
		return
	}
	if g.deleteMode {
		g.HandleDeleteInput()
		return
	}
	if g.createArc {
		g.HandleArcInput()
	} else if g.tool != toolNone {

	} else {
		g.HandleNodeInput()
	}

}

func (g *Game) HandleDeleteInput() {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButton(ebiten.MouseButtonLeft)) {
		mouseX, mouseY := ebiten.CursorPosition()
		var node *graph.Node
		var arc *graph.Arc
		if g.carGraphMode {
			node = g.carGraph.IsThereNode(float32(mouseX), float32(mouseY), 10)
			arc = g.carGraph.IsThereArc(float32(mouseX), float32(mouseY), ThresholdArc)
		} else {
			node = g.pedestrianGraph.IsThereNode(float32(mouseX), float32(mouseY), 10)
			arc = g.pedestrianGraph.IsThereArc(float32(mouseX), float32(mouseY), ThresholdArc)
		}
		if arc != nil {
			if g.arcSelected == nil {
				g.arcSelected = arc
				g.nodeSelected = nil
			} else {
				g.arcSelected = nil
			}
		}
		if node != nil {
			if g.nodeSelected == nil {
				g.nodeSelected = node
				g.arcSelected = nil // doit mettre à nil pour éviter, quand clique sur node de selectionner un arc avec
			} else {
				g.nodeSelected = nil
			}
		}
	} else if inpututil.IsKeyJustPressed(ebiten.KeyDelete) {
		if g.carGraphMode {
			if g.nodeSelected != nil {
				g.carGraph.DeleteNode(g.nodeSelected.GetId())
				g.nodeSelected = nil
			} else if g.arcSelected != nil {
				g.carGraph.DeleteArc(g.arcSelected.GetId())
				g.arcSelected = nil
			}
		} else {
			if g.nodeSelected != nil {
				g.pedestrianGraph.DeleteNode(g.nodeSelected.GetId())
				g.nodeSelected = nil
			} else if g.arcSelected != nil {
				g.pedestrianGraph.DeleteArc(g.arcSelected.GetId())
				g.arcSelected = nil
			}
		}
	}
}

func (g *Game) HandleArcInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.nodeStart = nil
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButton(ebiten.MouseButtonLeft)) {
		mouseX, mouseY := ebiten.CursorPosition()
		var node *graph.Node
		if g.carGraphMode {
			node = g.carGraph.IsThereNode(float32(mouseX), float32(mouseY), 0)
		} else {
			node = g.pedestrianGraph.IsThereNode(float32(mouseX), float32(mouseY), 0)
		}
		if node == nil {
			return
		} else if g.nodeStart == nil {
			g.nodeStart = node
		} else if node == g.nodeStart {
			g.nodeStart = nil //deselectionne quand on reclique dessus
		} else {
			if g.carGraphMode {
				g.carGraph.AddConnection(g.nodeStart.GetId(), node.GetId())
			} else {
				g.pedestrianGraph.AddConnection(g.nodeStart.GetId(), node.GetId())
			}
			g.nodeStart = nil
		}
	}
}

func (g *Game) HandleNodeInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.nodeSelected = nil
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButton(ebiten.MouseButtonLeft)) {
		mouseX, mouseY := ebiten.CursorPosition()

		carNode := g.carGraph.IsThereNode(float32(mouseX), float32(mouseY), 20)

		pedestrianNode := g.pedestrianGraph.IsThereNode(float32(mouseX), float32(mouseY), 20)
		if g.carGraphMode {
			if carNode != nil {
				g.nodeSelected = carNode
			} else if pedestrianNode == nil {
				g.carGraph.CreateNode(mouseX, mouseY, Radius)
			}
		} else {
			if pedestrianNode != nil {
				g.nodeSelected = pedestrianNode
			} else if carNode == nil {
				g.pedestrianGraph.CreateNode(mouseX, mouseY, Radius)
			}
		}
	}
}

func (g *Game) handleToolInput() {
	x, y := ebiten.CursorPosition()
	pos := graph.NewVec2f(float32(x), float32(y))

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		g.removeObjectAt(pos)
		return
	}
	if g.tool == toolRoadOneWay || g.tool == toolRoadTwoWay {
		g.handleRoadInput()
		return
	}
	if g.tool == toolWall {
		g.handleWallInput(pos)
		return
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	switch g.tool {
	case toolRoundabout:
		g.addRoundabout(pos)
	case toolStop, toolYield, toolLight:
		g.addRoadSign(pos)
	}
}
