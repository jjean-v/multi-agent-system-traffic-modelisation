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

const (
	hurrySpeedFactor = 1.5
	hurryAngleFactor = 0.8 // pressé (regarde moins sur les côtés)

	phoneSpeedFactor  = 0.7
	phoneRadiusFactor = 0.4 // téléphone (voit beaucoup moins loin)
	phoneAngleFactor  = 0.5 // téléphone (regarde moins sur les côtés)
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

func NewPedestrian(
	id int,
	pos graph.Vec2f,
	hitbox int,
	minSpeed, maxSpeed, maxRotationForce float32,
	minFov, maxFov utils.FieldOfVision,
	inbox chan com.Order,
	envChan chan com.EnvRequest,
) *Pedestrian {
	p := &Pedestrian{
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
		state: PedestrianInitializing,
	}

	p.updatePerceptionByTemper() // remplit speedLimit et fieldOfVision
	return p
}

func (p *Pedestrian) Start() {
	for {
		p.Percept()
		p.Deliberate()
		p.Act()
	}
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

func (p *Pedestrian) updatePerceptionByTemper() {
	limit := p.baseSpeed
	fov := p.baseFieldOfVision

	if p.inAHurry {
		limit *= hurrySpeedFactor
		fov = fov.Scaled(1, hurryAngleFactor)
	}

	if p.phone {
		limit *= phoneSpeedFactor
		fov = fov.Scaled(phoneRadiusFactor, phoneAngleFactor)
	}

	p.speedLimit = min(max(limit, p.minSpeed), p.maxSpeed)
	p.fieldOfVision = fov.Clamped(p.minFieldOfVision, p.maxFieldOfVision)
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

func (p *Pedestrian) computePedestrianCorrection(nextPos graph.Vec2f, agents []BaseAgentSummary, seen map[int]struct{}) graph.Vec2f {
	correction := graph.NewVec2f(0, 0)

	for _, a := range agents {

		if _, ok := seen[a.GetId()]; !ok {
			seen[a.GetId()] = struct{}{} // mark as seen

			minDist := float32(p.GetHitbox() + a.GetHitbox())
			diff := nextPos.Sub(a.GetPos())

			if diff.GetLengthSquared() >= minDist*minDist {
				continue
			}

			pushDir, err := diff.GetNormalized()
			if err != nil {
				angle := rand.Float64() * 2 * math.Pi
				pushDir = graph.NewVec2f(float32(math.Cos(angle)), float32(math.Sin(angle)))
			}

			halfOverlap := 0.5 * (minDist - diff.GetLength())
			correction = correction.Add(pushDir.Scale(halfOverlap))
		}
	}

	return correction
}

func (p *Pedestrian) computeCorrection(nextPos graph.Vec2f) graph.Vec2f {
	correction := graph.NewVec2f(0, 0)

	agentsSeen := make(map[int]struct{})

	correction = correction.Add(p.computePedestrianCorrection(nextPos, p.memory.agentsISee, agentsSeen))
	correction = correction.Add(p.computePedestrianCorrection(nextPos, p.memory.agentsAroundMe, agentsSeen))

	return correction
}

func (p *Pedestrian) Deliberate() {
	log.Println("Pedestrian :", p.id, "Is Deliberating")

	nextPos := p.computeNextPosition()

	secondCorrection := p.computeCorrection(nextPos)
	nextPos = nextPos.Add(secondCorrection)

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
