package graph

import (
	"log"
	"math"
)

type Graph struct {
	nodes map[uint]*Node
	arcs  map[uint]*Arc

	nextNodeID uint
	nextArcID  uint
}

func NewGraph() Graph {
	return Graph{
		nodes: make(map[uint]*Node),
		arcs:  make(map[uint]*Arc),
	}
}

func (g *Graph) GetNodeByID(id uint) *Node {
	return g.nodes[id]
}

func (g *Graph) GetArcByID(id uint) *Arc {
	return g.arcs[id]
}

func (g *Graph) GetNodes() map[uint]*Node {
	return g.nodes
}

func (g *Graph) GetArcs() map[uint]*Arc {
	return g.arcs
}

func (g *Graph) CreateNode(x int, y int, radius uint) *Node {
	n := NewNode(g.nextNodeID, NewVec2f(float32(x), float32(y)), radius)
	g.nextNodeID++
	g.nodes[n.id] = n
	return n
}

func (g *Graph) CreateArc(from *Node, NextNode *Node) *Arc {
	arc := NewArc(g.nextArcID, nil, from, NextNode)
	g.nextArcID++
	g.arcs[arc.id] = arc
	return arc
}

func (g *Graph) AddConnection(N1 uint, N2 uint) bool {
	if g.GetNodeByID(N1) == nil || g.GetNodeByID(N2) == nil {
		return false
	} else if N1 == N2 {
		log.Println("Connexion au même noeud interdite")
		return false
	}
	from := g.GetNodeByID(N1)
	if from.IsConnectedTo(N2) {
		log.Println("Arc déjà existant entre ces deux noeuds")
		return false
	} else {
		from.AddArc(g.CreateArc(from, g.GetNodeByID(N2)))
		return true
	}
}

func (g *Graph) AddConnectionWithID(arcID uint, N1 uint, N2 uint) bool {
	if g.GetNodeByID(N1) == nil || g.GetNodeByID(N2) == nil {
		return false
	}
	if N1 == N2 {
		log.Println("Connexion au même noeud interdite")
		return false
	}
	if g.GetArcByID(arcID) != nil {
		return false
	}
	from := g.GetNodeByID(N1)
	if from.IsConnectedTo(N2) {
		log.Println("Arc déjà existant entre ces deux noeuds")
		return false
	}
	arc := NewArc(arcID, nil, from, g.GetNodeByID(N2))
	if arcID >= g.nextArcID {
		g.nextArcID = arcID + 1
	}
	g.arcs[arc.id] = arc
	from.AddArc(arc)
	return true
}

func (g *Graph) DeleteArc(ArcID uint) bool {
	arc := g.GetArcByID(ArcID)
	if arc == nil {
		return false
	}
	arc.from.RemoveArc(arc)
	delete(g.arcs, ArcID)
	return true
}

func (g *Graph) DeleteNode(nodeId uint) bool {
	node := g.GetNodeByID(nodeId)
	var arcToDelete []uint
	if node == nil {
		return false
	}
	// Delete arc from the node
	for _, arc := range node.arcs {
		arcToDelete = append(arcToDelete, arc.id)
	}
	// Delete arc connected to the node
	for _, node := range g.nodes {
		for _, arc := range node.arcs {
			if arc.nextNode.id == nodeId {
				arcToDelete = append(arcToDelete, arc.id)
			}
		}
	}
	for _, idArc := range arcToDelete {
		g.DeleteArc(idArc)
	}
	delete(g.nodes, nodeId)
	return true
}

func (g *Graph) DeleteGraph() bool {
	nodes := g.GetNodes()
	nodeDeleted := true
	if nodes == nil {
		return false
	}
	for _, node := range nodes {
		nodeDeleted = g.DeleteNode(node.GetId())
		if !nodeDeleted {
			return false
		}
	}
	return true
}

func (g *Graph) GetClosestNode(vecPos Vec2f) (*Node, float32) {
	var nearestNode *Node = nil
	var smallestDist float32 = float32(math.Inf(1))

	for _, node := range g.nodes {
		dist := node.pos.GetDistanceWith(vecPos)

		if dist < smallestDist {
			nearestNode = node
			smallestDist = dist
		}
	}

	return nearestNode, smallestDist
}

func (g *Graph) IsThereNode(x float32, y float32, radius uint) *Node {
	vecPos := Vec2f{x: x, y: y}

	closestNode, dist := g.GetClosestNode(vecPos)
	if closestNode == nil {
		return nil
	}

	if dist <= float32(closestNode.radius+radius) {
		return closestNode
	}
	return nil
}

func (g *Graph) GetClosestArc(vecPos Vec2f) (*Arc, float32) {

	var nearestArc *Arc = nil
	var smallestDist float32 = float32(math.Inf(1))

	for _, arc := range g.arcs {
		fromPos := arc.from.GetPose()
		toPos := arc.nextNode.GetPose()
		arcVec := toPos.Sub(fromPos)

		var t float32 = 0
		if lenSq := arcVec.GetLengthSquared(); lenSq > 0 {
			t = vecPos.Sub(fromPos).Dot(arcVec) / lenSq
			t = max(0, min(1, t)) // on reste sur le segment
		}

		closest := fromPos.Add(arcVec.Scale(t))
		dist := closest.GetDistanceWith(vecPos)

		if dist < smallestDist {
			nearestArc = arc
			smallestDist = dist
		}
	}

	return nearestArc, smallestDist
}

func (g *Graph) IsThereArc(x float32, y float32, threshold float32) *Arc {
	vecPos := Vec2f{x: x, y: y}

	closestArc, dist := g.GetClosestArc(vecPos)

	if dist <= float32(threshold) {
		return closestArc
	}

	return nil
}
