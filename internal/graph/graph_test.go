package graph

import "testing"

func TestAddAndDeleteArc(t *testing.T) {
	g := NewGraph()
	n1 := g.CreateNode(0, 0, 1)
	n2 := g.CreateNode(10, 0, 1)

	if !g.AddConnection(n1.id, n2.id) {
		t.Fatal("AddConnection should succeed")
	}
	if g.AddConnection(n1.id, 99) {
		t.Fatal("AddConnection with unknown node should fail")
	}
	if len(g.arcs) != 1 || len(n1.arcs) != 1 {
		t.Fatalf("expected 1 arc in map and in node, got %d / %d", len(g.arcs), len(n1.arcs))
	}

	arc := n1.arcs[0]
	if arc.from != n1 || arc.nextNode != n2 {
		t.Fatal("arc from/nextNode wrong")
	}
	if g.GetArcByID(arc.id) != arc {
		t.Fatal("arc in map and in node should be the same pointer")
	}

	if !g.DeleteArc(arc.id) {
		t.Fatal("DeleteArc should succeed")
	}
	if len(g.arcs) != 0 || len(n1.arcs) != 0 {
		t.Fatalf("arc not removed everywhere: %d / %d", len(g.arcs), len(n1.arcs))
	}
	if g.DeleteArc(arc.id) {
		t.Fatal("deleting twice should fail")
	}
}

func TestExportImportAndSubGraph(t *testing.T) {
	g := NewGraph()
	n1 := g.CreateNode(0, 0, 10)
	n2 := g.CreateNode(50, 0, 10)
	g.AddConnection(n1.id, n2.id)
	r := NewRule(50, PriorityRoad, 0)
	n1.arcs[0].SetRule(&r)

	raw, err := g.ExportGraph()
	if err != nil {
		t.Fatalf("ExportGraph failed: %v", err)
	}

	g2, err := ImportGraph(raw)
	if err != nil {
		t.Fatalf("ImportGraph failed: %v", err)
	}
	if len(g2.nodes) != 2 || len(g2.arcs) != 1 {
		t.Fatalf("expected 2 nodes and 1 arc, got %d / %d", len(g2.nodes), len(g2.arcs))
	}
	origArcID := n1.arcs[0].GetId()
	if g2.GetArcByID(origArcID) == nil {
		t.Fatalf("expected arc ID %d to be preserved after ImportGraph", origArcID)
	}

	tpl := GraphData{
		Nodes: []NodeData{
			{ID: 0, X: 0, Y: 0, Radius: 10},
			{ID: 1, X: 20, Y: 0, Radius: 10},
		},
		Arcs: []ArcData{
			{From: 0, To: 1},
		},
		InIDs:  []uint{0},
		OutIDs: []uint{1},
	}

	inIDs, outIDs, nodeIDs := g2.AddSubGraph(tpl, NewVec2f(100, 100))
	if len(nodeIDs) != 2 || len(inIDs) != 1 || len(outIDs) != 1 {
		t.Fatalf("unexpected subgraph ids: %v / %v / %v", inIDs, outIDs, nodeIDs)
	}
	if len(g2.nodes) != 4 || len(g2.arcs) != 2 {
		t.Fatalf("expected 4 nodes and 2 arcs, got %d / %d", len(g2.nodes), len(g2.arcs))
	}
}
