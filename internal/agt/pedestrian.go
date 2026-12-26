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

func NewPedestrian(id int, pos, speed graph.Vec2f, fov utils.FieldOfVision, inbox chan com.Order, envChan chan com.EnvRequest) *Pedestrian {
	return &Pedestrian{BaseAgent: BaseAgent{id: id, pos: pos, speed: speed, fieldOfVision: fov, inBox: inbox, envChan: envChan}, state: PedestrianInitializing}
}

func (p *Pedestrian) waitForOrder() com.Order {
	order := <-p.inBox

	if order.Type == com.Play {
		return order
	} else {
		fmt.Println("Mauvais ordre, c'est pas bon")
		return order
	}
}

func (p *Pedestrian) Percept() {

	order := p.waitForOrder()

	log.Println("Pedestrian :", p.id, "Is Percepting")

	p.memory.Clear()
	p.updateAgentsAroundMeMemory()
	p.updateAgentsInMyFovMemory()
	p.updateObjectsAroundMeMemory()
	p.updateObjectsInMyFovMemory()
	p.memory.SetReportChan(order.Out)
}

func (p *Pedestrian) computePedestrianCorrection(nextPos graph.Vec2f, agents []Agent, seen map[int]struct{}) graph.Vec2f {
	correction := graph.NewVec2f(0, 0)

	for _, a := range agents {
		if _, ok := seen[a.GetId()]; !ok {
			seen[a.GetId()] = struct{}{} // mark as seen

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
	}

	return correction
}

func (p *Pedestrian) computeCorrection(nextPos graph.Vec2f) graph.Vec2f {
	correction := graph.NewVec2f(0, 0)

	agentsSeen := make(map[int]struct{})

	correction.Add(p.computePedestrianCorrection(nextPos, p.memory.agentsISee, agentsSeen))
	correction.Add(p.computePedestrianCorrection(nextPos, p.memory.agentsAroundMe, agentsSeen))

	return correction
}

func (p *Pedestrian) Deliberate() {
	log.Println("Pedestrian :", p.id, "Is Deliberating")

	nextPos := p.computeNextPosition()

	correction := p.computeCorrection(nextPos)
	nextPos = nextPos.Add(correction)

	p.memory.nextPos = nextPos
}

func (p *Pedestrian) Act() {
	log.Println("Pedestrian :", p.id, "Is Acting")
	p.pos = p.memory.nextPos

	p.memory.reportChan <- com.NewReport(com.Done)

}

func (p *Pedestrian) String() string {
	return fmt.Sprintf("Pieton[%s, state: %s]", p.BaseAgent.String(), p.state)
}
