package agt

import (
	"fmt"
	"math"
	"math/rand/v2"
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

func NewPedestrian(id int, pos, speed graph.Vec2f, fov utils.FieldOfVision, inbox chan (com.Message), envChan chan com.EnvRequest) *Pedestrian {
	pedestrian := Pedestrian{BaseAgent: BaseAgent{id: id, pos: pos, speed: speed, fieldOfVision: fov, inBox: inbox, envChan: envChan}, state: PedestrianInitializing}
	pedestrian.hitbox = 15
	return &pedestrian
}

func (p *Pedestrian) Percept() {
	// log.Println("Pedestrian :", p.id, "Is Percepting")

	p.memory.Clear()
	p.updateAgentsAroundMeMemory()
	p.updateAgentsInMyFovMemory()
	p.updateObjectsAroundMeMemory()
	p.updateObjectsInMyFovMemory()
}

func (p *Pedestrian) computeCorrection(nextPos graph.Vec2f) graph.Vec2f {
	correction := graph.NewVec2f(0, 0)

	for _, a := range p.memory.agentsAroundMe {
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

func (p *Pedestrian) Deliberate() {
	// log.Println("Pedestrian :", p.id, "Is Deliberating")

	nextPos := p.computeNextPosition()

	correction := p.computeCorrection(nextPos)
	nextPos = nextPos.Add(correction)

	p.memory.nextPos = nextPos
}

func (p *Pedestrian) Act() {
	// log.Println("Pedestrian :", p.id, "Is Acting")
	p.pos = p.memory.nextPos
}

func (p *Pedestrian) String() string {
	return fmt.Sprintf("Pieton[%s, state: %s]", p.BaseAgent.String(), p.state)
}
