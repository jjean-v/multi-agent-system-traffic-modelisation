package env

import (
	"math"
	"testing"

	"project/internal/agt"
	"project/internal/com"
	"project/internal/graph"
	"project/internal/obj"
	"project/internal/utils"
)

var msFov = utils.NewFieldOfVision(20, math.Pi/4)
var msRight = graph.NewVec2f(1, 0) // l'agent 0 regarde vers la droite

var msAgents = []agt.Agent{
	agt.NewPedestrian(0, graph.NewVec2f(50, 50), 1, 1, 5, 5, fov, fov, nil, nil), // l'agent testé
	agt.NewPedestrian(1, graph.NewVec2f(55, 50), 1, 1, 5, 5, fov, fov, nil, nil), // devant, proche
	agt.NewPedestrian(2, graph.NewVec2f(45, 50), 1, 1, 5, 5, fov, fov, nil, nil), // derrière, proche
	agt.NewPedestrian(3, graph.NewVec2f(90, 90), 1, 1, 5, 5, fov, fov, nil, nil), // loin
}

var msObjects = []obj.Object{
	obj.NewObject(100, graph.NewVec2f(52, 50)), // devant, proche
	obj.NewObject(101, graph.NewVec2f(48, 50)), // derrière, proche
	obj.NewObject(102, graph.NewVec2f(10, 10)), // loin
}

func TestEnvMicroService(t *testing.T) {
	// Graphe piéton : le plus proche de (50, 50) est (52, 51)
	pedGraph := graph.NewGraph()
	wantPed := pedGraph.CreateNode(52, 51, 1) // ≈ 2.2  <- attendu
	pedGraph.CreateNode(30, 50, 1)            // 20
	pedGraph.CreateNode(80, 80, 1)            // ≈ 42

	// Graphe voiture : le plus proche de (50, 50) est (60, 60)
	carGraph := graph.NewGraph()
	wantCar := carGraph.CreateNode(60, 60, 1) // ≈ 14.1 <- attendu
	carGraph.CreateNode(50, 25, 1)            // 25
	carGraph.CreateNode(5, 5, 1)              // ≈ 64

	e, err := NewEnvironment(graph.NewVec2f(100, 100), msAgents, msObjects, &pedGraph, &carGraph)
	if err != nil {
		t.Fatal(err)
	}

	in := make(chan com.EnvRequest)
	NewEnvMicroService(e, in).Start()

	// Envoie une requête au service et attend la réponse
	ask := func(req com.EnvRequest) com.EnvResponse {
		out := make(chan com.EnvResponse)
		req.Out = out
		in <- req
		return <-out
	}

	me := msAgents[0]
	s := agt.NewBaseAgentSummary(me.GetId(), me.GetPos(), me.GetSpeed(), me.GetFieldOfVision(), me.GetHitbox())

	// --- Agents autour de moi : attendu 1 et 2 ---
	resp := ask(com.EnvRequest{Type: com.GET_AgentsAroundMe, Summary: s})
	if resp.Type != com.AgentsAroundMe {
		t.Errorf("AgentsAroundMe: mauvais type de réponse, got: %v (%v)", resp.Type, resp.Data)
	}
	agentAround, ok := resp.Data.([]agt.BaseAgentSummary)
	if !ok {
		t.Errorf("AgentsAroundMe: Data n'est pas un []agt.BaseAgentSummary, got: %T", resp.Data)
	} else if len(agentAround) != 2 {
		t.Errorf("AgentsAroundMe: attendu 2 agents, got: %d", len(agentAround))
	} else {
		a, b := agentAround[0].GetId(), agentAround[1].GetId()
		if !((a == 1 && b == 2) || (a == 2 && b == 1)) {
			t.Errorf("AgentsAroundMe: attendu 1, 2, got: %d, %d", a, b)
		}
	}

	// --- Agents que je vois : attendu 1 ---
	resp = ask(com.EnvRequest{Type: com.GET_AgentsInMyFov, Summary: s})
	if resp.Type != com.AgentsInMyFov {
		t.Errorf("AgentsInMyFov: mauvais type de réponse, got: %v (%v)", resp.Type, resp.Data)
	}
	agentISee, ok := resp.Data.([]agt.BaseAgentSummary)
	if !ok {
		t.Errorf("AgentsInMyFov: Data n'est pas un []agt.BaseAgentSummary, got: %T", resp.Data)
	} else if len(agentISee) != 1 {
		t.Errorf("AgentsInMyFov: attendu 1 agent, got: %d", len(agentISee))
	} else if agentISee[0].GetId() != 1 {
		t.Errorf("AgentsInMyFov: attendu 1, got: %d", agentISee[0].GetId())
	}

	// --- Objets autour de moi : attendu 100 et 101 ---
	resp = ask(com.EnvRequest{Type: com.GET_ObjectsAroundMe, Summary: s})
	if resp.Type != com.ObjectsAroundMe {
		t.Errorf("ObjectsAroundMe: mauvais type de réponse, got: %v (%v)", resp.Type, resp.Data)
	}
	objetAround, ok := resp.Data.([]obj.Object)
	if !ok {
		t.Errorf("ObjectsAroundMe: Data n'est pas un []obj.Object, got: %T", resp.Data)
	} else if len(objetAround) != 2 {
		t.Errorf("ObjectsAroundMe: attendu 2 objets, got: %d", len(objetAround))
	} else {
		a, b := objetAround[0].GetId(), objetAround[1].GetId()
		if !((a == 100 && b == 101) || (a == 101 && b == 100)) {
			t.Errorf("ObjectsAroundMe: attendu 100, 101, got: %d, %d", a, b)
		}
	}

	// --- Objets que je vois : attendu 100 ---
	resp = ask(com.EnvRequest{Type: com.GET_ObjectsInMyFov, Summary: s})
	if resp.Type != com.ObjectsInMyFov {
		t.Errorf("ObjectsInMyFov: mauvais type de réponse, got: %v (%v)", resp.Type, resp.Data)
	}
	objectISee, ok := resp.Data.([]obj.Object)
	if !ok {
		t.Errorf("ObjectsInMyFov: Data n'est pas un []obj.Object, got: %T", resp.Data)
	} else if len(objectISee) != 1 {
		t.Errorf("ObjectsInMyFov: attendu 1 objet, got: %d", len(objectISee))
	} else if objectISee[0].GetId() != 100 {
		t.Errorf("ObjectsInMyFov: attendu 100, got: %d", objectISee[0].GetId())
	}

	// --- Nœud piéton le plus proche : attendu (52, 51) ---
	resp = ask(com.EnvRequest{Type: com.GET_ClosestPedestrianNode, Summary: s})
	if resp.Type != com.ClosestPedestrianNode {
		t.Errorf("ClosestPedestrianNode: mauvais type de réponse, got: %v (%v)", resp.Type, resp.Data)
	}
	pedNode, ok := resp.Data.(*graph.Node)
	if !ok {
		t.Errorf("ClosestPedestrianNode: Data n'est pas un *graph.Node, got: %T", resp.Data)
	} else if pedNode == nil {
		t.Errorf("ClosestPedestrianNode: attendu le nœud (52, 51), got: nil")
	} else if pedNode != wantPed {
		t.Errorf("ClosestPedestrianNode: attendu %v, got: %v", wantPed, pedNode)
	}

	// --- Nœud voiture le plus proche : attendu (60, 60) ---
	resp = ask(com.EnvRequest{Type: com.GET_ClosestCarNode, Summary: s})
	if resp.Type != com.ClosestCarNode {
		t.Errorf("ClosestCarNode: mauvais type de réponse, got: %v (%v)", resp.Type, resp.Data)
	}
	carNode, ok := resp.Data.(*graph.Node)
	if !ok {
		t.Errorf("ClosestCarNode: Data n'est pas un *graph.Node, got: %T", resp.Data)
	} else if carNode == nil {
		t.Errorf("ClosestCarNode: attendu le nœud (60, 60), got: nil")
	} else if carNode != wantCar {
		t.Errorf("ClosestCarNode: attendu %v, got: %v", wantCar, carNode)
	}

	// --- Agent à la position (51, 50) avec rayon 5 : attendu agent 0 ---
	clickNear := agt.NewBaseAgentSummary(5, graph.NewVec2f(51, 50), graph.NewVec2f(0, 0), msFov, 5)
	resp = ask(com.EnvRequest{Type: com.GET_AgentAt, Summary: clickNear})
	if resp.Type != com.AgentAt {
		t.Errorf("AgentAt: mauvais type de réponse, got: %v (%v)", resp.Type, resp.Data)
	}
	foundAgent, ok := resp.Data.(*agt.BaseAgentSummary)
	if !ok || foundAgent == nil {
		t.Errorf("AgentAt: attendu agent 0, got: %v", resp.Data)
	} else if foundAgent.GetId() != 0 {
		t.Errorf("AgentAt: attendu agent 0, got: %d", foundAgent.GetId())
	}

	// --- Aucun agent à la position (0, 0) avec rayon 5 : attendu nil ---
	clickFar := agt.NewBaseAgentSummary(5, graph.NewVec2f(0, 0), graph.NewVec2f(0, 0), msFov, 5)
	resp = ask(com.EnvRequest{Type: com.GET_AgentAt, Summary: clickFar})
	if resp.Type != com.AgentAt {
		t.Errorf("AgentAt (loin): mauvais type de réponse, got: %v (%v)", resp.Type, resp.Data)
	}
	if resp.Data != nil {
		t.Errorf("AgentAt (loin): attendu nil, got: %v", resp.Data)
	}

	// --- Summary invalide : attendu SummaryError ---
	resp = ask(com.EnvRequest{Type: com.GET_AgentsAroundMe, Summary: "pas un summary"})
	if resp.Type != com.SummaryError {
		t.Errorf("Summary invalide: attendu SummaryError, got: %v", resp.Type)
	}

	// --- Requête inconnue : attendu UnknownRequest ---
	resp = ask(com.EnvRequest{Type: 999, Summary: s})
	if resp.Type != com.UnknownRequest {
		t.Errorf("Requête inconnue: attendu UnknownRequest, got: %v", resp.Type)
	}
}
