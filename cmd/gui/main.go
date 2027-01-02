package main

import (
	"fmt"
	"log"
	"math"
	"project/internal/com"
	"project/internal/env"
	"project/internal/graph"
	"project/internal/gui"
	"project/internal/simu"
	"time"

	"project/internal/agt"
	"project/internal/utils"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {

	//Simulation
	s := simu.NewSimulation()

	carGr := s.GetGraph()
	pedestrianGr := graph.NewGraph()

	s.SetPedestrianGraph(&pedestrianGr)

	// Create Graph for A* algorithm
	carN1 := carGr.CreateNode(100, 200, 20)
	carN2 := carGr.CreateNode(200, 200, 20)
	carN3 := carGr.CreateNode(300, 200, 20)
	carN4 := carGr.CreateNode(400, 100, 20)
	carN5 := carGr.CreateNode(500, 100, 20)
	carN6 := carGr.CreateNode(200, 300, 20)

	pedestrianN1 := pedestrianGr.CreateNode(600, 300, 20)
	pedestrianN2 := pedestrianGr.CreateNode(650, 200, 20)

	pedestrianN3 := pedestrianGr.CreateNode(800, 200, 20)
	pedestrianN4 := pedestrianGr.CreateNode(500, 500, 20)
	pedestrianN5 := pedestrianGr.CreateNode(850, 350, 20)
	pedestrianN6 := pedestrianGr.CreateNode(850, 500, 20)
	pedestrianN7 := pedestrianGr.CreateNode(700, 550, 20)
	pedestrianN8 := pedestrianGr.CreateNode(600, 450, 20)
	pedestrianN9 := pedestrianGr.CreateNode(450, 350, 20)
	pedestrianN10 := pedestrianGr.CreateNode(300, 500, 20)
	pedestrianN11 := pedestrianGr.CreateNode(150, 550, 20)
	pedestrianN12 := pedestrianGr.CreateNode(100, 350, 20)
	pedestrianN13 := pedestrianGr.CreateNode(150, 100, 20)
	pedestrianN14 := pedestrianGr.CreateNode(400, 100, 20)

	s.AddRoad(carN1.GetId(), carN2.GetId())
	s.AddRoad(carN2.GetId(), carN3.GetId())
	s.AddRoad(carN3.GetId(), carN4.GetId())
	s.AddRoad(carN4.GetId(), carN5.GetId())
	s.AddRoad(carN6.GetId(), carN2.GetId())

	pedestrianGr.AddConnection(pedestrianN1.GetId(), pedestrianN2.GetId())

	pedestrianGr.AddConnection(pedestrianN2.GetId(), pedestrianN3.GetId())
	pedestrianGr.AddConnection(pedestrianN4.GetId(), pedestrianN5.GetId())
	pedestrianGr.AddConnection(pedestrianN5.GetId(), pedestrianN2.GetId())
	pedestrianGr.AddConnection(pedestrianN3.GetId(), pedestrianN5.GetId())

	// Suite du chemin : une seule route possible après N5, donc pas de raccourci
	pedestrianGr.AddConnection(pedestrianN5.GetId(), pedestrianN6.GetId())
	pedestrianGr.AddConnection(pedestrianN6.GetId(), pedestrianN7.GetId())
	pedestrianGr.AddConnection(pedestrianN7.GetId(), pedestrianN8.GetId())
	pedestrianGr.AddConnection(pedestrianN8.GetId(), pedestrianN9.GetId())
	pedestrianGr.AddConnection(pedestrianN9.GetId(), pedestrianN10.GetId())
	pedestrianGr.AddConnection(pedestrianN10.GetId(), pedestrianN11.GetId())
	pedestrianGr.AddConnection(pedestrianN11.GetId(), pedestrianN12.GetId())
	pedestrianGr.AddConnection(pedestrianN12.GetId(), pedestrianN13.GetId())
	pedestrianGr.AddConnection(pedestrianN13.GetId(), pedestrianN14.GetId())

	// Create two types of rules
	rulesafe := graph.NewRule(30, graph.PriorityRoad, 0)
	rulecautious := graph.NewRule(30, graph.PriorityRoad, 4)

	// Add rules to each Arc
	for _, arc := range carGr.GetArcs() {
		if arc.GetNextNode().GetId() == carN5.GetId() {
			arc.SetRule(&rulecautious)
		} else {
			arc.SetRule(&rulesafe)
		}
	}

	for _, arc := range pedestrianGr.GetArcs() {
		if arc.GetNextNode().GetId() == pedestrianN2.GetId() {
			arc.SetRule(&rulecautious)
		} else {
			arc.SetRule(&rulesafe)
		}
	}

	// Launch A* algorithm
	prudent := &graph.Profile{Lambda: 30}
	pedChemin1, _, _ := graph.FindPath(pedestrianN1, pedestrianN2, prudent)

	//Gui Interface

	ebiten.SetWindowSize(gui.ScreenW, gui.ScreenH)
	ebiten.SetWindowTitle("IA04 simulation rond point BF")

	minPedestrianFov := utils.NewFieldOfVision(30, 15*math.Pi/180)
	maxPedestrianFov := utils.NewFieldOfVision(60, 35*math.Pi/180)

	minCarFov := utils.NewFieldOfVision(40, 20*math.Pi/180)
	maxCarFov := utils.NewFieldOfVision(60, 25*math.Pi/180)

	var cars []*agt.Car
	var pedestrians []*agt.Pedestrian
	var agents []agt.Agent

	const (
		hitbox      = 10
		spawnMargin = 5   // espace libre entre deux hitbox
		discRadius  = 100 // rayon du disque à remplir

		spacing = 2*hitbox + spawnMargin // distance entre deux centres
		maxDist = discRadius - hitbox    // pour que les hitbox ne dépassent pas du disque
		steps   = discRadius / spacing   // nombre de pas de grille de chaque côté du centre
	)

	spawnCenter := graph.NewVec2f(450, 550)

	// on parcourt une grille et on ne garde que les points dans le disque
	var spawnPositions []graph.Vec2f
	for row := -steps; row <= steps; row++ {
		for col := -steps; col <= steps; col++ {
			dx := float32(col * spacing)
			dy := float32(row * spacing)

			if dx*dx+dy*dy > maxDist*maxDist {
				continue // hors du disque
			}

			spawnPositions = append(spawnPositions, spawnCenter.Add(graph.NewVec2f(dx, dy)))
		}
	}

	envC := make(chan com.EnvRequest)
	inboxes := []chan com.Order{}
	outboxes := []chan com.Report{}
	for i, pos := range spawnPositions {
		inboxes = append(inboxes, make(chan com.Order))
		outboxes = append(outboxes, make(chan com.Report))

		p := agt.NewPedestrian(i, pos, hitbox, 1, 3, 1, minPedestrianFov, maxPedestrianFov, inboxes[len(inboxes)-1], envC)
		p.SetItinary(pedChemin1)
		pedestrians = append(pedestrians, p)
	}
	fmt.Println("Nombre de piétons :", len(pedestrians))

	for _, p := range pedestrians {
		go p.Start()
		agents = append(agents, p)
	}

	var carNode []graph.Node
	carNode = append(carNode, *carN1)
	carNode = append(carNode, *carN2)
	carNode = append(carNode, *carN3)

	i := 0
	for _, node := range carNode {
		inboxes = append(inboxes, make(chan com.Order))
		outboxes = append(outboxes, make(chan com.Report))

		c := agt.NewCar(i, node.GetPose(), 15, 1, 7, 1, minCarFov, maxCarFov, inboxes[len(inboxes)-1], envC)
		c.SetGoal(carN5)

		agents = append(agents, c)
		cars = append(cars, c)

		go c.Start()
		i++
	}

	// Environment create with simulation
	e, err := s.CreateEnvironment(graph.NewVec2f(1000, 1000), agents, &pedestrianGr)
	if err != nil {
		log.Panic("CreateEnvironment failed: %v", err)
	}

	envMS := env.NewEnvMicroService(e, envC)
	envMS.Start()

	simuIn := make(chan com.SimuRequest)
	s.SetAgent(agents)
	simu.NewSimuMicroService(s, simuIn).Start()

	ask := func(reqType com.SimuRequestType, data any) com.SimuResponse {
		out := make(chan com.SimuResponse)
		simuIn <- *com.NewSimuRequest(reqType, out, data)
		return <-out
	}

	// Test ajout d'un mur Rond-point
	resp := ask(com.SIMU_AddRoundabout, com.AddRoundaboutParams{graph.NewVec2f(1200, 500), "assets/roundabout_4way.json"})
	if resp.Type != com.SimuObjectCreated {
		log.Printf("expected SimuObjectCreated for roundabout, got %v (%v)", resp.Type, resp.Data)
	}

	// Ajout d'un stop
	stop := s.PlaceRoadSignNear(graph.NewVec2f(200, 205), 10, "RoadSign.Stop")
	if stop == nil {
		log.Println("Stop not placed")
	}

	//s.PlaceRoadSignNear(graph.NewVec2f(200, 220), 10, "RoadSign.Stop")

	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("Start")

		for _ = range 100000 {
			//log.Println("Range :", i)

			e.Update(agents)
			//log.Println("Env update done")

			for i, ib := range inboxes {
				log.Println(i)
				ib <- com.NewOrder(com.Play, outboxes[i])
			}
			//log.Println("Orders sent")

			for _, ob := range outboxes {
				<-ob
			}
			//log.Println("Responses received")
			time.Sleep(5 * time.Millisecond)
		}

	}()

	game := gui.NewGame(s.GetGraph(), s.GetPedestrianGraph(), s.GetAgents, s.GetObjects, simuIn, envC)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
