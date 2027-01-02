package gui

import (
	"log"
	"project/internal/com"
)

func (g *Game) askSimu(reqType com.SimuRequestType, data any) com.SimuResponse {
	out := make(chan com.SimuResponse, 1)
	g.simuIn <- *com.NewSimuRequest(reqType, out, data)
	resp := <-out
	if resp.Type == com.SimuError || resp.Type == com.SimuUnknownRequest {
		log.Println("simulation:", resp.Data)
	}
	return resp
}

func (g *Game) enableSimulation() {
	if g.simuRunning {
		g.askSimu(com.SIMU_Stop, nil)
		g.simuRunning = false
		g.startStopButton.SetLabel(LabelStartSimulation)
	} else {
		g.askSimu(com.SIMU_Start, com.StartSimuParams{FPS: 30})
		g.simuRunning = true
		g.startStopButton.SetLabel(LabelStopSimulation)
	}
}

func (g *Game) addCar() {
	g.askSimu(com.SIMU_InitAgents, com.InitAgentsParams{NbCars: 1, EnvChan: g.envIn})
}

func (g *Game) addPedestrian() {
	g.askSimu(com.SIMU_InitAgents, com.InitAgentsParams{NbPedestrians: 1, EnvChan: g.envIn})
}
