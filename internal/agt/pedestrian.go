package agt

import (
	"fmt"
	"log"
	"project/internal/com"
	"project/internal/graph"
	"project/internal/utils"
)

type PedestrianState int

const (
	Walking PedestrianState = iota
	PThinking
	PStop
	Dead
	PedestrianInitializing
)

var pedestrianStateName = map[PedestrianState]string{
	Walking:                "Walking",
	PThinking:              "Thinking",
	PStop:                  "Stop",
	Dead:                   "Dead",
	PedestrianInitializing: "Initializing",
}

func (ps PedestrianState) String() string {
	return pedestrianStateName[ps]
}

type Pedestrian struct {
	BaseAgent
	state PedestrianState
}

func NewPedestrian(id int, pos, speed graph.Vec2f, fov utils.FieldOfVision, envc chan (com.EnvRequest)) *Pedestrian {
	return &Pedestrian{BaseAgent: BaseAgent{id: id, pos: pos, speed: speed, fieldOfVision: fov, envChan: envc}, state: PedestrianInitializing}
}

func (p *Pedestrian) Percept() {
	log.Println("Pedestrian :", p.id, "Is Percepting")
}

func (p *Pedestrian) Deliberate() {
	log.Println("Pedestrian :", p.id, "Is Deliberating")
}

func (p *Pedestrian) Act() {
	log.Println("Pedestrian :", p.id, "Is Acting")
}

func (p *Pedestrian) String() string {
	return fmt.Sprintf("Pieton[%s, state: %s]", p.BaseAgent.String(), p.state)
}
