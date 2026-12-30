package gui

import (
	"fmt"
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"project/internal/agt"
	"project/internal/com"
	"project/internal/graph"
)

const (
	ScreenW              = 1280
	ScreenH              = 720
	LabelCreativeOn      = "Creative Mode : ON"
	LabelCreativeOff     = "Creative Mode : OFF"
	LabelCreateNode      = "Create Node Mode"
	LabelCreateArc       = "Create Arc Mode"
	LabelDeleteOn        = "Delete Mode : ON"
	LabelDeleteOff       = "Delete Mode : OFF"
	LabelDeleteGraph     = "Delete Graph"
	LabelConfirmBox      = "Do you want to delete the graph ?"
	LabelConfirmDelete   = "Confirm"
	LabelCancelDelete    = "Cancel"
	LabelCarGraph        = "Car Graph Mode"
	LabelPedestrianGraph = "Pedestrian Graph Mode"
	LabelSaveGraph       = "Save Graph"
	LabelLoadGraph       = "Load Graph"
	ThresholdArc         = 10
	Radius               = 20
	SpaceBetweenButtons  = 40
	ButtonX              = 10
	ButtonGraphModeX     = 250
	ButtonGraphModeY     = ButtonCreativeY
	ButtonCreativeY      = 10
	ButtonDeleteY        = ButtonCreativeY + SpaceBetweenButtons
	ButtonCreateY        = ButtonDeleteY + SpaceBetweenButtons
	ButtonDeleteGraphY   = ButtonCreateY
	ButtonW              = 200
	ButtonH              = 30
	ButtonSaveY          = ButtonCreateY + SpaceBetweenButtons
	ButtonLoadY          = ButtonSaveY + SpaceBetweenButtons
	NbSettingsButton     = 5
	SettingsMargins      = 5
	SettingsX            = ButtonX - SettingsMargins
	SettingsY            = ButtonCreativeY - SettingsMargins
	SettingsW            = ButtonW + 2*SettingsMargins
	ConfirmBoxW          = 320
	ConfirmBoxH          = 130
	ConfirmBoxX          = (ScreenW - ConfirmBoxW) / 2
	ConfirmBoxY          = (ScreenH - ConfirmBoxH) / 2
	ButtonConfirmW       = 120
	ButtonConfirmH       = 30
	ButtonConfirmY       = ConfirmBoxY + ConfirmBoxH - ButtonConfirmH - 15
	ButtonConfirmYesX    = ConfirmBoxX + 25
	ButtonConfirmNoX     = ConfirmBoxX + ConfirmBoxW - ButtonConfirmW - 25
	ButtonFileSpacing    = 35
)

var (
	buttonColor                = color.RGBA{70, 70, 70, 255}
	buttonColorHover           = color.RGBA{100, 100, 100, 255}
	backgroundColor            = color.RGBA{40, 40, 40, 255}
	carNodeColor               = color.RGBA{70, 130, 220, 255}
	pedestrianNodeColor        = color.RGBA{150, 100, 150, 255}
	carNodePreviewColor        = color.RGBA{90, 150, 250, 75}
	pedestrianNodePreviewColor = color.RGBA{170, 120, 170, 75}
	nodeSelectedColor          = color.RGBA{120, 170, 255, 150}
	carArcColor                = color.RGBA{255, 100, 100, 255}
	pedestrianArcColor         = color.RGBA{150, 150, 100, 255}
	arcPreviewColor            = color.RGBA{200, 130, 130, 255}
	hoveredNodeColor           = color.RGBA{200, 80, 200, 150}
	confirmBoxColor            = color.RGBA{55, 55, 55, 255}
	carHitboxColor             = color.RGBA{100, 180, 120, 255}
	carFovColor                = color.RGBA{60, 100, 80, 255}
	pedestrianHitboxColor      = color.RGBA{160, 210, 190, 255}
	pedestrianFovColor         = color.RGBA{160, 200, 180, 255}
)

type fileSave struct {
	label string
	path  string
}

var filesSave = []fileSave{{"Rond Point BF", FilePathBF}, {"Modelisation Test 1", FilePathTest1}, {"Modelisation Test 2", FilePathTest2}}

type menuState int

const (
	menuHidden menuState = iota
	menuSave
	menuLoad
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
	carGraph              *graph.Graph
	pedestrianGraph       *graph.Graph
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
	graphModeButton       *Button
	saveButton            *Button
	loadButton            *Button
	filesButtons          []*Button
	menuState             menuState
	creativeMode          bool
	createArc             bool
	deleteMode            bool
	carGraphMode          bool
	showDebug             bool
	nodeStart             *graph.Node
	nodeSelected          *graph.Node
	arcSelected           *graph.Arc
	confirmAction         func()
	confirmText           string
	envIn                 chan com.EnvRequest
	probeResult           string
}

func NewGame(carGr *graph.Graph, pedestrianGr *graph.Graph, cars []*agt.Car, pedestrians []*agt.Pedestrian) *Game {
	g := &Game{carGraph: carGr, pedestrianGraph: pedestrianGr, carImgs: loadCarImages(), pedestrianImgs: loadPedestrianImages()}
	for _, car := range cars {
		g.AddCar(car)
	}
	for _, pedestrian := range pedestrians {
		g.AddPedestrian(pedestrian)
	}
	g.creativeButton = NewButton(ButtonX, ButtonCreativeY, ButtonW, ButtonH, LabelCreativeOff, func() { g.setCreativeMode() }, buttonColor, buttonColorHover)
	g.createNodeorArcButton = NewButton(ButtonX, ButtonCreateY, ButtonW, ButtonH, LabelCreateNode, func() { g.setCreateMode() }, buttonColor, buttonColorHover)
	g.deleteButton = NewButton(ButtonX, ButtonDeleteY, ButtonW, ButtonH, LabelDeleteOff, func() { g.setDeleteMode() }, buttonColor, buttonColorHover)
	g.graphModeButton = NewButton(ButtonGraphModeX, ButtonGraphModeY, ButtonW, ButtonH, LabelCarGraph, func() { g.setGraphMode() }, buttonColor, buttonColorHover)
	g.deleteGraphButton = NewButton(ButtonX, ButtonDeleteGraphY, ButtonW, ButtonH, LabelDeleteGraph, func() { g.askConfirm(LabelConfirmBox, g.deleteGraphFunc) }, buttonColor, buttonColorHover)
	g.confirmDeleteButton = NewButton(ButtonConfirmYesX, ButtonConfirmY, ButtonConfirmW, ButtonConfirmH, LabelConfirmDelete, func() { g.validateConfirm() }, buttonColor, buttonColorHover)
	g.cancelDeleteButton = NewButton(ButtonConfirmNoX, ButtonConfirmY, ButtonConfirmW, ButtonConfirmH, LabelCancelDelete, func() { g.confirmAction = nil }, buttonColor, buttonColorHover)
	g.saveButton = NewButton(ButtonX, ButtonSaveY, ButtonW, ButtonH, LabelSaveGraph, func() { g.toggleFileMenu(menuSave) }, buttonColor, buttonColorHover)
	g.loadButton = NewButton(ButtonX, ButtonLoadY, ButtonW, ButtonH, LabelLoadGraph, func() { g.toggleFileMenu(menuLoad) }, buttonColor, buttonColorHover)
	for i, file := range filesSave {
		path := file.path
		y := float32(ButtonSaveY + i*ButtonFileSpacing)
		g.filesButtons = append(g.filesButtons, NewButton(ButtonGraphModeX, y, ButtonW, ButtonH, file.label, func() { g.chooseFile(path) }, buttonColor, buttonColorHover))
	}
	return g
}

func (g *Game) SetEnvChannel(in chan com.EnvRequest) {
	g.envIn = in
}

func (g *Game) probeAgent() {
	if g.envIn == nil || !inpututil.IsKeyJustPressed(ebiten.KeyT) {
		return
	}
	x, y := ebiten.CursorPosition()
	out := make(chan com.EnvResponse)

	g.envIn <- com.EnvRequest{
		Type:    com.GET_AgentAt,
		Summary: com.AgentAtSummary{Pos: graph.NewVec2f(float32(x), float32(y)), Radius: 25},
		Out:     out,
	}
	resp := <-out

	g.probeResult = fmt.Sprintf("(%d, %d) -> %+v", x, y, resp)
	fmt.Println(g.probeResult)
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
	g.carGraphMode = true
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
	g.nodeStart = nil
	g.deleteMode = !g.deleteMode
	if g.deleteMode {
		g.deleteButton.SetLabel(LabelDeleteOn)
	} else {
		g.deleteButton.SetLabel(LabelDeleteOff)
	}
}

func (g *Game) setGraphMode() {
	g.nodeSelected = nil
	g.nodeStart = nil
	g.arcSelected = nil
	g.carGraphMode = !g.carGraphMode
	if g.carGraphMode {
		g.graphModeButton.SetLabel(LabelCarGraph)
	} else {
		g.graphModeButton.SetLabel(LabelPedestrianGraph)
	}
}

func (g *Game) askConfirm(text string, action func()) {
	g.confirmText = text
	g.confirmAction = action
}

func (g *Game) validateConfirm() {
	action := g.confirmAction
	if action != nil {
		action()
	}
	g.confirmAction = nil
}

func (g *Game) toggleFileMenu(state menuState) {
	if g.menuState == state {
		g.menuState = menuHidden
		return
	}
	g.menuState = state

	for i, file := range filesSave {
		label := file.label
		g.filesButtons[i].SetLabel(label)
	}
}

func (g *Game) deleteGraphFunc() {
	if g.carGraphMode {
		g.carGraph.DeleteGraph()
	} else {
		g.pedestrianGraph.DeleteGraph()
	}
}

func settingsHeight(nbButtons int) int {
	return (nbButtons-1)*SpaceBetweenButtons + ButtonH + 2*SettingsMargins
}

func (g *Game) isGraphModeButtonHovered() bool {
	if !g.creativeMode {
		return false
	}
	mouseX, mouseY := ebiten.CursorPosition()
	graphModeHovered := mouseX >= ButtonGraphModeX && mouseX <= ButtonGraphModeX+ButtonW && mouseY >= ButtonGraphModeY && mouseY <= ButtonGraphModeY+ButtonH
	return graphModeHovered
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

func (g *Game) nodeUnderCursor(x, y float32) *graph.Node {
	node := g.carGraph.IsThereNode(x, y, 0)
	if node != nil {
		return node
	}
	return g.pedestrianGraph.IsThereNode(x, y, 0)
}

func (g *Game) Update() error {
	g.probeAgent()
	if inpututil.IsKeyJustPressed(ebiten.KeyD) {
		g.showDebug = !g.showDebug
	}
	if g.confirmAction != nil {
		g.confirmDeleteButton.Update()
		g.cancelDeleteButton.Update()
		return nil
	}
	menuOpen := g.menuState != menuHidden
	g.creativeButton.Update()
	if g.creativeMode {
		g.updateFileMenu()
		g.saveButton.Update()
		g.loadButton.Update()
		g.graphModeButton.Update()
		g.deleteButton.Update()
		if g.deleteMode {
			g.deleteGraphButton.Update()
		} else {
			g.createNodeorArcButton.Update()
		}
	}
	if !menuOpen && !g.isSettingsHovered() && !g.isGraphModeButtonHovered() {
		g.HandleEditInput()
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(backgroundColor)
	drawArcs(screen, g.carGraph.GetArcs(), carArcColor)
	drawArcs(screen, g.pedestrianGraph.GetArcs(), pedestrianArcColor)
	drawNodes(screen, g.pedestrianGraph.GetNodes(), pedestrianNodeColor)
	drawNodes(screen, g.carGraph.GetNodes(), carNodeColor)
	for _, carSprite := range g.cars {
		drawCar(screen, carSprite.img, carSprite.car.GetPos(), carSprite.car.GetSpeed())
	}
	for _, pedestrianSprite := range g.pedestrians {
		drawPedestrian(screen, pedestrianSprite.img, pedestrianSprite.pedestrian.GetPos(), pedestrianSprite.pedestrian.GetSpeed())
	}
	if g.showDebug {
		for _, c := range g.cars {
			drawCarHitbox(screen, c.car)
			drawCarFov(screen, c.car)
		}
		for _, p := range g.pedestrians {
			drawPedestrianHitbox(screen, p.pedestrian)
			drawPedestrianFov(screen, p.pedestrian)
		}
	}

	if g.creativeMode {
		g.saveButton.Draw(screen)
		g.loadButton.Draw(screen)
		g.graphModeButton.Draw(screen)
		if g.deleteMode {
			mouseX, mouseY := ebiten.CursorPosition()
			var node *graph.Node
			var arc *graph.Arc
			if g.carGraphMode {
				node = g.carGraph.IsThereNode(float32(mouseX), float32(mouseY), 0)
				arc = g.carGraph.IsThereArc(float32(mouseX), float32(mouseY), ThresholdArc)
			} else {
				node = g.pedestrianGraph.IsThereNode(float32(mouseX), float32(mouseY), 0)
				arc = g.pedestrianGraph.IsThereArc(float32(mouseX), float32(mouseY), ThresholdArc)
			}
			if node != nil {
				hoveredNode(screen, node.GetPose(), float32(node.GetRadius()))
			} else if arc != nil {
				selectedArc(screen, arc, 3, arcPreviewColor)
			}
		} else if g.createArc {
			mouseX, mouseY := ebiten.CursorPosition()
			var node *graph.Node
			if g.carGraphMode {
				node = g.carGraph.IsThereNode(float32(mouseX), float32(mouseY), 0)
			} else {
				node = g.pedestrianGraph.IsThereNode(float32(mouseX), float32(mouseY), 0)
			}
			if node != nil {
				hoveredNode(screen, node.GetPose(), float32(node.GetRadius()))
			}
			if g.nodeStart != nil {
				drawArcPreview(screen, g.nodeStart)
			}
		} else {
			mouseX, mouseY := ebiten.CursorPosition()
			var node *graph.Node
			if g.carGraphMode {
				node = g.carGraph.IsThereNode(float32(mouseX), float32(mouseY), 0)
			} else {
				node = g.pedestrianGraph.IsThereNode(float32(mouseX), float32(mouseY), 0)
			}

			if node != nil {
				hoveredNode(screen, node.GetPose(), float32(node.GetRadius()))
			} else if g.menuState == menuHidden && !g.isSettingsHovered() && !g.isGraphModeButtonHovered() && g.nodeUnderCursor(float32(mouseX), float32(mouseY)) == nil {
				drawNodePreview(screen, g.carGraphMode)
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
		g.drawFileMenu(screen)
	}

	g.creativeButton.Draw(screen)
	if g.confirmAction != nil {
		g.drawConfirm(screen)
	}
	ebitenutil.DebugPrintAt(screen, g.probeResult, 10, ScreenH-20)
}

func (g *Game) Layout(W, H int) (int, int) {
	return ScreenW, ScreenH
}
