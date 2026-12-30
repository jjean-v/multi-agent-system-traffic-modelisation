package main

import (
	"fmt"
	"log"
	"project/internal/com"
	"project/internal/env"
	"project/internal/graph"
	"project/internal/gui"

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
	pedChemin1, _, _ := graph.FindPath(pedestrianN1, pedestrianN5, prudent)
	pedChemin2, _, _ := graph.FindPath(pedestrianN1, pedestrianN5, direct)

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

	carFov := utils.NewFieldOfVision(100, 35)
	pedestrianFov := utils.NewFieldOfVision(100, 35)

	var cars []*agt.Car
	var pedestrians []*agt.Pedestrian
	in := make(chan com.EnvRequest)

	car1 := agt.NewCar(1, carN1.GetPose(), graph.NewVec2f(0, 0), carFov, nil)
	car2 := agt.NewCar(2, carN3.GetPose(), graph.NewVec2f(0, 0), carFov, in)
	car3 := agt.NewCar(3, carN5.GetPose(), graph.NewVec2f(0, 0), carFov, nil, in)
	car4 := agt.NewCar(4, carN4.GetPose(), graph.NewVec2f(0, 0), carFov, nil, in)

	cars = append(cars, car1)
	cars = append(cars, car2)
	cars = append(cars, car3)
	cars = append(cars, car4)

	pedestrians = append(pedestrians, agt.NewPedestrian(0, pedestrianN1.GetPose(), graph.NewVec2f(0, 0), pedestrianFov, nil, nil))
	pedestrians = append(pedestrians, agt.NewPedestrian(1, pedestrianN2.GetPose(), graph.NewVec2f(0, 0), pedestrianFov, nil, nil))
	pedestrians = append(pedestrians, agt.NewPedestrian(2, pedestrianN3.GetPose(), graph.NewVec2f(0, 0), pedestrianFov, nil, nil))
	var agents []agt.Agent
	agents = append(agents, car1)

	e, err := env.NewEnvironment(graph.NewVec2f(4000, 4000), agents, nil, nil, &carGr, nil)
	if err != nil {
		log.Fatal(err)
	}
	e.Init()

	env.NewEnvMicroService(e, in).Start()

	game := gui.NewGame(&carGr, &pedestrianGr, cars, pedestrians)
	game.SetEnvChannel(in)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
