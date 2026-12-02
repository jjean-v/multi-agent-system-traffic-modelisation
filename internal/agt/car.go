package agt

import (
	"fmt"
	"log"
	"project/internal/com"
	"project/internal/graph"
	"project/internal/utils"
)

type CarState int

const tick = 1 // vitesse de mouvement, à calé sur le framerate d'ebiten (1/60)
const s = 1    //Vitesse de l'agent, sera défini ensuite par l'accélération

var goal = graph.NewVec2f(15, 10) // Temporaire

const (
	Driving CarState = iota
	Breaking
	CStop
	Crash
	CThinking
	CarInitializing
)

var carStateName = map[CarState]string{
	Driving:         "Driving",
	Breaking:        "Breaking",
	CStop:           "Stop",
	Crash:           "Crash",
	CThinking:       "Thinking",
	CarInitializing: "Initializing",
}

func (cs CarState) String() string {
	return carStateName[cs]
}

type Car struct {
	BaseAgent
	state CarState
}

func NewCar(id int, pos, speed graph.Vec2f, fov utils.FieldOfVision, inbox chan (com.Message)) *Car {
	return &Car{BaseAgent: BaseAgent{id: id, pos: pos, speed: speed, fieldOfVision: fov, inBox: inbox}, state: CarInitializing}
}

func (c *Car) Percept() {
	log.Println("Car :", c.id, "Is Percepting")
}

func (c *Car) Deliberate() {
	//log.Println("Car :", c.id, "Is Deliberating")
	if c.goal == nil || c.itinary.IsEmpty() || c.pos.AlmostEqualTo(c.goal.GetPose()) { // L'agent n'a rien à faire ou il est arrivé
		c.speed = c.speed.Sub(c.speed)
	}
	if !c.itinary.IsEmpty() {
		c.ComputeSpeedVec(goal) // juste pour l'exemple

	} else {
		c.Move(goal)
	}
}

func (c *Car) Act() {
	log.Println("Car :", c.id, "Is Acting")
}

func (c *Car) String() string {
	return fmt.Sprintf("Car[%s, state: %s]\r", c.BaseAgent.String(), c.state)
}

func (c *Car) ComputeSpeedVec(goal graph.Vec2f) {
	distance_goal := goal.Sub(c.pos)
	dNorme := distance_goal.GetLength()
	unitary_vect := distance_goal.Scale(1 / dNorme)
	c.speed = unitary_vect.Scale(float32(s))
}

func (c *Car) Move(goal graph.Vec2f) {
	var epsilon float32 = 1 // à fine tuner
	distance_goal := goal.Sub(c.pos)
	dNorme := distance_goal.GetLength()

	if dNorme < epsilon { // Il est arrivé à son objectif
		c.speed = c.speed.Sub(c.speed)
	} else if dNorme > s*tick { // Pour éviter de "traverser l'objectif"
		c.pos = c.pos.Add(c.speed.Scale(tick)) // Sinon avance
	}
}
