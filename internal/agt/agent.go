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
	GetHitbox() int
	GetFieldOfVision() utils.FieldOfVision
	GetItinary() utils.Stack[*graph.Node]
	SetItinary(travel []*graph.Node)
	String() string
}

type BaseAgent struct {
	id int

	pos      graph.Vec2f
	speed    graph.Vec2f
	maxSpeed float32
	acc      graph.Vec2f
	maxForce float32

	phone    bool
	inAHurry bool

	itinary utils.Stack[*graph.Node]

	hitbox      int
	confortZone int

	fieldOfVision utils.FieldOfVision
	goal          *graph.Node //c'est un point of interest normalement, j'en ai pas besoin pour faire env

	inBox chan com.Message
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

func (b *BaseAgent) SetItinary(travel []*graph.Node) {
	b.itinary.ListToStack(travel)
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
