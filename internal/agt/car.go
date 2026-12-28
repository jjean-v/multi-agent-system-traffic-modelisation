package agt

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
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

func NewCar(id int, pos, speed graph.Vec2f, fov utils.FieldOfVision, inbox chan (com.Message), envChan chan com.EnvRequest) *Car {
	c := Car{BaseAgent: BaseAgent{id: id, pos: pos, speed: speed, fieldOfVision: fov, inBox: inbox, envChan: envChan}, state: CarInitializing}
	c.hitbox = 22
	c.maxSpeed = 40
	c.maxForce = 120
	c.confortZone = 0
	return &c
}

func (c *Car) Percept() {
	//log.Println("Car :", c.id, "Is Percepting")

	c.memory.Clear()
	c.updateAgentsAroundMeMemory()
	c.updateAgentsInMyFovMemory()
	c.updateObjectsAroundMeMemory()
	c.updateObjectsInMyFovMemory()
}

func (c *Car) Deliberate() {
	if c.state == Crash {
		c.memory.nextPos = c.pos
		return
	}

	if c.goal == nil { // L'agent n'a rien à faire ou il est arrivé
		c.memory.nextPos = c.pos
	} else if c.goal != nil && c.itinary.IsEmpty() { // Il a un objectif mais pas encore l'itinéraire
		c.memory.nextPos = c.pos
		path := c.CreateItinary()
		c.SetItinary(path)
	} else if !c.itinary.IsEmpty() {
		nextPos := c.computeNextPosition()
		correction := c.computeCorrection(nextPos)

		nextPos = nextPos.Add(correction)
		c.memory.nextPos = nextPos
		if c.itinary.IsEmpty() { // Il a atteint l'objectif
			c.goal = nil // Surement le faire disparaitre

		}
	}

}

func (c *Car) Act() {
	//log.Println("Car :", c.id, "Is Acting")
	c.pos = c.memory.nextPos
}

func (c *Car) String() string {
	return fmt.Sprintf("Car[%s, state: %s]\r", c.BaseAgent.String(), c.state)
}

func (c *Car) computeCorrection(nextPos graph.Vec2f) graph.Vec2f {
	correction := graph.NewVec2f(0, 0)

	for _, a := range c.memory.agentsISee {
		minDist := float32(c.hitbox + a.GetHitbox())
		diff := nextPos.Sub(a.GetPos())
		if c.GetId() == 3 {
			log.Printf("\nAgent %d see agent: %d\n", c.GetId(), a.GetId())
		}

		if diff.GetLengthSquared() < 3*minDist*minDist {
			if diff.GetLengthSquared() <= minDist*minDist { // Collision
				return c.CarCrash(nextPos)
			}

			c.CarBreak()
			if c.speed.GetLength() < 15 && diff.GetLength() < 1.2*minDist { // La voiture avance assez lentement pour pouvoir s'arrêter, et elle est proche de la voiture de devant
				correction = nextPos.Sub(c.GetPos()).Scale(-1) // arrêt total de la voiture
				c.state = CStop
			}
			return correction
		}

	}

	return correction
}

func (c *Car) CarCrash(nextPos graph.Vec2f) graph.Vec2f {
	c.state = Crash
	correction := nextPos.Sub(c.GetPos()).Scale(-1) // arrêt total de la voiture
	angle := rand.Float64() * 2 * math.Pi           // angle aléatoire que va prendre la voiture
	c.speed = graph.NewVec2f(float32(math.Cos(angle)), float32(math.Sin(angle)))
	return correction
}

func (c *Car) CarBreak() {
	c.state = Breaking
	c.speed = c.speed.Scale(0.9) // On réduit la vitesse
}

func (c *Car) CreateItinary() []*graph.Node {

	envResp := c.askEnv(com.GET_ClosestCarNode)
	if envResp.Type != com.ClosestCarNode {
		log.Println("Car :", c.id, "unexpected response type for get closest car Node")
		return nil
	}

	node_depart, ok := envResp.Data.(*graph.Node)
	if !ok {
		log.Println("Car :", c.id, "can't access to it's closest node")
		return nil
	}

	path, _, find := graph.FindPath(node_depart, c.goal, prudent)
	if !find {
		log.Println("No path found") // Voir ce qu'on fait, peut être supprimer le goal
		return nil
	}
	return path
}
