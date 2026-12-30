package agt

import (
	"project/internal/graph"
	"project/internal/obj"
)

type Memory struct {
	agentsISee      []Agent
	agentsAroundMe  []Agent
	objectsISee     []obj.Object
	objectsAroundMe []obj.Object
	nextPos         graph.Vec2f
}

func NewMemory() *Memory {
	return &Memory{}
}

func (m *Memory) Clear() {
	m.agentsISee = nil
	m.agentsAroundMe = nil
	m.objectsISee = nil
	m.objectsAroundMe = nil
}

func (m *Memory) AgentsISee() []Agent {
	return m.agentsISee
}

func (m *Memory) AgentsAroundMe() []Agent {
	return m.agentsAroundMe
}

func (m *Memory) ObjectsISee() []obj.Object {
	return m.objectsISee
}

func (m *Memory) ObjectsAroundMe() []obj.Object {
	return m.objectsAroundMe
}

func (m *Memory) SetAgentsISee(agents []Agent) {
	m.agentsISee = agents
}

func (m *Memory) SetAgentsAroundMe(agents []Agent) {
	m.agentsAroundMe = agents
}

func (m *Memory) SetObjectsISee(objects []obj.Object) {
	m.objectsISee = objects
}

func (m *Memory) SetObjectsAroundMe(objects []obj.Object) {
	m.objectsAroundMe = objects
}
