package main

import (
	"log"
	"project/internal/com"
	"project/internal/env"
	"project/internal/graph"
	"project/internal/gui"
	"project/internal/simu"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	s := simu.NewSimulation()
	carGr := s.GetGraph()
	pedestrianGr := graph.NewGraph()
	s.SetPedestrianGraph(&pedestrianGr)

	e, err := s.CreateEnvironment(graph.NewVec2f(gui.ScreenW, gui.ScreenH), nil, &pedestrianGr, nil)
	if err != nil {
		log.Fatal("environment:", err)
	}

	envIn := make(chan com.EnvRequest)
	env.NewEnvMicroService(e, envIn).Start()

	simuIn := make(chan com.SimuRequest)
	simu.NewSimuMicroService(s, simuIn).Start()

	game := gui.NewGame(carGr, &pedestrianGr, s.GetAgents, s.GetObjects, simuIn, envIn)

	ebiten.SetWindowSize(gui.ScreenW, gui.ScreenH)
	ebiten.SetWindowTitle("IA04 simulation rond point BF")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
