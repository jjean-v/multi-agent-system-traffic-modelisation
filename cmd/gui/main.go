package main

import (
	"fmt"
	"log"
	"project/internal/com"
	"project/internal/env"
	"project/internal/graph"
	"project/internal/gui"
	"project/internal/obj"
	"time"

	"project/internal/agt"
	"project/internal/utils"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {

	// Create Graph for A* algorithm
	carGr := graph.NewGraph()
	carN1 := carGr.CreateNode(100, 200, 20)
	carN2 := carGr.CreateNode(250, 200, 20)
	carN3 := carGr.CreateNode(300, 300, 20)
	carN4 := carGr.CreateNode(400, 400, 20)
	carN5 := carGr.CreateNode(500, 400, 20)

	pedestrianGr := graph.NewGraph()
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

	carGr.AddConnection(carN1.GetId(), carN2.GetId())
	carGr.AddConnection(carN2.GetId(), carN3.GetId())
	carGr.AddConnection(carN3.GetId(), carN4.GetId())
	carGr.AddConnection(carN4.GetId(), carN5.GetId())
	carGr.AddConnection(carN3.GetId(), carN5.GetId())
	carGr.AddConnection(carN5.GetId(), carN2.GetId())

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
		if arc.GetNextNode().GetId() == pedestrianN5.GetId() {
			arc.SetRule(&rulecautious)
		} else {
			arc.SetRule(&rulesafe)
		}
	}

	// Create Profile
	prudent := &graph.Profile{Lambda: 30}
	direct := &graph.Profile{Lambda: 1}

	// Launch A* algorithm
	carChemin1, _, _ := graph.FindPath(carN1, carN5, prudent)
	carChemin2, _, _ := graph.FindPath(carN1, carN5, direct)
	pedChemin1, _, _ := graph.FindPath(pedestrianN1, pedestrianN14, prudent)
	pedChemin2, _, _ := graph.FindPath(pedestrianN1, pedestrianN14, direct)

	//Print Result
	fmt.Println("Chemin Safe (Car)")
	for _, node := range carChemin1 {
		fmt.Print("->", node.GetId())
	}
	fmt.Println()

	fmt.Println("Chemin dangereux (Car)")
	for _, node := range carChemin2 {
		fmt.Print("->", node.GetId())
	}
	fmt.Println()

	fmt.Println("Chemin Safe (Pedestrian)")
	for _, node := range pedChemin1 {
		fmt.Print("->", node.GetId())
	}
	fmt.Println()

	fmt.Println("Chemin dangereux (Pedestrian)")
	for _, node := range pedChemin2 {
		fmt.Print("->", node.GetId())
	}
	fmt.Println()

	//Gui Interface

	ebiten.SetWindowSize(gui.ScreenW, gui.ScreenH)
	ebiten.SetWindowTitle("IA04 simulation rond point BF")

	// carFov := utils.NewFieldOfVision(3, 35)
	minPedestrianFov := utils.NewFieldOfVision(30, 15)
	maxPedestrianFov := utils.NewFieldOfVision(60, 35)

	var cars []*agt.Car
	var pedestrians []*agt.Pedestrian
	var agents []agt.Agent

	// cars = append(cars, agt.NewCar(0, carN1.GetPose(), graph.NewVec2f(0, 0), carFov, nil))
	// cars = append(cars, agt.NewCar(0, carN2.GetPose(), graph.NewVec2f(0, 0), carFov, nil))
	// cars = append(cars, agt.NewCar(0, carN3.GetPose(), graph.NewVec2f(0, 0), carFov, nil))
	// cars = append(cars, agt.NewCar(0, carN4.GetPose(), graph.NewVec2f(0, 0), carFov, nil))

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

		p := agt.NewPedestrian(i, pos, hitbox, 1, 7, 1, minPedestrianFov, maxPedestrianFov, inboxes[len(inboxes)-1], envC)
		p.SetItinary(pedChemin1)
		pedestrians = append(pedestrians, p)
	}
	fmt.Println("Nombre de piétons :", len(pedestrians))

	for _, p := range pedestrians {
		go p.Start()
		agents = append(agents, p)
	}

	e, err := env.NewEnvironment(graph.NewVec2f(1000, 1000), agents, []obj.Object{}, &pedestrianGr, &carGr)
	if err != nil {
		fmt.Println("C'est le caca")
	}

	envMS := env.NewEnvMicroService(e, envC)
	envMS.Start()

	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("Start")

		for i := range 100000 {
			log.Println("Range :", i)

			e.Update(agents)
			log.Println("Env update done")

			for i, ib := range inboxes {
				log.Println(i)
				ib <- com.NewOrder(com.Play, outboxes[i])
			}
			log.Println("Orders sent")

			for _, ob := range outboxes {
				<-ob
			}
			log.Println("Responses received")
		}

	}()

	game := gui.NewGame(&carGr, &pedestrianGr, cars, pedestrians)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
