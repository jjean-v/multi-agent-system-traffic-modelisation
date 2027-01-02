package agt

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"project/internal/com"
	"project/internal/graph"
	"project/internal/obj"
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

const (
	tickDuration   float32 = 1.0 / 30.0 // même dt que computeNextPosition
	stopDuration   float32 = 10         // secondes simulées à l'arrêt
	stopDistance   float32 = 20
	stopForgetDist float32 = 80 // doit être > rayon max du champ de vision
)

type Car struct {
	BaseAgent
	state CarState

	stopSign  obj.Object // stop en cours de traitement, nil sinon
	stopDone  bool       // true = arrêt déjà marqué à ce stop
	stopTimer float32    // temps passé à l'arrêt
}

func NewCar(
	id int,
	pos graph.Vec2f,
	hitbox int,
	minSpeed, maxSpeed, maxRotationForce float32,
	minFov, maxFov utils.FieldOfVision,
	inbox chan (com.Order),
	envChan chan com.EnvRequest) *Car {
	c := &Car{
		BaseAgent: BaseAgent{
			id:                id,
			pos:               pos,
			hitbox:            hitbox,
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
	order := c.waitForOrder()

	c.memory.Clear()
	c.updateAgentsAroundMeMemory()
	c.updateAgentsInMyFovMemory()
	c.updateObjectsAroundMeMemory()
	c.updateObjectsInMyFovMemory()
	c.memory.lastDirection = c.speed
	c.memory.SetReportChan(order.Out)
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
		c.state = Driving
		nextPos := c.computeNextPosition()

		correction := c.computeCorrection(nextPos)
		nextPos = nextPos.Add(correction)

		if c.state != Crash {
			nextPos = nextPos.Add(c.DetectObject(nextPos))
		}

		c.memory.nextPos = nextPos
		if c.itinary.IsEmpty() { // Il a atteint l'objectif
			c.goal = nil
		}
	}
}

func (c *Car) Act() {
	c.pos = c.memory.nextPos
	c.memory.reportChan <- com.NewReport(com.Done)
	fmt.Print("\n", c)
}

func (c *Car) String() string {
	return fmt.Sprintf("Car[%s, state: %s]\r", c.BaseAgent.String(), c.state)
}

func (c *Car) computeCorrection(nextPos graph.Vec2f) graph.Vec2f {
	correction := graph.NewVec2f(0, 0)

	for _, a := range c.memory.agentsISee {
		minDist := float32(c.hitbox + a.GetHitbox())
		diff := nextPos.Sub(a.GetPos())
		if diff.GetLengthSquared() < 3*minDist*minDist {
			if diff.GetLengthSquared() <= minDist*minDist { // Collision
				return c.CarCrash(nextPos)
			}
			if c.speed.GetLength() < 15 && diff.GetLength() < 1.5*minDist { // La voiture avance assez lentement pour pouvoir s'arrêter, et elle est proche de la voiture de devant
				correction = c.CarStop(nextPos)
			} else {
				c.CarFastBreak()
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

func (c *Car) CarSlowBreak() {
	c.state = Breaking
	c.speed = c.speed.Scale(0.98) // On réduit la vitesse
}

func (c *Car) CarFastBreak() {
	c.state = Breaking
	c.speed = c.speed.Scale(0.93)
}

func (c *Car) CarStop(nextPos graph.Vec2f) graph.Vec2f {
	correction := nextPos.Sub(c.GetPos()).Scale(-1) // arrêt total de la voiture
	c.state = CStop
	c.speed = c.memory.lastDirection
	return correction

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

func (c *Car) DetectObject(nextpos graph.Vec2f) graph.Vec2f {
	correction := graph.NewVec2f(0, 0)
	for _, o := range c.memory.objectsISee {
		tags := o.GetTags()
		if tags.HasTag("RoadSign.Stop") {
			c.noticeStop(o)

		} else if tags.HasTag("RoadSign.TrafficLight") {
			// On verra
		}
		return c.handleStop(nextpos)
	}
	return correction
}

func (c *Car) noticeStop(sign obj.Object) {
	if c.stopSign != nil && (!c.stopDone || c.stopSign.GetId() == sign.GetId()) {
		return
	}

	envAgentResp := c.askEnv(com.GET_ClosestArc)
	if envAgentResp.Type != com.ClosestArc {
		log.Println("Car :", c.id, "unexpected response type for get closest Car Arc")
		return
	}

	// Utilisation de du micro service pour obtenir l'id de l'arc sur lequel est l'objet
	out := make(chan com.EnvResponse)
	request := com.NewEnvRequest(1, com.GET_ClosestArc, out, BaseAgentSummary{sign.GetId(), sign.GetPos(), graph.NewVec2f(0, 0), utils.NewFieldOfVision(0, 0), 0})
	c.envChan <- *request
	envObjectResp := <-out

	if envObjectResp.Type != com.ClosestArc {
		log.Println("Car :", c.id, "unexpected response type for get closest Car Arc")
		return
	}

	if envAgentResp.Data != envObjectResp.Data {
		return
	}

	c.stopSign = sign
	c.stopDone = false
	c.stopTimer = 0
}

func (c *Car) handleStop(nextPos graph.Vec2f) graph.Vec2f {
	none := graph.NewVec2f(0, 0)
	if c.stopSign == nil {
		return none
	}

	toSign := c.stopSign.GetPos().Sub(c.GetPos())
	dist := toSign.GetLength()

	if c.stopDone {
		if dist > stopForgetDist {
			c.stopSign = nil
		}
		return none
	}

	if dist > stopForgetDist || c.speed.Dot(toSign) < 0 {
		c.stopSign = nil
		return none
	}

	// 1. Approche
	if dist >= stopDistance || c.speed.GetLength() >= 10 {
		c.CarSlowBreak()
		return none
	}

	// 2. Attente
	c.stopTimer += tickDuration
	if c.stopTimer < stopDuration {
		return c.CarStop(nextPos)
	}

	// 3. Départ
	c.stopDone = true
	return none
}
