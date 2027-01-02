package graph

import (
	"encoding/json"
	"os"
	"sort"
)

type NodeData struct {
	ID     uint     `json:"id"`
	X      float32  `json:"x"`
	Y      float32  `json:"y"`
	Radius uint     `json:"radius"`
	Tags   []string `json:"tags,omitempty"`
}

type RuleData struct {
	SpeedLimit  uint           `json:"speedLimit"`
	TrafficLaw  typeTrafficLaw `json:"trafficLaw"`
	Illegalness uint           `json:"illegalness"`
}

type ArcData struct {
	ID   *uint     `json:"id,omitempty"`
	From uint      `json:"from"`
	To   uint      `json:"to"`
	Rule *RuleData `json:"rule,omitempty"`
}

type GraphData struct {
	Nodes  []NodeData `json:"nodes"`
	Arcs   []ArcData  `json:"arcs"`
	InIDs  []uint     `json:"inIds,omitempty"`
	OutIDs []uint     `json:"outIds,omitempty"`
}

func (g *Graph) ToGraphData() GraphData {
	data := GraphData{
		Nodes: make([]NodeData, 0, len(g.nodes)),
		Arcs:  make([]ArcData, 0, len(g.arcs)),
	}

	for _, n := range g.nodes {
		data.Nodes = append(data.Nodes, NodeData{
			ID:     n.id,
			X:      n.pos.GetX(),
			Y:      n.pos.GetY(),
			Radius: n.radius,
			Tags:   n.tags,
		})
	}
	sort.Slice(data.Nodes, func(i, j int) bool {
		return data.Nodes[i].ID < data.Nodes[j].ID
	})

	for _, a := range g.arcs {
		arcID := a.id
		arcData := ArcData{
			ID:   &arcID,
			From: a.from.id,
			To:   a.nextNode.id,
		}
		if a.rule != nil {
			arcData.Rule = &RuleData{
				SpeedLimit:  a.rule.speedLimit,
				TrafficLaw:  a.rule.trafficLaw,
				Illegalness: a.rule.illegalness,
			}
		}
		data.Arcs = append(data.Arcs, arcData)
	}
	sort.Slice(data.Arcs, func(i, j int) bool {
		if data.Arcs[i].ID != nil && data.Arcs[j].ID != nil {
			return *data.Arcs[i].ID < *data.Arcs[j].ID
		}
		return data.Arcs[i].From < data.Arcs[j].From
	})

	return data
}

func (g *Graph) ExportGraph() ([]byte, error) {
	data := g.ToGraphData()
	return json.MarshalIndent(data, "", "  ")
}

func GraphFromData(data GraphData) Graph {
	g := NewGraph()
	for _, n := range data.Nodes {
		node := NewNode(n.ID, NewVec2f(n.X, n.Y), n.Radius)
		for _, tag := range n.Tags {
			node.AddTag(tag)
		}
		g.nodes[n.ID] = node
		if n.ID >= g.nextNodeID {
			g.nextNodeID = n.ID + 1
		}
	}

	for _, a := range data.Arcs {
		added := false
		if a.ID != nil {
			added = g.AddConnectionWithID(*a.ID, a.From, a.To)
		} else {
			added = g.AddConnection(a.From, a.To)
		}
		if added && a.Rule != nil {
			fromNode := g.GetNodeByID(a.From)
			lastArc := fromNode.arcs[len(fromNode.arcs)-1]
			r := NewRule(a.Rule.SpeedLimit, a.Rule.TrafficLaw, a.Rule.Illegalness)
			lastArc.SetRule(&r)
		}
	}

	return g
}

func ImportGraph(raw []byte) (Graph, error) {
	var data GraphData
	if err := json.Unmarshal(raw, &data); err != nil {
		return NewGraph(), err
	}
	return GraphFromData(data), nil
}

func LoadGraphData(path string) (GraphData, error) {
	var data GraphData
	raw, err := os.ReadFile(path)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(raw, &data)
	return data, err
}

func (g *Graph) AddSubGraph(data GraphData, offset Vec2f) ([]uint, []uint, []uint) {
	idMap := make(map[uint]uint, len(data.Nodes))
	nodeIDs := make([]uint, 0, len(data.Nodes))

	for _, n := range data.Nodes {
		created := g.CreateNode(int(n.X+offset.GetX()), int(n.Y+offset.GetY()), n.Radius)
		created.SetPos(NewVec2f(n.X+offset.GetX(), n.Y+offset.GetY()))
		for _, tag := range n.Tags {
			created.AddTag(tag)
		}
		idMap[n.ID] = created.id
		nodeIDs = append(nodeIDs, created.id)
	}

	for _, a := range data.Arcs {
		fromID, okFrom := idMap[a.From]
		toID, okTo := idMap[a.To]
		if !okFrom || !okTo {
			continue
		}
		if g.AddConnection(fromID, toID) && a.Rule != nil {
			fromNode := g.GetNodeByID(fromID)
			lastArc := fromNode.arcs[len(fromNode.arcs)-1]
			r := NewRule(a.Rule.SpeedLimit, a.Rule.TrafficLaw, a.Rule.Illegalness)
			lastArc.SetRule(&r)
		}
	}

	inIDs := make([]uint, 0, len(data.InIDs))
	for _, id := range data.InIDs {
		if realID, ok := idMap[id]; ok {
			inIDs = append(inIDs, realID)
		}
	}

	outIDs := make([]uint, 0, len(data.OutIDs))
	for _, id := range data.OutIDs {
		if realID, ok := idMap[id]; ok {
			outIDs = append(outIDs, realID)
		}
	}

	return inIDs, outIDs, nodeIDs
}
