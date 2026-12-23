package agt

import (
	"fmt"
	"project/internal/com"
	"project/internal/graph"
	"project/internal/utils"
)

type Agent interface {
	Percept()
	Deliberate()
	Act()
	GetId() int
	GetPos() graph.Vec2f
	GetSpeed() graph.Vec2f
	GetFieldOfVision() utils.FieldOfVision
	GetItinary() utils.Stack[*graph.Node]
	SetItinary(travel []*graph.Node)
	String() string
}

type BaseAgent struct {
	id int

	pos   graph.Vec2f
	speed graph.Vec2f
	acc   graph.Vec2f

	phone    bool
	inAHurry bool

	itinary utils.Stack[*graph.Node]

	hitbox      int
	confortZone int

	fieldOfVision utils.FieldOfVision
	goal          *graph.Node //c'est un point of interest normalement, j'en ai pas besoin pour faire env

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

func (b *BaseAgent) GetFieldOfVision() utils.FieldOfVision {
	return b.fieldOfVision
}

func (b *BaseAgent) GetItinary() utils.Stack[*graph.Node] {
	return b.itinary
}

func (b *BaseAgent) getGoal() *graph.Node {
	return b.goal
}

func (b *BaseAgent) SetItinary(travel []*graph.Node) {
	b.itinary.ListToStack(travel)
}

func (b *BaseAgent) SetGoal(goal *graph.Node) {
	b.goal = goal
}

// Appelé quand on utilies fmt.println(b)
func (b *BaseAgent) String() string {
	if b.goal == nil {
		return fmt.Sprintf("ID: %d, Pos: (%.2f,%.2f), Speed: (%.2f,%.2f), On a phone: %t, In a Hurry: %t, goal: aucun", b.id, b.pos.GetX(), b.pos.GetY(), b.speed.GetX(), b.speed.GetY(), b.phone, b.inAHurry)
	} else {
		return fmt.Sprintf("ID: %d, Pos: (%.2f,%.2f), Speed: (%.2f,%.2f), On a phone: %t, In a Hurry: %t, goal: %d", b.id, b.pos.GetX(), b.pos.GetY(), b.speed.GetX(), b.speed.GetY(), b.phone, b.inAHurry, b.goal.GetId())
	}
}
