package agt

import (
	"fmt"
	"log"
	"project/internal/com"
	"project/internal/graph"
	"project/internal/obj"
	"project/internal/utils"
)

type Agent interface {
	Start()
	Percept()
	Deliberate()
	Act()
	GetId() int
	GetPos() graph.Vec2f
	GetSpeed() graph.Vec2f
	GetHitbox() int
	GetFieldOfVision() utils.FieldOfVision
	GetItinary() utils.Stack[*graph.Node]
	GetPatience() graph.Profile
	SetItinary(travel []*graph.Node)
	SetPatience(profile graph.Profile)
	SetGoal(goal *graph.Node)
	String() string
	GetSummary() BaseAgentSummary
	askEnv(requestType com.RequestType) com.EnvResponse
	updateAgentsAroundMeMemory()
	updateAgentsInMyFovMemory()
	updateObjectsAroundMeMemory()
	updateObjectsInMyFovMemory()
	computeDirectionVec() graph.Vec2f
	computeNextPosition() graph.Vec2f
	updatePerceptionByTemper()
}

type BaseAgent struct {
	id int

	pos graph.Vec2f

	speed      graph.Vec2f //vecteur vitesse
	speedLimit float32     // dynamique , recalculée par updateTemper
	minSpeed   float32     //cst
	baseSpeed  float32     //cst
	maxSpeed   float32     //cst

	acc graph.Vec2f

	baseRotationForce float32
	maxRotationForce  float32

	phone    bool
	inAHurry bool
	patience graph.Profile // Valeur qui diminue plus l'agent est pressé -> L'agent prendra des chemins plus risqué

	itinary utils.Stack[*graph.Node]

	hitbox      int
	confortZone int

	fieldOfVision     utils.FieldOfVision // dynamique, recalculé par updateTemper
	minFieldOfVision  utils.FieldOfVision //cst
	baseFieldOfVision utils.FieldOfVision //cst
	maxFieldOfVision  utils.FieldOfVision //cst

	goal *graph.Node //c'est un point of interest normalement, j'en ai pas besoin pour faire env

	memory Memory

	inBox   <-chan com.Order
	envChan chan com.EnvRequest
}

// Méthodes communes
func (b *BaseAgent) GetId() int {
	return b.id
}

func (b *BaseAgent) GetPos() graph.Vec2f {
	return b.pos
}

func (b *BaseAgent) GetSpeed() graph.Vec2f {
	return b.speed
}

func (b *BaseAgent) GetHitbox() int {
	return b.hitbox
}

func (b *BaseAgent) GetFieldOfVision() utils.FieldOfVision {
	return b.fieldOfVision
}

func (b *BaseAgent) GetItinary() utils.Stack[*graph.Node] {
	return b.itinary
}

func (b *BaseAgent) GetPatience() graph.Profile {
	return b.patience
}

func (b *BaseAgent) SetItinary(travel []*graph.Node) {
	b.itinary.ListToStack(travel)
}

func (b *BaseAgent) SetPatience(profile graph.Profile) {
	b.patience = profile
}

func (b *BaseAgent) SetGoal(goal *graph.Node) {
	b.goal = goal
}

// Appelé quand on utilies fmt.println(b)
func (b *BaseAgent) String() string {
	goal := "none"
	if b.goal != nil {
		goal = fmt.Sprint(b.goal.GetId())
	}
	return fmt.Sprintf("ID: %d, Pos: (%.2f,%.2f), Speed: (%.2f,%.2f), On a phone: %t, In a Hurry: %t, goal: %s",
		b.id, b.pos.GetX(), b.pos.GetY(), b.speed.GetX(), b.speed.GetY(), b.phone, b.inAHurry, goal)
}

func (b *BaseAgent) GetSummary() BaseAgentSummary {
	return NewBaseAgentSummary(b.id, b.pos, b.speed, b.fieldOfVision, b.hitbox)
}

func (b *BaseAgent) askEnv(requestType com.RequestType) com.EnvResponse {
	out := make(chan com.EnvResponse)
	request := com.NewEnvRequest(1, requestType, out, b.GetSummary())
	b.envChan <- *request
	return <-out
}

func (b *BaseAgent) updateAgentsAroundMeMemory() {
	envResp := b.askEnv(com.GET_AgentsAroundMe)

	if envResp.Type != com.AgentsAroundMe {
		log.Println("Agent :", b.id, "unexpected response type for agents around it")
		return
	}
	bAS, ok := envResp.Data.([]BaseAgentSummary)
	if !ok {
		log.Println("Agent :", b.id, "can't percept agents around it")
		return
	}
	b.memory.SetAgentsAroundMe(bAS)
}

func (b *BaseAgent) updateAgentsInMyFovMemory() {
	envResp := b.askEnv(com.GET_AgentsInMyFov)
	if envResp.Type != com.AgentsInMyFov {
		log.Println("Agent :", b.id, "unexpected response type for agents in its FOV")
		return
	}
	bAS, ok := envResp.Data.([]BaseAgentSummary)
	if !ok {
		log.Println("Agent :", b.id, "can't percept agents in its FOV")
		return
	}
	b.memory.SetAgentsISee(bAS)
}

func (b *BaseAgent) updateObjectsAroundMeMemory() {
	envResp := b.askEnv(com.GET_ObjectsAroundMe)
	if envResp.Type != com.ObjectsAroundMe {
		log.Println("Agent :", b.id, "unexpected response type for objects around it")
		return
	}
	objects, ok := envResp.Data.([]obj.Object)
	if !ok {
		log.Println("Agent :", b.id, "can't percept objects around it")
		return
	}
	b.memory.SetObjectsAroundMe(objects)
}

func (b *BaseAgent) updateObjectsInMyFovMemory() {
	envResp := b.askEnv(com.GET_ObjectsInMyFov)
	if envResp.Type != com.ObjectsInMyFov {
		log.Println("Agent :", b.id, "unexpected response type for objects in its FOV")
		return
	}
	objects, ok := envResp.Data.([]obj.Object)
	if !ok {
		log.Println("Agent :", b.id, "can't percept objects in its FOV")
		return
	}
	b.memory.SetObjectsISee(objects)
}

func (b *BaseAgent) computeDirectionVec() graph.Vec2f {
	for !b.itinary.IsEmpty() {
		nextNode := b.itinary.Peek()
		r := float32(nextNode.GetRadius())
		diff := nextNode.GetPose().Sub(b.GetPos())

		if diff.GetLengthSquared() > r*r {
			direction, err := diff.GetNormalized()
			if err != nil {
				return graph.NewVec2f(0, 0)
			}
			return direction
		}

		b.itinary.Pop()
	}

	return graph.NewVec2f(0, 0) // no next node
}

func (b *BaseAgent) computeNextPosition() graph.Vec2f {
	dt := float32(1.0 / 30.0) // a changer mais je sais pas encire ou le mettre

	direction := b.computeDirectionVec()

	desired := direction.Scale(b.maxSpeed)

	steer := graph.ClampLength(desired.Sub(b.speed), b.maxRotationForce) //change "petit à petit"
	b.acc = steer

	b.speed = graph.ClampLength(b.speed.Add(b.acc.Scale(dt)), b.maxSpeed)
	return b.GetPos().Add(b.speed.Scale(dt))
}

func (b *BaseAgent) waitForOrder() com.Order {
	order := <-b.inBox

	if order.Type == com.Play {
		return order
	} else {
		fmt.Println("Mauvais ordre, c'est pas bon")
		return order
	}
}

func (b *BaseAgent) updatePerceptionByTemper() {
	limit := b.baseSpeed
	fov := b.baseFieldOfVision

	if b.inAHurry {
		limit *= hurrySpeedFactor
		fov = fov.Scaled(1, hurryAngleFactor)
	}

	if b.phone {
		limit *= phoneSpeedFactor
		fov = fov.Scaled(phoneRadiusFactor, phoneAngleFactor)
	}

	b.speedLimit = min(max(limit, b.minSpeed), b.maxSpeed)
	b.fieldOfVision = fov.Clamped(b.minFieldOfVision, b.maxFieldOfVision)
}

func (b *BaseAgent) CreateItinary() []*graph.Node {

	envResp := b.askEnv(com.GET_ClosestCarNode)
	if envResp.Type != com.ClosestCarNode {
		log.Println("Car :", b.id, "unexpected response type for get closest car Node")
		return nil
	}

	node_depart, ok := envResp.Data.(*graph.Node)
	if !ok {
		log.Println("Car :", b.id, "can't access to it's closest node")
		return nil
	}

	path, _, find := graph.FindPath(node_depart, b.goal, &b.patience)
	if !find {
		log.Println("No path found") // Voir ce qu'on fait, peut être supprimer le goal
		return nil
	}
	return path
}
