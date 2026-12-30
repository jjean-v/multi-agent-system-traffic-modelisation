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

type AgentAtSummary struct {
	Pos    graph.Vec2f
	Radius float32
}

func NewAgentAtSummary(Pos graph.Vec2f, Radius float32) AgentAtSummary {
	return AgentAtSummary{Pos, Radius}
}
