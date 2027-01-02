package agt

import (
	"project/internal/com"
	"project/internal/graph"
	"project/internal/obj"
)

type Memory struct {
	agentsISee      []BaseAgentSummary
	agentsAroundMe  []BaseAgentSummary
	objectsISee     []obj.Object
	objectsAroundMe []obj.Object
	reportChan      chan<- com.Report
	nextPos         graph.Vec2f
	lastDirection   graph.Vec2f
}

func NewMemory() *Memory {
	return &Memory{}
}

func (m *Memory) Clear() {
	m.agentsISee = nil
	m.agentsAroundMe = nil
	m.objectsISee = nil
	m.objectsAroundMe = nil
	m.reportChan = nil
	m.nextPos = graph.NewVec2f(0, 0)
}

func (m *Memory) AgentsISee() []BaseAgentSummary {
	return m.agentsISee
}

func (m *Memory) AgentsAroundMe() []BaseAgentSummary {
	return m.agentsAroundMe
}

func (m *Memory) ObjectsISee() []obj.Object {
	return m.objectsISee
}

func (m *Memory) ObjectsAroundMe() []obj.Object {
	return m.objectsAroundMe
}

func (m *Memory) ReportChan() chan<- com.Report {
	return m.reportChan
}

func (m *Memory) NextPos() graph.Vec2f {
	return m.nextPos
}

func (m *Memory) SetAgentsISee(agents []BaseAgentSummary) {
	m.agentsISee = agents
}

func (m *Memory) SetAgentsAroundMe(agents []BaseAgentSummary) {
	m.agentsAroundMe = agents
}

func (m *Memory) SetObjectsISee(objects []obj.Object) {
	m.objectsISee = objects
}

func (m *Memory) SetObjectsAroundMe(objects []obj.Object) {
	m.objectsAroundMe = objects
}

func (m *Memory) SetReportChan(reportChan chan<- com.Report) {
	m.reportChan = reportChan
}

func (m *Memory) SetNextPos(nextPos graph.Vec2f) {
	m.nextPos = nextPos
}
