package gui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"project/internal/com"
	"project/internal/graph"
	"project/internal/obj"
)

const (
	SignRadius  = 15
	SignMaxDist = 10
)

var signTags = map[tool]obj.Tag{
	toolStop:  "RoadSign.Stop",
	toolYield: "RoadSign.Yield",
	toolLight: "RoadSign.TrafficLight",
}

var (
	signRed    = color.RGBA{200, 40, 40, 255}
	signOrange = color.RGBA{235, 150, 30, 255}
	signGreen  = color.RGBA{40, 170, 70, 255}
	signYellow = color.RGBA{240, 220, 60, 255}
	signDark   = color.RGBA{40, 40, 40, 255}
)

func (g *Game) addRoadSign(pos graph.Vec2f) {
	tag, ok := signTags[g.tool]
	if !ok {
		return
	}
	arc := g.carGraph.IsThereArc(pos.GetX(), pos.GetY(), ThresholdArc)

	if arc == nil && g.tool == toolLight {
		arc = g.pedestrianGraph.IsThereArc(pos.GetX(), pos.GetY(), ThresholdArc)
		tag = obj.TagPedestrianTrafficLight
	}
	if arc == nil {
		return
	}

	end := arc.GetNextNode().GetPose()
	dir, err := end.Sub(arc.GetFrom().GetPose()).GetNormalized()
	if err != nil {
		return
	}
	g.askSimu(com.SIMU_PlaceRoadSignNear, com.PlaceRoadSignNearParams{
		Pos: end.Sub(dir.Scale(55)), MaxDist: SignMaxDist, Tags: []obj.Tag{tag},
	})
}

func drawRoadSign(screen *ebiten.Image, rs *obj.RoadSign) {
	pos := rs.GetPos()
	x, y := pos.GetX(), pos.GetY()
	switch {
	case rs.GetTags().HasTag("RoadSign.TrafficLight"):
		c := signRed
		if rs.GetState() == obj.SignStateGreen {
			c = signGreen
		} else if rs.IsOrange() {
			c = signOrange
		}
		vector.FillCircle(screen, x, y, SignRadius+3, signDark, true)
		vector.FillCircle(screen, x, y, SignRadius, c, true)
	case rs.GetTags().HasTag("RoadSign.Stop"):
		vector.FillCircle(screen, x, y, SignRadius, signRed, true)
		ebitenutil.DebugPrintAt(screen, "STOP", int(x)-12, int(y)-8)
	case rs.GetTags().HasTag("RoadSign.Yield"):
		vector.FillCircle(screen, x, y, SignRadius, signYellow, true)
		vector.StrokeCircle(screen, x, y, SignRadius, 3, signRed, true)
	}
}

func drawRoadSignPreview(screen *ebiten.Image, x, y float32) {
	vector.StrokeCircle(screen, x, y, SignRadius, 2, carArcPreviewColor, true)
}
