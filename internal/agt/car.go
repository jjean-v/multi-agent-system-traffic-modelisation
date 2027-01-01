package agt

import (
	"fmt"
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
	nextPos := c.computeNextPosition()
	c.memory.nextPos = nextPos
}

func (c *Car) Act() {
	//log.Println("Car :", c.id, "Is Acting")
	c.pos = c.memory.nextPos
	c.memory.reportChan <- com.NewReport(com.Done)

}

func (c *Car) String() string {
	return fmt.Sprintf("Car[%s, state: %s]\r", c.BaseAgent.String(), c.state)
}
