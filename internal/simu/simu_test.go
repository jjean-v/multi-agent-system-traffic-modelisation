package simu

import (
	"os"
	"project/internal/graph"
	"testing"
)

func TestSimulationObjects(t *testing.T) {
	s := NewSimulation()
	g := s.GetGraph()

	n1 := g.CreateNode(0, 0, 10)
	n2 := g.CreateNode(100, 0, 10)

	road := s.AddRoad(n1.GetId(), n2.GetId())
	if road == nil {
		t.Fatal("AddRoad should succeed")
	}

	arcID := n1.GetArcs()[0].GetId()
	sign := s.AddRoadSign(graph.NewVec2f(80, 0), arcID, "RoadSign.TrafficLight")
	if sign == nil {
		t.Fatal("AddRoadSign should succeed")
	}

	schema, err := os.ReadFile("../../assets/roundabout_4way.json")
	if err != nil {
		t.Fatalf("failed to read roundabout json: %v", err)
	}

	rb, err := s.AddRoundabout(schema, graph.NewVec2f(300, 300))
	if err != nil {
		t.Fatalf("AddRoundabout failed: %v", err)
	}
	if len(rb.GetInIDs()) != 4 || len(rb.GetOutIDs()) != 4 {
		t.Fatalf("expected 4 in and 4 out, got %d / %d", len(rb.GetInIDs()), len(rb.GetOutIDs()))
	}

	if len(s.GetObjects()) != 3 {
		t.Fatalf("expected 3 objects, got %d", len(s.GetObjects()))
	}
	if len(s.GetObjectsByTag("Road")) != 2 {
		t.Fatalf("expected 2 objects with Road tag (road + roundabout), got %d", len(s.GetObjectsByTag("Road")))
	}
	if len(s.GetObjectsByTag("RoadSign")) != 1 {
		t.Fatalf("expected 1 RoadSign, got %d", len(s.GetObjectsByTag("RoadSign")))
	}
}
