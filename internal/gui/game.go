package gui

import (
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"project/internal/agt"
	"project/internal/graph"
)

const (
	ScreenW             = 1280
	ScreenH             = 720
	LabelCreativeOn     = "Creative Mode : ON"
	LabelCreativeOff    = "Creative Mode : OFF"
	LabelCreateNode     = "Create Node Mode"
	LabelCreateArc      = "Create Arc Mode"
	LabelDeleteOn       = "Delete Mode : ON"
	LabelDeleteOff      = "Delete Mode : OFF"
	LabelDeleteGraph    = "Delete Graph"
	LabelConfirmBox     = "Do you want to delete the graph ?"
	LabelConfirmDelete  = "Confirm"
	LabelCancelDelete   = "Cancel"
	ThresholdArc        = 10
	Radius              = 20
	SpaceBetweenButtons = 40
	ButtonX             = 10
	ButtonCreativeY     = 10
	ButtonDeleteY       = ButtonCreativeY + SpaceBetweenButtons
	ButtonCreateY       = ButtonDeleteY + SpaceBetweenButtons
	ButtonDeleteGraphY  = ButtonCreateY
	ButtonW             = 200
	ButtonH             = 30
	NbSettingsButton    = 3
	SettingsMargins     = 5
	SettingsX           = ButtonX - SettingsMargins
	SettingsY           = ButtonCreativeY - SettingsMargins
	SettingsW           = ButtonW + 2*SettingsMargins
	ConfirmBoxW         = 320
	ConfirmBoxH         = 130
	ConfirmBoxX         = (ScreenW - ConfirmBoxW) / 2
	ConfirmBoxY         = (ScreenH - ConfirmBoxH) / 2
	ButtonConfirmW      = 120
	ButtonConfirmH      = 30
	ButtonConfirmY      = ConfirmBoxY + ConfirmBoxH - ButtonConfirmH - 15
	ButtonConfirmYesX   = ConfirmBoxX + 25
	ButtonConfirmNoX    = ConfirmBoxX + ConfirmBoxW - ButtonConfirmW - 25
)

var (
	buttonColor       = color.RGBA{70, 70, 70, 255}    //gris foncé
	buttonColorHover  = color.RGBA{100, 100, 100, 255} //gris clair
	backgroundColor   = color.RGBA{40, 40, 40, 255}    //gris anthracite
	nodeColor         = color.RGBA{70, 130, 220, 255}  //bleu
	nodePreviewColor  = color.RGBA{90, 150, 250, 75}   //bleu clair transparent
	nodeSelectedColor = color.RGBA{120, 170, 255, 150} //bleu clair
	arcColor          = color.RGBA{255, 100, 100, 255} //rouge
	arcPreviewColor   = color.RGBA{200, 130, 130, 255} //rouge pale
	hoveredNodeColor  = color.RGBA{200, 80, 200, 150}  //violet
	confirmBoxColor   = color.RGBA{55, 55, 55, 255}
)

type carSprite struct {
	car *agt.Car
	img *ebiten.Image
}

type pedestrianSprite struct {
	pedestrian *agt.Pedestrian
	img        *ebiten.Image
}

type Game struct {
	graph                 *graph.Graph
	cars                  []carSprite
	carImgs               []*ebiten.Image
	pedestrians           []pedestrianSprite
	pedestrianImgs        []*ebiten.Image
	creativeButton        *Button
	createNodeorArcButton *Button
	deleteButton          *Button
	deleteGraphButton     *Button
	confirmDeleteButton   *Button
	cancelDeleteButton    *Button
	deleteGraph           bool
	creativeMode          bool
	createArc             bool
	deleteMode            bool
	nodeStart             *graph.Node
	nodeSelected          *graph.Node
	arcSelected           *graph.Arc
}

func NewGame(gr *graph.Graph, cars []*agt.Car, pedestrians []*agt.Pedestrian) *Game {
	g := &Game{graph: gr, carImgs: loadCarImages(), pedestrianImgs: loadPedestrianImages()}
	for _, car := range cars {
		g.AddCar(car)
	}
	for _, pedestrian := range pedestrians {
		g.AddPedestrian(pedestrian)
	}
	g.creativeButton = NewButton(ButtonX, ButtonCreativeY, ButtonW, ButtonH, LabelCreativeOff, func() { g.setCreativeMode() }, buttonColor, buttonColorHover)
	g.createNodeorArcButton = NewButton(ButtonX, ButtonCreateY, ButtonW, ButtonH, LabelCreateNode, func() { g.setCreateMode() }, buttonColor, buttonColorHover)
	g.deleteButton = NewButton(ButtonX, ButtonDeleteY, ButtonW, ButtonH, LabelDeleteOff, func() { g.setDeleteMode() }, buttonColor, buttonColorHover)
	g.deleteGraphButton = NewButton(ButtonX, ButtonDeleteGraphY, ButtonW, ButtonH, LabelDeleteGraph, func() { g.deleteGraph = true }, buttonColor, buttonColorHover)
	g.confirmDeleteButton = NewButton(ButtonConfirmYesX, ButtonConfirmY, ButtonConfirmW, ButtonConfirmH, LabelConfirmDelete, func() {
		g.graph.DeleteGraph()
		g.deleteGraph = false
	}, buttonColor, buttonColorHover)
	g.cancelDeleteButton = NewButton(ButtonConfirmNoX, ButtonConfirmY, ButtonConfirmW, ButtonConfirmH, LabelCancelDelete, func() { g.deleteGraph = false }, buttonColor, buttonColorHover)
	return g
}

func (g *Game) AddCar(c *agt.Car) {
	img := g.carImgs[rand.IntN(len(g.carImgs))] // permet d'avoir une couleur au hasard
	g.cars = append(g.cars, carSprite{car: c, img: img})
}

func (g *Game) AddPedestrian(p *agt.Pedestrian) {
	img := g.pedestrianImgs[rand.IntN(len(g.pedestrianImgs))]
	g.pedestrians = append(g.pedestrians, pedestrianSprite{pedestrian: p, img: img})
}

func (g *Game) setCreativeMode() {
	g.nodeSelected = nil
	g.nodeStart = nil
	g.arcSelected = nil
	g.creativeMode = !g.creativeMode
	if g.creativeMode {
		g.creativeButton.SetLabel(LabelCreativeOn)
	} else {
		g.creativeButton.SetLabel(LabelCreativeOff)
	}
}

func (g *Game) setCreateMode() {
	g.nodeSelected = nil
	g.nodeStart = nil
	g.arcSelected = nil
	g.createArc = !g.createArc
	if g.createArc {
		g.createNodeorArcButton.SetLabel(LabelCreateArc)
	} else {
		g.createNodeorArcButton.SetLabel(LabelCreateNode)
	}
}

func (g *Game) setDeleteMode() {
	g.nodeSelected = nil
	g.arcSelected = nil
	g.deleteMode = !g.deleteMode
	if g.deleteMode {
		g.deleteButton.SetLabel(LabelDeleteOn)
	} else {
		g.deleteButton.SetLabel(LabelDeleteOff)
	}
}

func settingsHeight(nbButtons int) int {
	return (nbButtons-1)*SpaceBetweenButtons + ButtonH + 2*SettingsMargins
}

func (g *Game) isSettingsHovered() bool {
	nb := 1
	if g.creativeMode {
		nb = NbSettingsButton
	}
	mouseX, mouseY := ebiten.CursorPosition()
	settingsHovered := mouseX >= SettingsX && mouseX <= SettingsX+SettingsW && mouseY >= SettingsY && mouseY <= SettingsY+settingsHeight(nb)
	return settingsHovered
}

func (g *Game) Update() error {
	if g.deleteGraph {
		g.confirmDeleteButton.Update()
		g.cancelDeleteButton.Update()
		return nil
	}
	g.creativeButton.Update()
	if g.creativeMode {
		g.deleteButton.Update()
		if g.deleteMode {
			g.deleteGraphButton.Update()
		} else {
			g.createNodeorArcButton.Update()
		}
	}
	if !g.isSettingsHovered() {
		g.HandleEditInput()
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(backgroundColor)
	drawArcs(screen, g.graph.GetArcs(), arcColor)
	drawNodes(screen, g.graph.GetNodes(), nodeColor)
	for _, carSprite := range g.cars {
		drawCar(screen, carSprite.img, carSprite.car.GetPos(), carSprite.car.GetSpeed())
	}
	for _, pedestrianSprite := range g.pedestrians {
		drawPedestrian(screen, pedestrianSprite.img, pedestrianSprite.pedestrian.GetPos(), pedestrianSprite.pedestrian.GetSpeed())
	}

	if g.creativeMode {
		if g.deleteMode {
			mouseX, mouseY := ebiten.CursorPosition()
			node := g.graph.IsThereNode(float32(mouseX), float32(mouseY), 0)
			arc := g.graph.IsThereArc(float32(mouseX), float32(mouseY), ThresholdArc)
			if node != nil {
				hoveredNode(screen, node.GetPose(), float32(node.GetRadius()))
			} else if arc != nil {
				selectedArc(screen, arc, 3, arcPreviewColor)
			}
		} else if g.createArc {
			mouseX, mouseY := ebiten.CursorPosition()
			node := g.graph.IsThereNode(float32(mouseX), float32(mouseY), 0)
			if node != nil {
				hoveredNode(screen, node.GetPose(), float32(node.GetRadius()))
			}
			if g.nodeStart != nil {
				drawArcPreview(screen, g.nodeStart)
			}
		} else {
			mouseX, mouseY := ebiten.CursorPosition()
			node := g.graph.IsThereNode(float32(mouseX), float32(mouseY), 0)
			if node != nil {
				hoveredNode(screen, node.GetPose(), float32(node.GetRadius()))
			} else if !g.isSettingsHovered() {
				drawNodePreview(screen)
			}
		}

		if g.nodeSelected != nil {
			drawNodeSelected(screen, g.nodeSelected)
		}
		if g.arcSelected != nil {
			selectedArc(screen, g.arcSelected, 3, arcPreviewColor)
		}

		if g.deleteMode {
			g.deleteGraphButton.Draw(screen)
		} else {
			g.createNodeorArcButton.Draw(screen)
		}

		g.deleteButton.Draw(screen)
	}
	if g.creativeMode && g.deleteMode && g.deleteGraph {
		g.drawDeleteGraphConfirm(screen) //doit le mettre après sinon les nodes sont au dessus
	}
	g.creativeButton.Draw(screen)
}

func (g *Game) Layout(W, H int) (int, int) {
	return ScreenW, ScreenH
}
