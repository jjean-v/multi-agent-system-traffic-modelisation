package simu

import (
	"encoding/json"
	"os"
	"project/internal/graph"
	"project/internal/obj"
)

type ObjectData struct {
	Type string   `json:"type"`
	ID   int      `json:"id"`
	X    float32  `json:"x"`
	Y    float32  `json:"y"`
	Tags []string `json:"tags,omitempty"`

	// Champs pour Road
	InID  uint `json:"inId,omitempty"`
	OutID uint `json:"outId,omitempty"`

	// Champs pour Roundabout
	InIDs   []uint          `json:"inIds,omitempty"`
	OutIDs  []uint          `json:"outIds,omitempty"`
	NodeIDs []uint          `json:"nodeIds,omitempty"`
	Schema  json.RawMessage `json:"schema,omitempty"`

	// Champs pour RoadSign
	ArcID          uint          `json:"arcId,omitempty"`
	State          obj.SignState `json:"state,omitempty"`
	Elapsed        float64       `json:"elapsed,omitempty"`
	GreenDuration  float64       `json:"greenDuration,omitempty"`
	OrangeDuration float64       `json:"orangeDuration,omitempty"`
	RedDuration    float64       `json:"redDuration,omitempty"`

	// Champs pour Wall
	Width  float32 `json:"width,omitempty"`
	Height float32 `json:"height,omitempty"`
}

type SimulationData struct {
	Graph       graph.GraphData      `json:"graph"`
	Objects     []ObjectData         `json:"objects"`
	LightGroups []*TrafficLightGroup `json:"lightGroups,omitempty"`
}

func tagsToStrings(tags []obj.Tag) []string {
	res := make([]string, 0, len(tags))
	for _, t := range tags {
		res = append(res, string(t))
	}
	return res
}

func stringsToTags(raw []string) []obj.Tag {
	res := make([]obj.Tag, 0, len(raw))
	for _, s := range raw {
		res = append(res, obj.Tag(s))
	}
	return res
}

func (s *Simulation) ExportSimulation() ([]byte, error) {
	data := SimulationData{
		Graph:       s.graph.ToGraphData(),
		Objects:     make([]ObjectData, 0, len(s.objects)),
		LightGroups: s.lightGroups,
	}

	for _, o := range s.objects {
		pos := o.GetPos()
		item := ObjectData{
			ID:   o.GetId(),
			X:    pos.GetX(),
			Y:    pos.GetY(),
			Tags: tagsToStrings(o.GetTags().GetTags()),
		}

		switch v := o.(type) {
		case *obj.Road:
			item.Type = "road"
			item.InID = v.GetInID()
			item.OutID = v.GetOutID()
		case *obj.Roundabout:
			item.Type = "roundabout"
			item.InIDs = v.GetInIDs()
			item.OutIDs = v.GetOutIDs()
			item.NodeIDs = v.GetNodeIDs()
			if len(v.GetSchema()) > 0 {
				item.Schema = json.RawMessage(v.GetSchema())
			}
		case *obj.RoadSign:
			item.Type = "roadsign"
			item.ArcID = v.GetArcID()
			item.State = v.GetState()
			item.Elapsed = v.GetElapsed()
			item.GreenDuration = v.GetGreenDuration()
			item.OrangeDuration = v.GetOrangeDuration()
			item.RedDuration = v.GetRedDuration()
		case *obj.Wall:
			item.Type = "wall"
			item.Width = v.GetWidth()
			item.Height = v.GetHeight()
		default:
			item.Type = "base"
		}

		data.Objects = append(data.Objects, item)
	}

	return json.MarshalIndent(data, "", "  ")
}

func (s *Simulation) SaveToFile(path string) error {
	raw, err := s.ExportSimulation()
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0644)
}

func ImportSimulation(raw []byte) (*Simulation, error) {
	var data SimulationData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}

	sim := NewSimulation()
	sim.graph = graph.GraphFromData(data.Graph)

	for _, item := range data.Objects {
		pos := graph.NewVec2f(item.X, item.Y)
		tags := stringsToTags(item.Tags)

		var created obj.Object
		switch item.Type {
		case "road":
			r := obj.NewRoad(item.ID, pos, item.InID, item.OutID)
			for _, t := range tags {
				r.GetTags().Add(t)
			}
			created = r
		case "roundabout":
			var schema []byte
			if len(item.Schema) > 0 {
				schema = []byte(item.Schema)
			}
			rb := obj.NewRoundabout(item.ID, pos, item.InIDs, item.OutIDs, item.NodeIDs, schema)
			for _, t := range tags {
				rb.GetTags().Add(t)
			}
			created = rb
		case "roadsign":
			rs := obj.NewRoadSign(item.ID, pos, item.ArcID, tags...)
			rs.SetTrafficLightDurations(item.GreenDuration, item.OrangeDuration, item.RedDuration)
			if item.State != "" {
				rs.SetState(item.State)
			}
			rs.SetElapsed(item.Elapsed)
			created = rs
		case "wall":
			w := obj.NewWall(item.ID, pos, item.Width, item.Height)
			for _, t := range tags {
				w.GetTags().Add(t)
			}
			created = w
		default:
			created = obj.NewObject(item.ID, pos, tags...)
		}

		sim.AddObject(created)
	}

	for _, g := range data.LightGroups {
		if g == nil {
			continue
		}
		if g.ID >= sim.nextLightGroupID {
			sim.nextLightGroupID = g.ID + 1
		}
		sim.lightGroups = append(sim.lightGroups, g)
	}

	sim.CleanupOrphans()
	return sim, nil
}

func LoadFromFile(path string) (*Simulation, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ImportSimulation(raw)
}
