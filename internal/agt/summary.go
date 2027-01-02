package agt

import (
	"project/internal/graph"
	"project/internal/utils"
)

type BaseAgentSummary struct {
	id            int
	pos           graph.Vec2f
	speed         graph.Vec2f
	fieldOfVision utils.FieldOfVision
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
	return s.pos
}

func (s BaseAgentSummary) GetSpeed() graph.Vec2f {
	return s.speed
}

func (s BaseAgentSummary) GetFieldOfVision() utils.FieldOfVision {
	return s.fieldOfVision
}

func (s BaseAgentSummary) GetHitbox() int {
	return s.hitbox
}
