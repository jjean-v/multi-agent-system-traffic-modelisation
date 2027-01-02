package simu

import (
	"os"
	"path/filepath"
	"project/internal/com"
	"project/internal/env"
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

func TestWallAndInitAndMicroService(t *testing.T) {
	s := NewSimulation()
	carGraph := s.GetGraph()
	c1 := carGraph.CreateNode(10, 10, 15)
	c2 := carGraph.CreateNode(110, 10, 15)
	s.AddRoad(c1.GetId(), c2.GetId())

	pedGraph := graph.NewGraph()
	p1 := pedGraph.CreateNode(20, 20, 15)
	p2 := pedGraph.CreateNode(120, 20, 15)
	pedGraph.AddConnection(p1.GetId(), p2.GetId())
	s.SetPedestrianGraph(&pedGraph)

	e, err := s.CreateEnvironment(graph.NewVec2f(1000, 1000), nil, &pedGraph, nil)
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}

	envIn := make(chan com.EnvRequest)
	env.NewEnvMicroService(e, envIn).Start()

	simuIn := make(chan com.SimuRequest)
	NewSimuMicroService(s, simuIn).Start()

	ask := func(reqType com.SimuRequestType, data any) com.SimuResponse {
		out := make(chan com.SimuResponse)
		simuIn <- *com.NewSimuRequest(reqType, out, data)
		return <-out
	}

	// Ajout d'un mur invisible via le channel simu
	resp := ask(com.SIMU_AddWall, com.AddWallParams{
		Pos:    graph.NewVec2f(50, 50),
		Width:  40,
		Height: 20,
	})
	if resp.Type != com.SimuObjectCreated {
		t.Fatalf("expected SimuObjectCreated for wall, got %v (%v)", resp.Type, resp.Data)
	}
	wall, ok := resp.Data.(*obj.Wall)
	if !ok || !wall.Contains(graph.NewVec2f(55, 50)) || wall.Contains(graph.NewVec2f(100, 100)) {
		t.Fatalf("unexpected wall behavior: %v", resp.Data)
	}

	// Ajout d'un rond-point depuis un fichier JSON
	resp = ask(com.SIMU_AddRoundabout, com.AddRoundaboutParams{
		Pos:  graph.NewVec2f(300, 300),
		Path: "../../assets/roundabout_4way.json",
	})
	if resp.Type != com.SimuObjectCreated {
		t.Fatalf("expected SimuObjectCreated for roundabout, got %v (%v)", resp.Type, resp.Data)
	}

	// Création des agents via le channel simu
	resp = ask(com.SIMU_InitAgents, com.InitAgentsParams{
		NbCars:        2,
		NbPedestrians: 2,
		EnvChan:       envIn,
	})
	if resp.Type != com.SimuOK {
		t.Fatalf("expected SimuOK for InitAgents, got %v (%v)", resp.Type, resp.Data)
	}
	if len(s.GetAgents()) != 4 {
		t.Fatalf("expected 4 agents, got %d", len(s.GetAgents()))
	}

	// Exécution d'un pas de simulation avec delta time
	dt := s.ComputeDeltaTime()
	if dt <= 0 {
		t.Fatalf("expected positive dt, got %v", dt)
	}
	s.Step(dt)

	// Sauvegarde/chargement du mur
	savePath := filepath.Join(t.TempDir(), "wall_save.json")
	if err := s.SaveToFile(savePath); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}
	loaded, err := LoadFromFile(savePath)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}
	if len(loaded.GetObjectsByTag("Wall")) != 1 {
		t.Fatalf("expected 1 wall after load, got %d", len(loaded.GetObjectsByTag("Wall")))
	}
}

func TestTrafficLightGroupSync(t *testing.T) {
	s := NewSimulation()
	g := s.GetGraph()

	n1 := g.CreateNode(0, 0, 10)
	n2 := g.CreateNode(100, 0, 10)
	n3 := g.CreateNode(50, -50, 10)
	n4 := g.CreateNode(50, 50, 10)
	s.AddRoad(n1.GetId(), n2.GetId())
	s.AddRoad(n3.GetId(), n4.GetId())

	ew := s.PlaceRoadSignNear(graph.NewVec2f(40, 0), 10, "RoadSign.TrafficLight")
	ns := s.PlaceRoadSignNear(graph.NewVec2f(50, -10), 10, "RoadSign.TrafficLight")
	if ew == nil || ns == nil {
		t.Fatal("PlaceRoadSignNear should find the arcs")
	}

	grp := s.CreateTrafficLightGroup("Carrefour", 4, 1, 1, []int{ew.GetId()}, []int{ns.GetId()})
	if grp == nil {
		t.Fatal("CreateTrafficLightGroup should succeed")
	}
	if ew.GetState() != obj.SignStateGreen || ns.GetState() != obj.SignStateRed {
		t.Fatalf("expected ew=green ns=red, got %s / %s", ew.GetState(), ns.GetState())
	}

	s.Update(4)
	if ew.GetState() != obj.SignStateOrange || ns.GetState() != obj.SignStateRed {
		t.Fatalf("expected ew=orange ns=red, got %s / %s", ew.GetState(), ns.GetState())
	}

	s.Update(1)
	if ew.GetState() != obj.SignStateRed || ns.GetState() != obj.SignStateRed {
		t.Fatalf("expected all_red, got %s / %s", ew.GetState(), ns.GetState())
	}

	s.Update(1)
	if ew.GetState() != obj.SignStateRed || ns.GetState() != obj.SignStateGreen {
		t.Fatalf("expected ew=red ns=green, got %s / %s", ew.GetState(), ns.GetState())
	}

	// Sauvegarde / chargement des groupes
	savePath := filepath.Join(t.TempDir(), "lights_save.json")
	if err := s.SaveToFile(savePath); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}
	loaded, err := LoadFromFile(savePath)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}
	if len(loaded.GetTrafficLightGroups()) != 1 {
		t.Fatalf("expected 1 light group after load, got %d", len(loaded.GetTrafficLightGroups()))
	}

	// Suppression d'un feu -> retiré du groupe
	s.RemoveObject(ew.GetId())
	if len(grp.Phases[0]) != 0 {
		t.Fatalf("expected removed light to be cleaned from group, got %v", grp.Phases[0])
	}
}

func TestMoveObjectAndPlaceNearFail(t *testing.T) {
	s := NewSimulation()
	g := s.GetGraph()
	n1 := g.CreateNode(0, 0, 10)
	n2 := g.CreateNode(100, 0, 10)
	s.AddRoad(n1.GetId(), n2.GetId())

	if s.PlaceRoadSignNear(graph.NewVec2f(500, 500), 10, "RoadSign.Stop") != nil {
		t.Fatal("PlaceRoadSignNear should return nil far from any arc")
	}

	w := s.AddWall(graph.NewVec2f(10, 10), 20, 20)
	if !s.MoveObject(w.GetId(), graph.NewVec2f(50, 60)) {
		t.Fatal("MoveObject should move wall")
	}
	pos := w.GetPos()
	if pos.GetX() != 50 || pos.GetY() != 60 {
		t.Fatalf("expected wall at (50, 60), got %v", pos)
	}
	if s.MoveObject(9999, graph.NewVec2f(0, 0)) {
		t.Fatal("MoveObject should return false for unknown id")
	}
}

func TestGraphRequestsAndConcurrentSafety(t *testing.T) {
	s := NewSimulation()
	_, err := s.CreateEnvironment(graph.NewVec2f(1000, 1000), nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}

	simuIn := make(chan com.SimuRequest)
	NewSimuMicroService(s, simuIn).Start()

	ask := func(reqType com.SimuRequestType, data any) com.SimuResponse {
		out := make(chan com.SimuResponse)
		simuIn <- *com.NewSimuRequest(reqType, out, data)
		return <-out
	}

	r1 := ask(com.SIMU_AddNode, com.AddNodeParams{X: 10, Y: 10, Radius: 10})
	r2 := ask(com.SIMU_AddNode, com.AddNodeParams{X: 100, Y: 10, Radius: 10})
	if r1.Type != com.SimuObjectCreated || r2.Type != com.SimuObjectCreated {
		t.Fatalf("expected car nodes created, got %v / %v", r1.Type, r2.Type)
	}
	n1 := r1.Data.(*graph.Node)
	n2 := r2.Data.(*graph.Node)

	rArc := ask(com.SIMU_AddArc, com.AddArcParams{InID: n1.GetId(), OutID: n2.GetId()})
	if rArc.Type != com.SimuObjectCreated || rArc.Data.(*graph.Arc) == nil {
		t.Fatalf("expected car arc created, got %v (%v)", rArc.Type, rArc.Data)
	}

	rp1 := ask(com.SIMU_AddPedestrianNode, com.AddNodeParams{X: 20, Y: 20, Radius: 8})
	rp2 := ask(com.SIMU_AddPedestrianNode, com.AddNodeParams{X: 80, Y: 20, Radius: 8})
	if rp1.Type != com.SimuObjectCreated || rp2.Type != com.SimuObjectCreated {
		t.Fatalf("expected pedestrian nodes created, got %v / %v", rp1.Type, rp2.Type)
	}
	pn1 := rp1.Data.(*graph.Node)
	pn2 := rp2.Data.(*graph.Node)

	rpArc := ask(com.SIMU_AddPedestrianArc, com.AddArcParams{InID: pn1.GetId(), OutID: pn2.GetId()})
	if rpArc.Type != com.SimuObjectCreated || rpArc.Data.(*graph.Arc) == nil {
		t.Fatalf("expected pedestrian arc created, got %v (%v)", rpArc.Type, rpArc.Data)
	}

	ask(com.SIMU_Start, com.StartSimuParams{FPS: 60})
	for i := 0; i < 20; i++ {
		wResp := ask(com.SIMU_AddWall, com.AddWallParams{
			Pos:    graph.NewVec2f(float32(i*10), 50),
			Width:  10,
			Height: 10,
		})
		if wResp.Type != com.SimuObjectCreated {
			t.Fatalf("AddWall failed: %v (%v)", wResp.Type, wResp.Data)
		}
		w := wResp.Data.(*obj.Wall)
		mResp := ask(com.SIMU_MoveObject, com.MoveObjectParams{
			ID:  w.GetId(),
			Pos: graph.NewVec2f(float32(i*10+5), 60),
		})
		if mResp.Type != com.SimuDone {
			t.Fatalf("expected SimuDone for MoveObject, got %v (%v)", mResp.Type, mResp.Data)
		}
		gResp := ask(com.SIMU_GetObjects, nil)
		if gResp.Type != com.SimuObjectsList {
			t.Fatalf("GetObjects failed: %v", gResp.Type)
		}
	}
	ask(com.SIMU_Stop, nil)
}

func TestPOINodesInitAndSave(t *testing.T) {
	s := NewSimulation()
	simuIn := make(chan com.SimuRequest)
	NewSimuMicroService(s, simuIn).Start()

	ask := func(reqType com.SimuRequestType, data any) com.SimuResponse {
		out := make(chan com.SimuResponse)
		simuIn <- *com.NewSimuRequest(reqType, out, data)
		return <-out
	}

	bf := ask(com.SIMU_AddPedestrianNode, com.AddNodeParams{X: 0, Y: 0, Radius: 10, Tags: []string{"POI", "BF"}}).Data.(*graph.Node)
	mid := ask(com.SIMU_AddPedestrianNode, com.AddNodeParams{X: 50, Y: 0, Radius: 10}).Data.(*graph.Node)
	pic := ask(com.SIMU_AddPedestrianNode, com.AddNodeParams{X: 100, Y: 0, Radius: 10, Tags: []string{"POI", "Pic"}}).Data.(*graph.Node)
	ask(com.SIMU_AddPedestrianArc, com.AddArcParams{InID: bf.GetId(), OutID: mid.GetId()})
	ask(com.SIMU_AddPedestrianArc, com.AddArcParams{InID: mid.GetId(), OutID: pic.GetId()})

	if !bf.HasTag("POI") || !bf.HasTag("BF") || mid.HasTag("POI") {
		t.Fatalf("unexpected tags: bf=%v mid=%v", bf.GetTags(), mid.GetTags())
	}

	s.InitAgents(0, 5, nil)
	for _, a := range s.GetAgents() {
		pos := a.GetPos()
		if pos != bf.GetPose() && pos != pic.GetPose() {
			t.Fatalf("expected pedestrian spawn at BF or Pic POI, got %v", pos)
		}
	}

	// Vérifie la persistance JSON des tags sur le graphe voiture
	n := ask(com.SIMU_AddNode, com.AddNodeParams{X: 10, Y: 20, Radius: 10, Tags: []string{"POI", "Nord"}}).Data.(*graph.Node)
	raw, err := s.GetGraph().ExportGraph()
	if err != nil {
		t.Fatalf("ExportGraph failed: %v", err)
	}
	loaded, err := graph.ImportGraph(raw)
	if err != nil {
		t.Fatalf("ImportGraph failed: %v", err)
	}
	ln := loaded.GetNodeByID(n.GetId())
	if ln == nil || !ln.HasTag("POI") || !ln.HasTag("Nord") {
		t.Fatalf("expected tags persisted after import, got %v", ln)
	}
}

func TestLoadGraphsMicroService(t *testing.T) {
	s := NewSimulation()
	e, err := s.CreateEnvironment(graph.NewVec2f(1000, 1000), nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}

	simuIn := make(chan com.SimuRequest)
	NewSimuMicroService(s, simuIn).Start()

	ask := func(reqType com.SimuRequestType, data any) com.SimuResponse {
		out := make(chan com.SimuResponse)
		simuIn <- *com.NewSimuRequest(reqType, out, data)
		return <-out
	}

	// Empty request should fail.
	if resp := ask(com.SIMU_LoadGraphs, com.LoadGraphsParams{}); resp.Type != com.SimuError {
		t.Fatalf("expected SimuError for empty LoadGraphsParams, got %v", resp.Type)
	}

	// Create an old road that should become orphaned when a new car graph is loaded.
	old1 := s.AddNode(0, 0, 10)
	old2 := s.AddNode(50, 0, 10)
	oldRoad := s.AddRoad(old1.GetId(), old2.GetId())
	if oldRoad == nil {
		t.Fatal("AddRoad should succeed")
	}

	carGraph := graph.NewGraph()
	c1 := carGraph.CreateNode(100, 100, 15)
	c1.AddTag("POI")
	c2 := carGraph.CreateNode(200, 100, 15)
	carGraph.AddConnection(c1.GetId(), c2.GetId())
	carData := carGraph.ToGraphData()

	pedGraph := graph.NewGraph()
	p1 := pedGraph.CreateNode(10, 200, 10)
	p2 := pedGraph.CreateNode(90, 200, 10)
	pedGraph.AddConnection(p1.GetId(), p2.GetId())
	pedData := pedGraph.ToGraphData()

	resp := ask(com.SIMU_LoadGraphs, com.LoadGraphsParams{
		Car:        &carData,
		Pedestrian: &pedData,
	})
	if resp.Type != com.SimuDone {
		t.Fatalf("expected SimuDone for SIMU_LoadGraphs, got %v (%v)", resp.Type, resp.Data)
	}

	if len(s.GetGraph().GetNodes()) != 2 || len(s.GetGraph().GetArcs()) != 1 {
		t.Fatalf("unexpected car graph after load: %d nodes, %d arcs", len(s.GetGraph().GetNodes()), len(s.GetGraph().GetArcs()))
	}
	if s.GetPedestrianGraph() == nil || len(s.GetPedestrianGraph().GetNodes()) != 2 || len(s.GetPedestrianGraph().GetArcs()) != 1 {
		t.Fatalf("unexpected pedestrian graph after load")
	}
	if e.GetClosestCarNode(graph.NewVec2f(102, 102)) == nil {
		t.Fatal("expected env car graph to be synced")
	}
	if e.GetClosestPedestrianNode(graph.NewVec2f(12, 202)) == nil {
		t.Fatal("expected env pedestrian graph to be synced")
	}
	if s.GetObjectByID(oldRoad.GetId()) != nil {
		t.Fatal("expected old road to be cleaned up after loading new car graph")
	}
}
