package obj

import (
	"project/internal/graph"
	"testing"
)

func TestTagsAndObjects(t *testing.T) {
	tc := NewTagContainer("RoadSign.TrafficLight", "RoadSign.Stop")
	if !tc.HasTag("RoadSign") {
		t.Fatal("should match parent tag RoadSign")
	}
	if !tc.HasTag("RoadSign.TrafficLight") {
		t.Fatal("should match exact tag")
	}
	if tc.HasTag("Road") {
		t.Fatal("RoadSign should not match Road")
	}

	tc.Remove("RoadSign.Stop")
	if tc.HasTagExact("RoadSign.Stop") {
		t.Fatal("tag should be removed")
	}

	r := NewRoad(1, graph.NewVec2f(10, 20), 0, 1)
	if r.GetId() != 1 || r.GetInID() != 0 || r.GetOutID() != 1 || !r.GetTags().HasTag("Road") {
		t.Fatal("road fields or tag wrong")
	}

	rs := NewRoadSign(2, graph.NewVec2f(5, 5), 3, "RoadSign.TrafficLight")
	if rs.GetArcID() != 3 || !rs.GetTags().HasTag("RoadSign") || !rs.GetTags().HasTag("RoadSign.TrafficLight") {
		t.Fatal("roadsign fields or tags wrong")
	}
	if rs.GetState() != SignStateGreen || !rs.CanPass() || rs.MustStop() {
		t.Fatal("traffic light should start green")
	}
	rs.SetTrafficLightDurations(4, 1, 3)
	rs.Update(4.0)
	if rs.GetState() != SignStateOrange || !rs.IsOrange() {
		t.Fatalf("expected orange after 4s, got %s", rs.GetState())
	}
	rs.Update(1.0)
	if rs.GetState() != SignStateRed || !rs.MustStop() || rs.CanPass() {
		t.Fatalf("expected red after +1s, got %s", rs.GetState())
	}
	rs.Update(3.0)
	if rs.GetState() != SignStateGreen {
		t.Fatalf("expected green after +3s, got %s", rs.GetState())
	}

	stopSign := NewRoadSign(4, graph.NewVec2f(0, 0), 3, "RoadSign.Stop")
	if stopSign.GetState() != SignStateStop || !stopSign.MustStop() || stopSign.CanPass() {
		t.Fatal("stop sign state wrong")
	}
	stopSign.Update(10.0)
	if stopSign.GetState() != SignStateStop {
		t.Fatal("stop sign should stay in stop state on Update")
	}

	yieldSign := NewRoadSign(5, graph.NewVec2f(0, 0), 3, "RoadSign.Yield")
	if yieldSign.GetState() != SignStateYield || !yieldSign.MustYield() || !yieldSign.CanPass() {
		t.Fatal("yield sign state wrong")
	}

	rb := NewRoundabout(3, graph.NewVec2f(100, 100), []uint{1, 2}, []uint{3, 4}, []uint{1, 2, 3, 4}, nil)
	if !rb.GetTags().HasTag("Road") || !rb.GetTags().HasTag("Road.Roundabout") {
		t.Fatal("roundabout tags wrong")
	}
	if !rb.HasNode(1) || rb.HasNode(99) || !rb.IsInNode(2) || rb.IsInNode(3) || !rb.IsOutNode(4) || rb.WayCount() != 2 {
		t.Fatal("roundabout helpers wrong")
	}
}
