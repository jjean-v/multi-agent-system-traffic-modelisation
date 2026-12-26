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

func NewPedestrian(id int, pos, speed graph.Vec2f, fov utils.FieldOfVision, inbox chan (com.Message), envChan chan com.EnvRequest) *Pedestrian {
	return &Pedestrian{BaseAgent: BaseAgent{id: id, pos: pos, speed: speed, fieldOfVision: fov, inBox: inbox, envChan: envChan}, state: PedestrianInitializing}
}

func (p *Pedestrian) Percept() {
	log.Println("Pedestrian :", p.id, "Is Percepting")

	p.memory.Clear()
	p.updateAgentsAroundMeMemory()
	p.updateAgentsInMyFovMemory()
	p.updateObjectsAroundMeMemory()
	p.updateObjectsInMyFovMemory()
}

func (p *Pedestrian) computeDirectionVec() graph.Vec2f {
	for !p.itinary.IsEmpty() {
		nextNode := p.itinary.Peek()
		r := float32(nextNode.GetRadius())
		diff := nextNode.GetPose().Sub(p.GetPos())

		if diff.GetLengthSquared() > r*r {
			direction, err := diff.GetNormalized()
			if err != nil {
				return graph.NewVec2f(0, 0)
			}
			return direction
		}

		p.itinary.Pop()
	}

	return graph.NewVec2f(0, 0) // no next node
}

func (p *Pedestrian) computeNextPosition() graph.Vec2f {
	dt := float32(1.0 / 30.0) // a changer mais je sais pas encire ou le mettre

	direction := p.computeDirectionVec()

	desired := direction.Scale(p.maxSpeed)

	steer := graph.ClampLength(desired.Sub(p.speed), p.maxForce) //change "petit à petit"
	p.acc = steer

	p.speed = graph.ClampLength(p.speed.Add(p.acc.Scale(dt)), p.maxSpeed)
	return p.pos.Add(p.speed.Scale(dt))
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
}

func (p *Pedestrian) String() string {
	return fmt.Sprintf("Pieton[%s, state: %s]", p.BaseAgent.String(), p.state)
}
