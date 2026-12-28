package main

import (
	"fmt"
	"log"
	"math"
	"project/internal/com"
	"project/internal/env"
	"project/internal/graph"
	"project/internal/gui"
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
	carN3 := carGr.CreateNode(350, 300, 20)
	carN4 := carGr.CreateNode(100, 400, 20)
	carN5 := carGr.CreateNode(500, 400, 20)
	carN6 := carGr.CreateNode(900, 600, 20)
	carN7 := carGr.CreateNode(500, 500, 20)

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
	carGr.AddConnection(carN5.GetId(), carN7.GetId())
	carGr.AddConnection(carN7.GetId(), carN6.GetId())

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

	//Gui Interface

	ebiten.SetWindowSize(gui.ScreenW, gui.ScreenH)
	ebiten.SetWindowTitle("IA04 simulation rond point BF")

	carFov := utils.NewFieldOfVision(200, 35*math.Pi/180)
	pedestrianFov := utils.NewFieldOfVision(20, 80)

	var cars []*agt.Car
	var pedestrians []*agt.Pedestrian
	var agents []agt.Agent

	in := make(chan com.EnvRequest)

	car1 := agt.NewCar(1, carN1.GetPose(), graph.NewVec2f(0, 0), carFov, nil, nil)
	car2 := agt.NewCar(2, carN3.GetPose(), graph.NewVec2f(0, 0), carFov, nil, in)
	car3 := agt.NewCar(3, carN5.GetPose(), graph.NewVec2f(0, 0), carFov, nil, in)
	car4 := agt.NewCar(4, carN4.GetPose(), graph.NewVec2f(0, 0), carFov, nil, in)

	cars = append(cars, car1)
	cars = append(cars, car2)
	cars = append(cars, car3)
	cars = append(cars, car4)

	agents = append(agents, car1)
	agents = append(agents, car2)
	agents = append(agents, car3)
	agents = append(agents, car4)

	pedestrians = append(pedestrians, agt.NewPedestrian(0, pedestrianN1.GetPose(), graph.NewVec2f(0, 0), pedestrianFov, nil, nil))
	pedestrians = append(pedestrians, agt.NewPedestrian(0, pedestrianN2.GetPose(), graph.NewVec2f(0, 0), pedestrianFov, nil, nil))
	pedestrians = append(pedestrians, agt.NewPedestrian(0, pedestrianN3.GetPose(), graph.NewVec2f(0, 0), pedestrianFov, nil, nil))

	car4.SetGoal(carN6)
	car3.SetGoal(carN6)
	car2.SetGoal(carN6)
	car3.SetMaxSpeed(20)
	car2.SetMaxSpeed(30)
	car4.SetMaxSpeed(40)

	// Instancation Env

	e, err := env.NewEnvironment(graph.NewVec2f(4000, 4000), agents, nil, nil, &carGr, nil)
	if err != nil {
		log.Fatal(err)
	}
	e.Init()

	env.NewEnvMicroService(e, in).Start()

	// Simu
	var simu []agt.Agent
	simu = append(simu, car2)
	simu = append(simu, car3)
	simu = append(simu, car4)

	go func() {
		time.Sleep(2 * time.Second)

		for range 2000 {
			for _, a := range simu {

				a.Percept()
				a.Deliberate()
				a.Act()
				fmt.Print(a)
				time.Sleep(10 * time.Millisecond)
			}
		}

	}()

	// Start of the game

	game := gui.NewGame(&carGr, &pedestrianGr, cars, pedestrians)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
