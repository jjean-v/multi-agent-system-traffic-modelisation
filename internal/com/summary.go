package com

import (
	"project/internal/graph"
)

type AgentAtSummary struct {
	Pos    graph.Vec2f
	Radius float32
}

func NewAgentAtSummary(Pos graph.Vec2f, Radius float32) AgentAtSummary {
	return AgentAtSummary{Pos, Radius}
}
