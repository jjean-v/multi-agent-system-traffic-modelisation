package main

import (
	"fmt"
	"project/internal/agt"
	"project/internal/com"
	"project/internal/env"
	"project/internal/graph"
	"project/internal/obj"
	"project/internal/simu"
	"project/internal/utils"
	"time"
)

// Exemple simple d'utilisation de SimuMicroService et EnvMicroService depuis la GUI.
// À lancer depuis la racine du repo : go run ./cmd/test
func main() {
	s := simu.NewSimulation()

	// 1. Construire un petit graphe voiture et un graphe piéton
	carGraph := s.GetGraph()
	c1 := carGraph.CreateNode(100, 300, 15)
	c2 := carGraph.CreateNode(250, 300, 15)

	pedGraph := graph.NewGraph()
	p1 := pedGraph.CreateNode(100, 200, 15)
	p2 := pedGraph.CreateNode(300, 200, 15)
	pedGraph.AddConnection(p1.GetId(), p2.GetId())
	s.SetPedestrianGraph(&pedGraph)

	// 2. Créer l'environnement et lancer les deux microservices
	e, err := s.CreateEnvironment(graph.NewVec2f(1280, 720), nil, &pedGraph)
	if err != nil {
		fmt.Println("Erreur création env:", err)
		return
	}

	envIn := make(chan com.EnvRequest)
	env.NewEnvMicroService(e, envIn).Start()

	simuIn := make(chan com.SimuRequest)
	simu.NewSimuMicroService(s, simuIn).Start()

	simuOut := make(chan com.SimuResponse)
	envOut := make(chan com.EnvResponse)

	// 3. Ajouter une route, un rond-point par défaut et un mur invisible
	simuIn <- *com.NewSimuRequest(com.SIMU_AddRoad, simuOut, com.AddRoadParams{
		InID:  c1.GetId(),
		OutID: c2.GetId(),
	})
	fmt.Println("AddRoad:", (<-simuOut).Type)

	simuIn <- *com.NewSimuRequest(com.SIMU_AddRoundabout, simuOut, com.AddRoundaboutParams{
		Pos: graph.NewVec2f(450, 300),
		// Path vide -> utilise assets/roundabout_4way.json
	})
	fmt.Println("AddRoundabout:", (<-simuOut).Type)

	simuIn <- *com.NewSimuRequest(com.SIMU_AddWall, simuOut, com.AddWallParams{
		Pos:    graph.NewVec2f(600, 150),
		Width:  100,
		Height: 20,
	})
	fmt.Println("AddWall:", (<-simuOut).Type)

	simuIn <- *com.NewSimuRequest(com.SIMU_PlaceRoadSignNear, simuOut, com.PlaceRoadSignNearParams{
		Pos:     graph.NewVec2f(175, 300),
		MaxDist: 20,
		Tags:    []obj.Tag{obj.TagCrosswalk},
	})
	fmt.Println("AddCrosswalk:", (<-simuOut).Type)

	// 4. Initialiser les agents (voitures + piétons)
	simuIn <- *com.NewSimuRequest(com.SIMU_InitAgents, simuOut, com.InitAgentsParams{
		NbCars:        2,
		NbPedestrians: 2,
		EnvChan:       envIn,
	})
	fmt.Println("InitAgents, total:", (<-simuOut).Data)

	// 5. Lancer la boucle de simulation à 30 FPS
	simuIn <- *com.NewSimuRequest(com.SIMU_Start, simuOut, com.StartSimuParams{FPS: 30})
	fmt.Println("Start:", (<-simuOut).Data)

	// Attendre un petit peu pour simuler quelques ticks
	time.Sleep(150 * time.Millisecond)

	// 6. Exemple de clic souris pour inspecter un agent
	searchSummary := agt.NewBaseAgentSummary(-1, c1.GetPose(), graph.NewVec2f(0, 0), utils.NewFieldOfVision(30, 0), 0)
	envIn <- *com.NewEnvRequest(-1, com.GET_AgentAt, envOut, searchSummary)
	resp := <-envOut
	if resp.Type == com.AgentAt {
		if a, ok := resp.Data.(*agt.BaseAgentSummary); ok && a != nil {
			fmt.Println("Agent trouvé au clic: id=", a.GetId(), "pos=", a.GetPos())
		} else {
			fmt.Println("Aucun agent au clic")
		}
	}

	// 7. Arrêter la simulation
	simuIn <- *com.NewSimuRequest(com.SIMU_Stop, simuOut, nil)
	fmt.Println("Stop:", (<-simuOut).Data)
}
