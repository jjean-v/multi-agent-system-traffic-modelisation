// Destination: internal/gui/save.go
package gui

import (
	"encoding/json"
	"os"

	"project/internal/graph"
)

const filePath = "saves/graphs.json"

type saveData struct {
	Car        graph.GraphData `json:"car"`
	Pedestrian graph.GraphData `json:"pedestrian"`
}

func (g *Game) saveGraph() {
	data := saveData{
		Car:        g.carGraph.ToGraphData(),
		Pedestrian: g.pedestrianGraph.ToGraphData(),
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}
	if err := os.WriteFile(filePath, raw, 0644); err != nil {
		return
	}
}

func (g *Game) loadGraph() {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	var data saveData
	if err := json.Unmarshal(raw, &data); err != nil {
		return
	}

	*g.carGraph = graph.GraphFromData(data.Car)
	*g.pedestrianGraph = graph.GraphFromData(data.Pedestrian)

	g.nodeStart = nil
	g.nodeSelected = nil
	g.arcSelected = nil

}
