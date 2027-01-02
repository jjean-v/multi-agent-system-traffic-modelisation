package agt

import (
	"project/internal/graph"
	"project/internal/utils"
)

type BaseAgentSummary struct {
	id            int
	Pos           graph.Vec2f
	speed         graph.Vec2f
	FieldOfVision utils.FieldOfVision
	hitbox        int
}

func NewBaseAgentSummary(id int, pos, speed graph.Vec2f, fieldOfVision utils.FieldOfVision, hitbox int) BaseAgentSummary {
	return BaseAgentSummary{id, pos, speed, fieldOfVision, hitbox}
}

// Getters
func (s BaseAgentSummary) GetId() int {
	return s.id
}

func (s BaseAgentSummary) GetPos() graph.Vec2f {
	return s.Pos
}

func (s BaseAgentSummary) GetSpeed() graph.Vec2f {
	return s.speed
}

func (s BaseAgentSummary) GetFieldOfVision() utils.FieldOfVision {
	return s.FieldOfVision
}

func (s BaseAgentSummary) GetHitbox() int {
	return s.hitbox
}
