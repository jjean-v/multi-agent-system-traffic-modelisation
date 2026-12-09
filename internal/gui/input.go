package gui

import (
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
	} else {
		g.HandleNodeInput()
	}

}

func (g *Game) HandleDeleteInput() {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButton(ebiten.MouseButtonLeft)) {
		mouseX, mouseY := ebiten.CursorPosition()
		node := g.graph.IsThereNode(float32(mouseX), float32(mouseY), 10)
		arc := g.graph.IsThereArc(float32(mouseX), float32(mouseY), 10)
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
		if g.nodeSelected != nil {
			g.graph.DeleteNode(g.nodeSelected.GetId())
			g.nodeSelected = nil
		} else if g.arcSelected != nil {
			g.graph.DeleteArc(g.arcSelected.GetId())
			g.arcSelected = nil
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
		node := g.graph.IsThereNode(float32(mouseX), float32(mouseY), 0)

		if node == nil {
			return
		} else if g.nodeStart == nil {
			g.nodeStart = node
		} else if node == g.nodeStart {
			g.nodeStart = nil //deselectionne quand on reclique dessus
		} else {
			g.graph.AddConnection(g.nodeStart.GetId(), node.GetId())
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
		node := g.graph.IsThereNode(float32(mouseX), float32(mouseY), 20)
		if node != nil {
			g.nodeSelected = node
		} else {
			g.nodeSelected = nil
			g.graph.CreateNode(mouseX, mouseY, 20)
		}
	}
}
