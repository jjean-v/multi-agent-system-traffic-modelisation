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
	c.maxSpeed = 80
	c.maxForce = 120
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
	if c.goal == nil { // L'agent n'a rien à faire ou il est arrivé
		//c.speed = c.speed.Sub(c.speed) // Je ne pense pas il faut la mettre à 0 de cette manière car sinon il ne regarde plus dans la même direction

	} else if c.goal != nil && c.itinary.IsEmpty() { // Il a un objectif mais pas encore l'itinéraire
		log.Println("I have a goal but no itinary")
		c.memory.nextPos = c.pos
		envResp := c.askEnv(com.GET_ClosestCarNode)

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
		correction := c.computeCorrectionv2(nextPos)

		nextPos = nextPos.Add(correction)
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

func (p *Car) computeCorrection(nextPos graph.Vec2f) graph.Vec2f {
	correction := graph.NewVec2f(0, 0)

	for _, a := range p.memory.agentsISee {
		minDist := float32(p.hitbox + a.GetHitbox())
		diff := nextPos.Sub(a.GetPos())

		if diff.GetLengthSquared() >= minDist*minDist {
			continue
		}

		pushDir, err := diff.GetNormalized()
		if err != nil {
			angle := rand.Float64() * 2 * math.Pi
			pushDir = graph.NewVec2f(float32(math.Cos(angle)), float32(math.Sin(angle)))
		}

		overlap := minDist - diff.GetLength()
		correction = correction.Add(pushDir.Scale(overlap))
	}

	return correction
}

func (c *Car) computeCorrectionv2(nextPos graph.Vec2f) graph.Vec2f {
	dt := float32(1.0 / 30.0) // a changer mais je sais pas encire ou le mettre

	correction := graph.NewVec2f(0, 0)

	for _, a := range c.memory.agentsISee {
		minDist := float32(c.hitbox + a.GetHitbox())
		diff := nextPos.Sub(a.GetPos())

		if diff.GetLengthSquared() < 2*minDist*minDist {

			/*
				pushDir, err := diff.GetNormalized()
				if err != nil {
					angle := rand.Float64() * 2 * math.Pi
					pushDir = graph.NewVec2f(float32(math.Cos(angle)), float32(math.Sin(angle)))
				}

				overlap := minDist - diff.GetLength()
				correction = correction.Add(pushDir.Scale(overlap))
			*/
			if diff.GetLengthSquared() < minDist*minDist { // Collision
				c.speed = c.speed.Sub(c.speed)
				c.state = Crash
			}

			c.speed = c.speed.Scale(0.9) // On réduit la vitesse

			if c.speed.GetLength() < 10 { // La voiture avance assez lentement pour pouvoir s'arrêter
				correction = nextPos.Sub(c.GetPos()).Scale(-1) // arrêt total de la voiture
			} else {
				correction = c.speed.Scale(0.5).Scale(-dt) // Freinage: 0,5 est choisi arbitrairement, à fine tuner
			}

			return correction
		}

	}

	return correction
}
