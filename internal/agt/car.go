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

var goal = graph.NewVec2f(1000, 650)     // Temporaire
var prudent = &graph.Profile{Lambda: 30} // Temporaire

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

func NewCar(id int, pos, speed graph.Vec2f, fov utils.FieldOfVision, envc chan (com.EnvRequest)) *Car {
	return &Car{BaseAgent: BaseAgent{id: id, pos: pos, speed: speed, fieldOfVision: fov, envChan: envc}, state: CarInitializing}
}

func (c *Car) Percept() {
	log.Println("Car :", c.id, "Is Percepting")
}

/*
func (c *Car) Deliberate() {

	if c.speed.EqualZero() {
		c.ComputeSpeedVec(goal) // juste pour l'exemple
	} else {
		c.Move(goal)
	}
}
*/

func (c *Car) Deliberate() {
	if c.goal == nil { // L'agent n'a rien à faire ou il est arrivé
		//c.speed = c.speed.Sub(c.speed) // Je ne pense pas il faut la mettre à 0 de cette manière car sinon il ne regarde plus dans la même direction

	} else if c.goal != nil && c.itinary.IsEmpty() { // Il a un objectif mais pas encore l'itinéraire
		log.Println("I have a goal but no itinary")
		out := make(chan com.EnvResponse)
		request := com.NewEnvRequest(10, com.GET_ClosestCarNode, out, com.NewBaseAgentSummary(c.id, c.pos, c.speed, c.fieldOfVision))
		log.Println("envoi demande micro service")

		c.envChan <- *request
		result := <-out

		log.Println("reponse du micro service reçu")
		if result.Type != com.ClosestCarNode {
			log.Println("Mauvais type")
			return
		}

		node_depart := result.Data.(*graph.Node)
		log.Println("node depart:", node_depart.GetId())

		path, _, find := graph.FindPath(node_depart, c.goal, prudent)

		if !find {
			log.Println("No path found") // Voir ce qu'on fait, peut être supprimer le goal
		} else {
			c.SetItinary(path)
			log.Println("site itinary:", c.itinary.Size())
			return
		}

	} else if !c.itinary.IsEmpty() && c.speed.EqualZero() { // L'agent n'est pas encore arrivé à destination et a une vitesse nul, il a donc réussi son premier objectif
		log.Println("I have an itinary but speed equal 0")
		value, _ := c.itinary.Pop()
		log.Println("Pop : node id ", value.GetId())
		if !c.itinary.IsEmpty() {
			c.ComputeSpeedVec(c.itinary.Peek().GetPose())
		} else {
			log.Println("goal atteint")
			c.goal = nil
		}
	} else if !c.itinary.IsEmpty() {
		c.Move(c.itinary.Peek().GetPose())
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
	if dNorme <= epsilon { // Il est arrivé à son objectif
		c.speed = c.speed.Sub(c.speed)
	} else if dNorme > s*tick { // Pour éviter de "traverser l'objectif"
		c.pos = c.pos.Add(c.speed.Scale(tick)) // Sinon avance
	}
}
