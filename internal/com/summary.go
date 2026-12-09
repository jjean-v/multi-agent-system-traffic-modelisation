package com

import (
	"project/internal/graph"
	"project/internal/utils"
)

type BaseAgentSummary struct {
	Id            int
	Pos           graph.Vec2f
	Speed         graph.Vec2f
	FieldOfVision utils.FieldOfVision
}

func NewBaseAgentSummary(Id int, Pos, Speed graph.Vec2f, FieldOfVision utils.FieldOfVision) BaseAgentSummary {
	return BaseAgentSummary{Id, Pos, Speed, FieldOfVision}
}
