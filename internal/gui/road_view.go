package gui

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"project/internal/com"
	"project/internal/graph"
)

const (
	RoadStepBetweenNode = 80
	LaneOffset          = 30
)

type roadState struct {
	last         graph.Vec2f
	prevA, prevB *graph.Node
	drawing      bool
}

func (g *Game) handleRoadInput() {
	mx, my := ebiten.CursorPosition()
	mouse := graph.NewVec2f(float32(mx), float32(my))

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.road = roadState{last: mouse, drawing: true}
	}
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		g.road.drawing = false
	}
	if !g.road.drawing {
		return
	}

	delta := mouse.Sub(g.road.last)
	if math.Hypot(float64(delta.GetX()), float64(delta.GetY())) < RoadStepBetweenNode {
		return
	}
	dir, err := delta.GetNormalized()
	if err != nil {
		return
	}
	next := g.road.last.Add(dir.Scale(RoadStepBetweenNode))

	twoWay := g.tool == toolRoadTwoWay
	side := graph.NewVec2f(0, 0)
	if twoWay {
		side = graph.NewVec2f(-dir.GetY(), dir.GetX()).Scale(LaneOffset)
	}

	if g.road.prevA == nil {
		g.road.prevA = g.roadNode(g.road.last.Add(side))
		if twoWay {
			g.road.prevB = g.roadNode(g.road.last.Sub(side))
		}
	}

	a := g.roadNode(next.Add(side))
	g.roadArc(g.road.prevA, a)
	g.road.prevA = a

	if twoWay {
		b := g.roadNode(next.Sub(side))
		g.roadArc(b, g.road.prevB)
		g.road.prevB = b
	}

	g.road.last = next
}

func (g *Game) roadGraph() *graph.Graph {
	if g.carGraphMode {
		return g.carGraph
	}
	return g.pedestrianGraph
}

func (g *Game) roadNode(pos graph.Vec2f) *graph.Node {
	gr := g.roadGraph()
	x, y := pos.GetX(), pos.GetY()
	if n := gr.IsThereNode(x, y, 0); n != nil {
		return n
	}
	gr.CreateNode(int(x), int(y), Radius)
	return gr.IsThereNode(x, y, 0)
}

func (g *Game) roadArc(from, to *graph.Node) {
	if from == nil || to == nil || from == to {
		return
	}
	if !g.carGraphMode {
		g.pedestrianGraph.AddConnection(from.GetId(), to.GetId())
		return
	}
	g.askSimu(com.SIMU_AddRoad, com.AddRoadParams{
		InID: from.GetId(), OutID: to.GetId(),
	})
}
