package env

import (
	"math"
	"project/internal/agt"
	"project/internal/com"
	"project/internal/graph"
	"project/internal/obj"
	"project/internal/utils"
)

type Environment struct {
	mapSize     graph.Vec2f
	agentsGrid  utils.Grid
	objectsGrid utils.Grid

	agents  []agt.Agent //pas un pointeur, car on ne peut pas avoir un pointeur sur une interface
	objects []obj.Object

	pedestrianGraph *graph.Graph
	carGraph        *graph.Graph

	in chan com.Message //A modifier plus tard je pense mais pour les fonctions de l'env on en a pas besoin mnt. C'est un peu un squelette là
}

func NewEnvironment(mapSize graph.Vec2f, agents []agt.Agent, objects []obj.Object, pedestrianGraph *graph.Graph, carGraph *graph.Graph, in chan com.Message) (*Environment, error) {
	agentsGrid, err := utils.NewGrid(mapSize, graph.NewVec2i(10, 10))
	if err != nil {
		return nil, err
	}
	objectsGrid, err := utils.NewGrid(mapSize, graph.NewVec2i(10, 10))
	if err != nil {
		return nil, err
	}

	return &Environment{
		mapSize,
		*agentsGrid,
		*objectsGrid,
		agents,
		objects,
		pedestrianGraph,
		carGraph,
		in,
	}, nil
}

func (e *Environment) Init() {
	e.UpdateAgentsGrid()
	e.UpdateObjectsGrid()
}

// Put all agents in the grid
func (e *Environment) UpdateAgentsGrid() {
	e.agentsGrid.Clear()

	for i, a := range e.agents {
		e.agentsGrid.AddTo(a.GetPos(), i)
	}
}

// Put all objects in the grid
func (e *Environment) UpdateObjectsGrid() {
	e.objectsGrid.Clear()

	for i, o := range e.objects {
		e.objectsGrid.AddTo(o.GetPos(), i)
	}
}

func (e *Environment) SetObjects(objects []obj.Object) {
	e.objects = objects
	e.UpdateObjectsGrid()
}

func (e *Environment) GetObjects() []obj.Object {
	return e.objects
}

func (e *Environment) SetAgents(agents []agt.Agent) {
	e.agents = agents
	e.UpdateAgentsGrid()
}

func (e *Environment) GetAgents() []agt.Agent {
	return e.agents
}

func (e *Environment) SetCarGraph(carGraph *graph.Graph) {
	e.carGraph = carGraph
}

func (e *Environment) GetCarGraph() *graph.Graph {
	return e.carGraph
}

func (e *Environment) GetAgentsAroundMe(agentID int, agentPos graph.Vec2f) []agt.Agent {

	var agentsAroundMe []agt.Agent
	cellsAround := e.agentsGrid.GetCellsAroundMe(agentPos)
	for _, cA := range cellsAround {
		for _, i := range cA {
			a := e.agents[i]
			if agentPos.GetDistanceSquaredWith(a.GetPos()) <= 15*15 { //15 est à redéfinir car on a pas défini ce champ de detection
				if agentID != a.GetId() {
					agentsAroundMe = append(agentsAroundMe, a)
				}
			}
		}
	}

	return agentsAroundMe
}

func (e *Environment) GetObjectsAroundMe(agentPos graph.Vec2f) []obj.Object {
	var objectsAroundMe []obj.Object

	for _, cell := range e.objectsGrid.GetCellsAroundMe(agentPos) {
		for _, i := range cell {
			o := e.objects[i]
			if agentPos.GetDistanceSquaredWith(o.GetPos()) <= 15*15 { // 15 à redéfinir
				objectsAroundMe = append(objectsAroundMe, o)
			}
		}
	}
	return objectsAroundMe
}

// dans le rayon et l'angle de vision de l'agent.
func isInFieldOfVision(agentPos, agentSpeed graph.Vec2f, fieldOfVision utils.FieldOfVision, target graph.Vec2f) bool {
	radius := fieldOfVision.GetRadius()

	if agentPos.GetDistanceSquaredWith(target) > radius*radius {
		return false
	}
	toTarget := target.Sub(agentPos) // vecteur agent -> cible
	return math.Abs(float64(agentSpeed.GetAngleWith(toTarget))) <= float64(fieldOfVision.GetAngle())
}

func (e *Environment) GetAgentsISee(agentID int, agentPos, agentSpeed graph.Vec2f, fieldOfVision utils.FieldOfVision) []agt.Agent {
	var agentsISee []agt.Agent

	for _, cell := range e.agentsGrid.GetCellsAroundMe(agentPos) {
		for _, i := range cell {
			a := e.agents[i]
			if agentID != a.GetId() && isInFieldOfVision(agentPos, agentSpeed, fieldOfVision, a.GetPos()) {
				agentsISee = append(agentsISee, a)
			}
		}
	}
	return agentsISee
}

func (e *Environment) GetObjectsISee(agentPos, agentSpeed graph.Vec2f, fieldOfVision utils.FieldOfVision) []obj.Object {
	var objectsISee []obj.Object

	for _, cell := range e.objectsGrid.GetCellsAroundMe(agentPos) {
		for _, i := range cell {
			o := e.objects[i]
			if isInFieldOfVision(agentPos, agentSpeed, fieldOfVision, o.GetPos()) {
				objectsISee = append(objectsISee, o)
			}
		}
	}
	return objectsISee
}

func (e *Environment) GetClosestPedestrianNode(agentPos graph.Vec2f) *graph.Node {
	return e.pedestrianGraph.IsThereNode(agentPos.GetX(), agentPos.GetY(), 100000000)
}

func (e *Environment) GetClosestCarNode(agentPos graph.Vec2f) *graph.Node {
	return e.carGraph.IsThereNode(agentPos.GetX(), agentPos.GetY(), 100000000)
}

func (e *Environment) GetClosestAgent(vecPos graph.Vec2f) (agt.Agent, float32) {
	var nearestAgent agt.Agent = nil
	smallestDist := float32(math.Inf(1))

	for _, cell := range e.agentsGrid.GetCellsAroundMe(vecPos) {
		for _, i := range cell {
			a := e.agents[i]
			dist := a.GetPos().GetDistanceWith(vecPos)
			if dist < smallestDist {
				nearestAgent = a
				smallestDist = dist
			}
		}
	}

	return nearestAgent, smallestDist
}

func (e *Environment) IsThereAgent(x float32, y float32, radius float32) agt.Agent {
	vecPos := graph.NewVec2f(x, y)

	closestAgent, dist := e.GetClosestAgent(vecPos)

	if closestAgent != nil && dist <= radius {
		return closestAgent
	}

	return nil
}
