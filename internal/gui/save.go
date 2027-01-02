package gui

import (
	"encoding/json"
	"os"

	"project/internal/com"
	"project/internal/graph"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const FilePathBF = "saves/rond_point_BF.json"
const FilePathTest1 = "saves/test1.json"
const FilePathTest2 = "saves/test2.json"

type saveData struct {
	Car        graph.GraphData `json:"car"`
	Pedestrian graph.GraphData `json:"pedestrian"`
}

func (g *Game) saveGraph(name string) {
	data := saveData{
		Car:        g.carGraph.ToGraphData(),
		Pedestrian: g.pedestrianGraph.ToGraphData(),
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}
	if err := os.WriteFile(name, raw, 0644); err != nil {
		return
	}
}

func (g *Game) loadGraph(name string) {
	raw, err := os.ReadFile(name)
	if err != nil {
		return
	}
	var data saveData
	if err := json.Unmarshal(raw, &data); err != nil {
		return
	}

	g.askSimu(com.SIMU_LoadGraphs, com.LoadGraphsParams{
		Car: &data.Car, Pedestrian: &data.Pedestrian,
	})

	g.nodeStart = nil
	g.nodeSelected = nil
	g.arcSelected = nil
}

func (g *Game) chooseFile(path string) {
	switch g.menuState {
	case menuSave:
		g.saveGraph(path)
	case menuLoad:
		g.loadGraph(path)
	}
	g.menuState = menuHidden
}

func (g *Game) updateFileMenu() {
	if g.menuState == menuHidden {
		return
	}
	for _, button := range g.filesButtons {
		button.Update()
	}
}

func (g *Game) drawFileMenu(screen *ebiten.Image) {
	if g.menuState == menuHidden {
		return
	}
	label := "Load from:"
	if g.menuState == menuSave {
		label = "Save in:"
	}
	vector.FillRect(screen, FileBoxX, FileBoxY, ConfirmBoxW, FileBoxH, confirmBoxColor, false)

	ebitenutil.DebugPrintAt(screen, label, FileMenuX, FileMenuY-20)
	for _, button := range g.filesButtons {
		button.Draw(screen)
	}
}
