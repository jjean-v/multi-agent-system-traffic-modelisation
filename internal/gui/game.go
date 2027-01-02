package gui

import (
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"project/internal/agt"
	"project/internal/com"
	"project/internal/graph"
	"project/internal/obj"
)

const (
	ScreenW              = 1920
	ScreenH              = 1080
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
	LabelStartSimulation = "Start Simulation"
	LabelStopSimulation  = "Stop Simulation"
	LabelAddCar          = "Add Car"
	LabelAddPedestrian   = "Add Pedestrian"
	ThresholdArc         = 10
	Radius               = 25

	ButtonW             = 150
	ButtonH             = 40
	SpaceBetweenButtons = 40
	StepBetweenButtons  = ButtonW + SpaceBetweenButtons
	ButtonY             = ScreenH - ButtonH - 80
	ButtonX             = (ScreenW - (6*ButtonW + 5*SpaceBetweenButtons)) / 2
	ButtonDeleteX       = ButtonX + StepBetweenButtons
	ButtonCreateX       = ButtonX + 2*StepBetweenButtons
	ButtonSaveX         = ButtonX + 3*StepBetweenButtons
	ButtonLoadX         = ButtonX + 4*StepBetweenButtons
	ButtonGraphModeX    = ButtonX + 5*StepBetweenButtons
	ButtonGraphModeY    = ButtonY
	ButtonCreativeY     = ButtonY
	ButtonDeleteY       = ButtonY
	ButtonCreateY       = ButtonY
	ButtonDeleteGraphY  = ButtonY
	ButtonSaveY         = ButtonY
	ButtonLoadY         = ButtonY
	ButtonSimuX         = 20
	ButtonSimuY         = 20

	ButtonFileSpacing = 40
	FileBoxH          = 170
	FileBoxX          = (ScreenW - ConfirmBoxW) / 2
	FileBoxY          = (ScreenH - FileBoxH) / 2
	FileMenuX         = (ScreenW - ButtonW) / 2
	FileMenuY         = FileBoxY + 45

	ConfirmBoxW       = 320
	ConfirmBoxH       = 130
	ConfirmBoxX       = (ScreenW - ConfirmBoxW) / 2
	ConfirmBoxY       = (ScreenH - ConfirmBoxH) / 2
	ButtonConfirmW    = 120
	ButtonConfirmH    = 30
	ButtonConfirmY    = ConfirmBoxY + ConfirmBoxH - ButtonConfirmH - 15
	ButtonConfirmYesX = ConfirmBoxX + 25
	ButtonConfirmNoX  = ConfirmBoxX + ConfirmBoxW - ButtonConfirmW - 25
)

var (
	//interface
	buttonColor      = color.RGBA{139, 162, 144, 255}
	buttonColorHover = color.RGBA{113, 142, 120, 255}
	backgroundColor  = color.RGBA{222, 216, 204, 255}
	confirmBoxColor  = color.RGBA{93, 116, 98, 255}

	//nodes
	carNodeColor         = color.RGBA{128, 171, 161, 255}
	carNodePreviewColor  = color.RGBA{185, 208, 202, 255}
	hoveredCarNodeColor  = color.RGBA{185, 208, 203, 150}
	selectedCarNodeColor = color.RGBA{130, 171, 162, 150}

	pedestrianNodeColor         = color.RGBA{202, 121, 81, 255}
	pedestrianNodePreviewColor  = color.RGBA{217, 159, 130, 255}
	hoveredPedestrianNodeColor  = color.RGBA{217, 159, 130, 150}
	selectedPedestrianNodeColor = color.RGBA{195, 105, 60, 150}

	//arcs
	carArcColor                = color.RGBA{65, 98, 90, 255}
	carArcPreviewColor         = color.RGBA{65, 98, 90, 255}
	selectedCarArcColor        = color.RGBA{65, 98, 90, 200}
	pedestrianArcColor         = color.RGBA{125, 67, 38, 255}
	pedestrianArcPreviewColor  = color.RGBA{125, 67, 38, 255}
	selectedPedestrianArcColor = color.RGBA{125, 67, 38, 200}

	//agents
	carHitboxColor        = color.RGBA{100, 180, 120, 255}
	carFovColor           = color.RGBA{60, 100, 80, 255}
	pedestrianHitboxColor = color.RGBA{160, 210, 190, 255}
	pedestrianFovColor    = color.RGBA{160, 200, 180, 255}
)

type Game struct {
	carGraph              *graph.Graph
	pedestrianGraph       *graph.Graph
	getAgents             func() []agt.Agent
	getObjects            func() []obj.Object
	simuIn                chan com.SimuRequest
	envIn                 chan com.EnvRequest
	agentSprites          map[int]*ebiten.Image
	carImgs               []*ebiten.Image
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
	homeCreativeButton    *Button
	startStopButton       *Button
	addCarButton          *Button
	addPedestrianButton   *Button
	toolButton            *Button
	filesButtons          []*Button
	homeFilesButtons      []*Button
	menuState             menuState
	tool                  tool
	wallStart             *graph.Vec2f
	creativeMode          bool
	createArc             bool
	deleteMode            bool
	carGraphMode          bool
	showDebug             bool
	homeScreen            bool
	simuRunning           bool
	nodeStart             *graph.Node
	nodeSelected          *graph.Node
	arcSelected           *graph.Arc
	confirmAction         func()
	confirmText           string
	road                  roadState
}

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

func NewGame(carGr *graph.Graph, pedestrianGr *graph.Graph, getAgents func() []agt.Agent, getObjects func() []obj.Object, simuIn chan com.SimuRequest, envIn chan com.EnvRequest) *Game {
	g := &Game{carGraph: carGr, pedestrianGraph: pedestrianGr, getAgents: getAgents, getObjects: getObjects, simuIn: simuIn, envIn: envIn, agentSprites: make(map[int]*ebiten.Image), carImgs: loadCarImages(), pedestrianImgs: loadPedestrianImages()}
	g.creativeButton = NewButton(ButtonX, ButtonCreativeY, ButtonW, ButtonH, LabelCreativeOff, func() { g.setCreativeMode() }, buttonColor, buttonColorHover)
	g.createNodeorArcButton = NewButton(ButtonCreateX, ButtonCreateY, ButtonW, ButtonH, LabelCreateNode, func() { g.setCreateMode() }, buttonColor, buttonColorHover)
	g.deleteButton = NewButton(ButtonDeleteX, ButtonDeleteY, ButtonW, ButtonH, LabelDeleteOff, func() { g.setDeleteMode() }, buttonColor, buttonColorHover)
	g.graphModeButton = NewButton(ButtonGraphModeX, ButtonGraphModeY, ButtonW, ButtonH, LabelCarGraph, func() { g.setGraphMode() }, buttonColor, buttonColorHover)
	g.deleteGraphButton = NewButton(ButtonCreateX, ButtonDeleteGraphY, ButtonW, ButtonH, LabelDeleteGraph, func() { g.askConfirm(LabelConfirmBox, g.deleteGraphFunc) }, buttonColor, buttonColorHover)
	g.confirmDeleteButton = NewButton(ButtonConfirmYesX, ButtonConfirmY, ButtonConfirmW, ButtonConfirmH, LabelConfirmDelete, func() { g.validateConfirm() }, buttonColor, buttonColorHover)
	g.cancelDeleteButton = NewButton(ButtonConfirmNoX, ButtonConfirmY, ButtonConfirmW, ButtonConfirmH, LabelCancelDelete, func() { g.confirmAction = nil }, buttonColor, buttonColorHover)
	g.saveButton = NewButton(ButtonSaveX, ButtonSaveY, ButtonW, ButtonH, LabelSaveGraph, func() { g.toggleFileMenu(menuSave) }, buttonColor, buttonColorHover)
	g.loadButton = NewButton(ButtonLoadX, ButtonLoadY, ButtonW, ButtonH, LabelLoadGraph, func() { g.toggleFileMenu(menuLoad) }, buttonColor, buttonColorHover)
	g.startStopButton = NewButton(ButtonSimuX, ButtonSimuY, ButtonW, ButtonH, LabelStartSimulation, func() { g.enableSimulation() }, buttonColor, buttonColorHover)
	g.addCarButton = NewButton(ButtonSimuX+StepBetweenButtons, ButtonSimuY, ButtonW, ButtonH, LabelAddCar, func() { g.addCar() }, buttonColor, buttonColorHover)
	g.addPedestrianButton = NewButton(ButtonSimuX+2*StepBetweenButtons, ButtonSimuY, ButtonW, ButtonH, LabelAddPedestrian, func() { g.addPedestrian() }, buttonColor, buttonColorHover)
	g.toolButton = NewButton(ButtonToolX, ButtonY, ButtonW, ButtonH, toolLabels[toolNone], func() { g.setTool((g.tool + 1) % toolCount) }, buttonColor, buttonColorHover)
	for i, file := range filesSave {
		path := file.path
		y := float32(FileMenuY + i*ButtonFileSpacing)
		g.filesButtons = append(g.filesButtons, NewButton(FileMenuX, y, ButtonW, ButtonH-10, file.label, func() { g.chooseFile(path) }, buttonColor, buttonColorHover))
	}
	g.initHome()
	return g
}

func (g *Game) agents() []agt.Agent {
	if g.getAgents == nil {
		return nil
	}
	return g.getAgents()
}

func (g *Game) spriteForAgent(id int, imgs []*ebiten.Image) *ebiten.Image {
	image, err := g.agentSprites[id]
	if !err {
		image = imgs[rand.IntN(len(imgs))]
		g.agentSprites[id] = image
	}
	return image
}

func (g *Game) setCreativeMode() {
	if g.tool != toolNone {
		g.setTool(toolNone)
	}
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
	if g.tool != toolNone {
		g.setTool(toolNone)
	}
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
	if g.tool != toolNone {
		g.setTool(toolNone)
	}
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
	if g.tool != toolNone {
		g.setTool(toolNone)
	}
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

func (b *Button) contains(x, y int) bool {
	fx, fy := float32(x), float32(y)
	isContained := fx >= b.x && fx <= b.x+b.w && fy >= b.y && fy <= b.y+b.h
	return isContained
}

func (g *Game) displayedButtons() []*Button {
	buttons := []*Button{g.creativeButton, g.startStopButton, g.addCarButton, g.addPedestrianButton}
	if !g.creativeMode {
		return buttons
	}
	buttons = append(buttons, g.saveButton, g.loadButton, g.graphModeButton, g.deleteButton, g.toolButton)
	if g.deleteMode {
		buttons = append(buttons, g.deleteGraphButton)
	} else {
		buttons = append(buttons, g.createNodeorArcButton)
	}
	if g.menuState != menuHidden {
		buttons = append(buttons, g.filesButtons...)
	}
	return buttons
}

func (g *Game) isButtonsHovered() bool {
	mouseX, mouseY := ebiten.CursorPosition()
	for _, button := range g.displayedButtons() {
		if button.contains(mouseX, mouseY) {
			return true
		}
	}
	return false
}

func (g *Game) nodeUnderCursor(x, y float32) *graph.Node {
	node := g.carGraph.IsThereNode(x, y, 0)
	if node != nil {
		return node
	}
	return g.pedestrianGraph.IsThereNode(x, y, 0)
}

func (g *Game) Update() error {
	if g.homeScreen {
		g.updateHome()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyD) {
		g.showDebug = !g.showDebug
	}
	if g.confirmAction != nil {
		g.confirmDeleteButton.Update()
		g.cancelDeleteButton.Update()
		return nil
	}
	menuOpen := g.menuState != menuHidden
	overButtons := g.isButtonsHovered()
	g.creativeButton.Update()
	g.startStopButton.Update()
	g.addCarButton.Update()
	g.addPedestrianButton.Update()
	if g.creativeMode {
		g.updateFileMenu()
		g.saveButton.Update()
		g.loadButton.Update()
		g.graphModeButton.Update()
		g.deleteButton.Update()
		g.toolButton.Update()
		if g.deleteMode {
			g.deleteGraphButton.Update()
		} else {
			g.createNodeorArcButton.Update()
		}
	}
	if !menuOpen && !overButtons {
		if g.creativeMode && g.tool != toolNone {
			g.handleToolInput()
		} else {
			g.HandleEditInput()
		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.homeScreen {
		g.drawHome(screen)
		return
	}
	screen.Fill(backgroundColor)
	drawArcs(screen, g.carGraph.GetArcs(), carArcColor)
	drawArcs(screen, g.pedestrianGraph.GetArcs(), pedestrianArcColor)
	drawNodes(screen, g.pedestrianGraph.GetNodes(), pedestrianNodeColor)
	drawNodes(screen, g.carGraph.GetNodes(), carNodeColor)
	g.drawObjects(screen)
	agents := g.agents()
	for _, agent := range agents {
		switch a := agent.(type) {
		case *agt.Car:
			drawCar(screen, g.spriteForAgent(a.GetId(), g.carImgs), a.GetPos(), a.GetSpeed())
		case *agt.Pedestrian:
			drawPedestrian(screen, g.spriteForAgent(a.GetId(), g.pedestrianImgs), a.GetPos(), a.GetSpeed())
		}
	}
	if g.showDebug {
		for _, agent := range agents {
			switch v := agent.(type) {
			case *agt.Car:
				drawCarHitbox(screen, v)
				drawCarFov(screen, v)
			case *agt.Pedestrian:
				drawPedestrianHitbox(screen, v)
				drawPedestrianFov(screen, v)
			}
		}
	}

	if g.creativeMode {
		g.saveButton.Draw(screen)
		g.loadButton.Draw(screen)
		g.graphModeButton.Draw(screen)
		if g.tool != toolNone {
			g.drawToolPreview(screen)
		} else if g.deleteMode {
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
				if g.carGraphMode {
					hoveredNode(screen, node.GetPose(), float32(node.GetRadius()), hoveredCarNodeColor)
				} else {
					hoveredNode(screen, node.GetPose(), float32(node.GetRadius()), hoveredPedestrianNodeColor)
				}
			} else if arc != nil {
				if g.carGraphMode {
					selectedArc(screen, arc, 3, selectedCarArcColor)
				} else {
					selectedArc(screen, arc, 3, selectedPedestrianArcColor)
				}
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
				if g.carGraphMode {
					hoveredNode(screen, node.GetPose(), float32(node.GetRadius()), hoveredCarNodeColor)
				} else {
					hoveredNode(screen, node.GetPose(), float32(node.GetRadius()), hoveredPedestrianNodeColor)
				}
			}
			if g.nodeStart != nil {
				if g.carGraphMode {
					drawArcPreview(screen, g.nodeStart, carArcPreviewColor)
				} else {
					drawArcPreview(screen, g.nodeStart, pedestrianArcPreviewColor)
				}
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
				if g.carGraphMode {
					hoveredNode(screen, node.GetPose(), float32(node.GetRadius()), hoveredCarNodeColor)
				} else {
					hoveredNode(screen, node.GetPose(), float32(node.GetRadius()), hoveredPedestrianNodeColor)
				}
			} else if g.menuState == menuHidden && !g.isButtonsHovered() && g.nodeUnderCursor(float32(mouseX), float32(mouseY)) == nil {
				drawNodePreview(screen, g.carGraphMode)
			}
		}

		if g.nodeSelected != nil {
			if g.carGraphMode {
				drawNodeSelected(screen, g.nodeSelected, selectedCarNodeColor)
			} else {
				drawNodeSelected(screen, g.nodeSelected, selectedPedestrianNodeColor)
			}
		}

		if g.arcSelected != nil {
			if g.carGraphMode {
				selectedArc(screen, g.arcSelected, 3, carArcPreviewColor)
			} else {
				selectedArc(screen, g.arcSelected, 3, pedestrianArcPreviewColor)
			}
		}

		if g.deleteMode {
			g.deleteGraphButton.Draw(screen)
		} else {
			g.createNodeorArcButton.Draw(screen)
		}

		g.deleteButton.Draw(screen)
		g.toolButton.Draw(screen)
		g.drawFileMenu(screen)
	}
	g.startStopButton.Draw(screen)
	g.addCarButton.Draw(screen)
	g.addPedestrianButton.Draw(screen)
	g.creativeButton.Draw(screen)
	if g.confirmAction != nil {
		g.drawConfirm(screen)
	}
}

func (g *Game) Layout(W, H int) (int, int) {
	return ScreenW, ScreenH
}
