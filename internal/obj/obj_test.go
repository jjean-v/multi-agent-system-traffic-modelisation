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

	rb := NewRoundabout(3, graph.NewVec2f(100, 100), []uint{1, 2}, []uint{3, 4}, []uint{1, 2, 3, 4}, nil)
	if !rb.GetTags().HasTag("Road") || !rb.GetTags().HasTag("Road.Roundabout") {
		t.Fatal("roundabout tags wrong")
	}
	if !rb.HasNode(1) || rb.HasNode(99) || !rb.IsInNode(2) || rb.IsInNode(3) || !rb.IsOutNode(4) || rb.WayCount() != 2 {
		t.Fatal("roundabout helpers wrong")
	}
}
