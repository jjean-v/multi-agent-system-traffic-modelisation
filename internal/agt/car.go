package agt

import (
	"fmt"
	"log"
	"project/internal/com"
	"project/internal/graph"
	"project/internal/utils"
)

var prudent = &graph.Profile{Lambda: 30} // Temporaire

type CarState int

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

func NewCar(
	id int,
	pos graph.Vec2f,
	hitbox int,
	speed graph.Vec2f,
	minSpeed, maxSpeed, maxRotationForce float32,
	minFov, maxFov utils.FieldOfVision,
	fov utils.FieldOfVision,
	inbox chan (com.Order),
	envChan chan com.EnvRequest) *Car {
	c := &Car{
		BaseAgent: BaseAgent{
			id:                id,
			pos:               pos,
			hitbox:            hitbox,
			speed:             speed,
			minSpeed:          minSpeed,
			baseSpeed:         utils.Gaussian(minSpeed, maxSpeed),
			maxSpeed:          maxSpeed,
			maxRotationForce:  maxRotationForce,
			minFieldOfVision:  minFov,
			baseFieldOfVision: utils.GaussianFov(minFov, maxFov),
			maxFieldOfVision:  maxFov,

			inBox:   inbox,
			envChan: envChan,
		},
		state: CarInitializing}

	c.updatePerceptionByTemper() // remplit speedLimit et fieldOfVision
	return c
}

func (c *Car) Start() {
	for {
		c.Percept()
		c.Deliberate()
		c.Act()
	}
}

func (c *Car) Percept() {
	//log.Println("Car :", c.id, "Is Percepting")
	order := c.waitForOrder()

	c.memory.Clear()
	c.updateAgentsAroundMeMemory()
	c.updateAgentsInMyFovMemory()
	c.updateObjectsAroundMeMemory()
	c.updateObjectsInMyFovMemory()
	c.memory.SetReportChan(order.Out)
}

func (c *Car) Deliberate() {
	if c.goal == nil { // L'agent n'a rien à faire ou il est arrivé
		//c.speed = c.speed.Sub(c.speed) // Je ne pense pas il faut la mettre à 0 de cette manière car sinon il ne regarde plus dans la même direction

	} else if c.goal != nil && c.itinary.IsEmpty() { // Il a un objectif mais pas encore l'itinéraire
		log.Println("I have a goal but no itinary")
		c.memory.nextPos = c.pos
		envResp := c.askEnv(com.GET_ClosestCarNode)

		/*
			out := make(chan com.EnvResponse)
			request := com.NewEnvRequest(1, com.GET_ClosestCarNode, out, com.NewBaseAgentSummary(c.id, c.pos, c.speed, c.fieldOfVision))
			log.Println("envoi demande micro service")

			c.envChan <- *request
			envResp := <-out
		*/
		log.Println("Réponse reçue")

		if envResp.Type != com.ClosestCarNode {
			log.Println("Car :", c.id, "unexpected response type for get closest car Node")
			return
		}

		node_depart, ok := envResp.Data.(*graph.Node)
		if !ok {
			log.Println("Car :", c.id, "can't access to it's closest node")
			return
		}

		path, _, find := graph.FindPath(node_depart, c.goal, prudent)
		if !find {
			log.Println("No path found") // Voir ce qu'on fait, peut être supprimer le goal
		} else {
			c.SetItinary(path)
			log.Println("site itinary:", c.itinary.Size())
			return
		}
	} else if !c.itinary.IsEmpty() {
		nextPos := c.computeNextPosition()
		c.memory.nextPos = nextPos
	}

}

func (c *Car) Act() {
	//log.Println("Car :", c.id, "Is Acting")
	c.pos = c.memory.nextPos
}

func (c *Car) String() string {
	return fmt.Sprintf("Car[%s, state: %s]\r", c.BaseAgent.String(), c.state)
}
