package env

import (
	"fmt"
	"math"
	"testing"

	"project/internal/agt"
	"project/internal/graph"
	"project/internal/obj"
	"project/internal/utils"
)

var fov = utils.NewFieldOfVision(20, math.Pi/4)
var right = graph.NewVec2f(1, 0) // l'agent 0 regarde vers la droite

var agents = []agt.Agent{
	agt.NewPedestrian(0, graph.NewVec2f(50, 50), right, fov, nil, nil), // l'agent testé
	agt.NewPedestrian(1, graph.NewVec2f(55, 50), right, fov, nil, nil), // devant, proche
	agt.NewPedestrian(2, graph.NewVec2f(45, 50), right, fov, nil, nil), // derrière, proche
	agt.NewPedestrian(3, graph.NewVec2f(90, 90), right, fov, nil, nil), // loin
}

var objects = []obj.Object{
	obj.NewObject(100, graph.NewVec2f(52, 50)), // devant, proche
	obj.NewObject(101, graph.NewVec2f(48, 50)), // derrière, proche
	obj.NewObject(102, graph.NewVec2f(10, 10)), // loin
}

func TestEnv(t *testing.T) {
	pedGraph := graph.NewGraph()
	carGraph := graph.NewGraph()

	e, err := NewEnvironment(graph.NewVec2f(100, 100), agents, objects, &pedGraph, &carGraph, nil)
	if err != nil {
		fmt.Println(err)
		return
	}

	e.Init()

	me := agents[0]
	agent_around := e.GetAgentsAroundMe(me.GetId(), me.GetPos())
	objet_around := e.GetObjectsAroundMe(me.GetPos())
	agent_i_see := e.GetAgentsISee(me.GetId(), me.GetPos(), me.GetSpeed(), me.GetFieldOfVision())
	object_i_see := e.GetObjectsISee(me.GetPos(), me.GetSpeed(), me.GetFieldOfVision())

	if len(agent_around) != 2 {
		t.Errorf("Attends 2 agents trouvé, got: %d agents trouvé(s)", len(agent_around))
	}

	if len(agent_around) == 2 && (agent_around[0].GetId() != 1 && agent_around[1].GetId() != 1) && (agent_around[0].GetId() != 2 || agent_around[1].GetId() != 2) {
		t.Errorf("GetAgentsAroundMe: attendu 1, 2, got: %d, %d", agent_around[0].GetId(), agent_around[1].GetId())
	}

	if len(objet_around) != 2 {
		t.Errorf("Attends 2 objets trouvé, got: %d objets trouvé(s)", len(objet_around))
	}

	if len(objet_around) == 2 && (objet_around[0].GetId() != 100 && objet_around[1].GetId() != 100) && (objet_around[0].GetId() != 2 || objet_around[1].GetId() != 2) {
		t.Errorf("GetAgentsAroundMe: attendu 1, 2, got: %d, %d", objet_around[0].GetId(), objet_around[1].GetId())
	}

	if len(objet_around) != 2 {
		t.Errorf("Attends 2 objets trouvé, got: %d objets trouvé(s)", len(objet_around))
	}

	if len(agent_i_see) != 1 {
		t.Errorf("Attends 1 agents vu, got: %d agnent(s) vu(s)", len(agent_i_see))
	}

	if len(agent_i_see) >= 1 {
		if agent_i_see[0].GetId() != 1 {
			t.Errorf("GetAgentISee: attendu 1, got: %d", agent_around[0].GetId())
		}
	}

	if len(object_i_see) != 1 {
		t.Errorf("Attends 1 objet vu, got: %d objet(s) vu(s)", len(object_i_see))
	}

	if len(object_i_see) >= 1 {
		if object_i_see[0].GetId() != 100 {
			t.Errorf("GetObjectISee: attendu 100, got: %d", object_i_see[0].GetId())
		}
	}
}
