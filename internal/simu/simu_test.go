package simu

import (
	"os"
	"path/filepath"
	"project/internal/graph"
	"project/internal/obj"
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

func TestSimulationLifecycleAndCoherence(t *testing.T) {
	s := NewSimulation()
	g := s.GetGraph()

	n1 := g.CreateNode(0, 0, 10)
	n2 := g.CreateNode(100, 0, 10)

	// AddObject should reject nil, reject duplicate IDs, and bump nextObjectID.
	if s.AddObject(nil) {
		t.Fatal("AddObject(nil) should return false")
	}
	n3 := g.CreateNode(200, 0, 10)
	g.AddConnection(n2.GetId(), n3.GetId())
	custom := obj.NewRoad(5, graph.NewVec2f(150, 0), n2.GetId(), n3.GetId())
	if !s.AddObject(custom) {
		t.Fatal("AddObject should succeed for new ID")
	}
	if s.AddObject(custom) {
		t.Fatal("AddObject should reject duplicate ID")
	}

	road := s.AddRoad(n1.GetId(), n2.GetId())
	if road == nil || road.GetId() <= 5 {
		t.Fatalf("expected road ID > 5 after AddObject(id=5), got %v", road)
	}
	if !s.RemoveObject(custom.GetId()) {
		t.Fatal("RemoveObject should succeed for custom object")
	}

	arcID := n1.GetArcs()[0].GetId()
	sign := s.AddRoadSign(graph.NewVec2f(80, 0), arcID, "RoadSign.TrafficLight")
	if sign == nil {
		t.Fatal("AddRoadSign should succeed")
	}
	if len(s.GetRoadSignsByArc(arcID)) != 1 {
		t.Fatalf("expected 1 RoadSign on arc %d", arcID)
	}

	// Removing the Road should delete the arc from the graph and orphan-clean the RoadSign.
	if !s.RemoveObject(road.GetId()) {
		t.Fatal("RemoveObject(road) should succeed")
	}
	if g.GetArcByID(arcID) != nil {
		t.Fatal("arc should be deleted from graph when Road is removed")
	}
	if s.GetObjectByID(sign.GetId()) != nil {
		t.Fatal("RoadSign should be cleaned up when its arc is removed")
	}
	if s.RemoveObject(9999) {
		t.Fatal("RemoveObject on unknown ID should return false")
	}

	// Removing a Roundabout should delete its nodes and any connected Road.
	schema, err := os.ReadFile("../../assets/roundabout_4way.json")
	if err != nil {
		t.Fatalf("failed to read roundabout json: %v", err)
	}
	rb, err := s.AddRoundabout(schema, graph.NewVec2f(300, 300))
	if err != nil {
		t.Fatalf("AddRoundabout failed: %v", err)
	}
	extNode := g.CreateNode(0, 300, 10)
	connRoad := s.AddRoad(extNode.GetId(), rb.GetInIDs()[0])
	if connRoad == nil {
		t.Fatal("AddRoad to roundabout entry should succeed")
	}

	if !s.RemoveObject(rb.GetId()) {
		t.Fatal("RemoveObject(rb) should succeed")
	}
	for _, nid := range rb.GetNodeIDs() {
		if g.GetNodeByID(nid) != nil {
			t.Fatalf("roundabout node %d should be deleted", nid)
		}
	}
	if s.GetObjectByID(connRoad.GetId()) != nil {
		t.Fatal("connected Road should be cleaned up when Roundabout is removed")
	}
}

func TestRoundaboutHelpers(t *testing.T) {
	s := NewSimulation()
	g := s.GetGraph()

	schema, err := os.ReadFile("../../assets/roundabout_4way.json")
	if err != nil {
		t.Fatalf("failed to read roundabout json: %v", err)
	}

	rb, err := s.AddRoundabout(schema, graph.NewVec2f(300, 300))
	if err != nil {
		t.Fatalf("AddRoundabout failed: %v", err)
	}

	westIn := g.CreateNode(0, 300, 10)
	eastOut := g.CreateNode(600, 300, 10)

	inRoad := s.ConnectToRoundabout(westIn.GetId(), rb)
	if inRoad == nil || !rb.IsInNode(inRoad.GetOutID()) {
		t.Fatalf("ConnectToRoundabout should connect to a valid roundabout inID, got %v", inRoad)
	}

	outRoad := s.ConnectFromRoundabout(rb, eastOut.GetId())
	if outRoad == nil || !rb.IsOutNode(outRoad.GetInID()) {
		t.Fatalf("ConnectFromRoundabout should connect from a valid roundabout outID, got %v", outRoad)
	}

	firstNodeID := rb.GetNodeIDs()[0]
	beforePos := g.GetNodeByID(firstNodeID).GetPose()
	if !s.MoveRoundabout(rb, graph.NewVec2f(400, 350)) {
		t.Fatal("MoveRoundabout should succeed")
	}
	afterPos := g.GetNodeByID(firstNodeID).GetPose()
	if afterPos.GetX() != beforePos.GetX()+100 || afterPos.GetY() != beforePos.GetY()+50 {
		t.Fatalf("expected node shifted by (100, 50), got %v -> %v", beforePos, afterPos)
	}
}

func TestSimulationUpdateTicksTrafficLights(t *testing.T) {
	s := NewSimulation()
	g := s.GetGraph()
	n1 := g.CreateNode(0, 0, 10)
	n2 := g.CreateNode(100, 0, 10)
	s.AddRoad(n1.GetId(), n2.GetId())

	arcID := n1.GetArcs()[0].GetId()
	light := s.AddRoadSign(graph.NewVec2f(80, 0), arcID, "RoadSign.TrafficLight")
	light.SetTrafficLightDurations(2, 1, 2)

	s.Update(2.0)
	if light.GetState() != obj.SignStateOrange {
		t.Fatalf("expected orange after Simulation.Update(2.0), got %s", light.GetState())
	}
	s.Update(1.0)
	if light.GetState() != obj.SignStateRed {
		t.Fatalf("expected red after Simulation.Update(1.0), got %s", light.GetState())
	}
}

func TestSimulationSaveAndLoad(t *testing.T) {
	s := NewSimulation()
	g := s.GetGraph()

	n1 := g.CreateNode(10, 10, 15)
	n2 := g.CreateNode(110, 10, 15)
	road := s.AddRoad(n1.GetId(), n2.GetId())
	if road == nil {
		t.Fatal("AddRoad should succeed")
	}

	arcID := n1.GetArcs()[0].GetId()
	light := s.AddRoadSign(graph.NewVec2f(90, 10), arcID, "RoadSign.TrafficLight")
	light.SetTrafficLightDurations(4, 1, 3)
	s.Update(4.5) // passe a orange avec elapsed = 0.5

	schema, err := os.ReadFile("../../assets/roundabout_4way.json")
	if err != nil {
		t.Fatalf("failed to read roundabout json: %v", err)
	}
	rb, err := s.AddRoundabout(schema, graph.NewVec2f(300, 300))
	if err != nil {
		t.Fatalf("AddRoundabout failed: %v", err)
	}

	savePath := filepath.Join(t.TempDir(), "simu_save.json")
	if err := s.SaveToFile(savePath); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	loaded, err := LoadFromFile(savePath)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	if len(loaded.GetGraph().GetNodes()) != len(s.GetGraph().GetNodes()) {
		t.Fatalf("expected %d nodes, got %d", len(s.GetGraph().GetNodes()), len(loaded.GetGraph().GetNodes()))
	}
	if len(loaded.GetGraph().GetArcs()) != len(s.GetGraph().GetArcs()) {
		t.Fatalf("expected %d arcs, got %d", len(s.GetGraph().GetArcs()), len(loaded.GetGraph().GetArcs()))
	}
	if len(loaded.GetObjects()) != len(s.GetObjects()) {
		t.Fatalf("expected %d objects, got %d", len(s.GetObjects()), len(loaded.GetObjects()))
	}

	loadedSignObj := loaded.GetObjectByID(light.GetId())
	loadedSign, ok := loadedSignObj.(*obj.RoadSign)
	if !ok || loadedSign == nil {
		t.Fatalf("expected RoadSign after load, got %T", loadedSignObj)
	}
	if loadedSign.GetArcID() != arcID {
		t.Fatalf("expected RoadSign arcID %d, got %d", arcID, loadedSign.GetArcID())
	}
	if loadedSign.GetState() != obj.SignStateOrange {
		t.Fatalf("expected orange state preserved, got %s", loadedSign.GetState())
	}
	if loadedSign.GetOrangeDuration() != 1.0 || loadedSign.GetElapsed() != 0.5 {
		t.Fatalf("expected orangeDuration=1.0 elapsed=0.5, got %v / %v", loadedSign.GetOrangeDuration(), loadedSign.GetElapsed())
	}

	loadedRbObj := loaded.GetObjectByID(rb.GetId())
	loadedRb, ok := loadedRbObj.(*obj.Roundabout)
	if !ok || loadedRb == nil {
		t.Fatalf("expected Roundabout after load, got %T", loadedRbObj)
	}
	if len(loadedRb.GetInIDs()) != 4 || len(loadedRb.GetOutIDs()) != 4 {
		t.Fatalf("expected 4 in and 4 out on loaded roundabout, got %d / %d", len(loadedRb.GetInIDs()), len(loadedRb.GetOutIDs()))
	}
}

func TestSimulationEnvironmentSync(t *testing.T) {
	s := NewSimulation()
	g := s.GetGraph()
	n1 := g.CreateNode(10, 10, 10)
	n2 := g.CreateNode(50, 10, 10)
	road := s.AddRoad(n1.GetId(), n2.GetId())

	e, err := s.CreateEnvironment(graph.NewVec2f(1000, 1000), nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}

	if len(e.GetObjects()) != 1 {
		t.Fatalf("expected 1 object in env, got %d", len(e.GetObjects()))
	}
	if e.GetClosestCarNode(graph.NewVec2f(12, 12)) == nil {
		t.Fatal("expected GetClosestCarNode to find node in simulation graph")
	}

	arcID := n1.GetArcs()[0].GetId()
	sign := s.AddRoadSign(graph.NewVec2f(45, 10), arcID, "RoadSign.Stop")
	around := e.GetObjectsAroundMe(graph.NewVec2f(45, 10))
	if len(around) == 0 {
		t.Fatal("expected env grid to detect newly added RoadSign")
	}

	if !s.RemoveObject(road.GetId()) {
		t.Fatal("RemoveObject(road) should succeed")
	}
	if len(e.GetObjects()) != 0 {
		t.Fatalf("expected 0 objects in env after road + orphan sign removal, got %d", len(e.GetObjects()))
	}
	if s.GetObjectByID(sign.GetId()) != nil {
		t.Fatal("orphan sign should be removed from simulation")
	}
}
