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
	toolStop:      "RoadSign.Stop",
	toolYield:     "RoadSign.Yield",
	toolLight:     "RoadSign.TrafficLight",
	toolCrosswalk: "RoadSign.Crosswalk",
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
	signPos := end.Sub(dir.Scale(55))
	if g.tool == toolCrosswalk {
		onRoad := g.carGraph.IsThereArc(pos.GetX(), pos.GetY(), ThresholdArc) != nil
		onPath := g.pedestrianGraph.IsThereArc(pos.GetX(), pos.GetY(), ThresholdArc) != nil
		if onRoad && onPath {
			g.askSimu(com.SIMU_PlaceRoadSignNear, com.PlaceRoadSignNearParams{
				Pos: pos, MaxDist: SignMaxDist, Tags: []obj.Tag{tag},
			})
		}
		return
	}
	g.askSimu(com.SIMU_PlaceRoadSignNear, com.PlaceRoadSignNearParams{
		Pos: signPos, MaxDist: SignMaxDist, Tags: []obj.Tag{tag},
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
		vector.FillCircle(screen, x, y, SignRadius+3, signDark, false)
		vector.FillCircle(screen, x, y, SignRadius, c, false)
	case rs.GetTags().HasTag("RoadSign.Stop"):
		vector.FillCircle(screen, x, y, SignRadius, signRed, false)
		ebitenutil.DebugPrintAt(screen, "STOP", int(x)-12, int(y)-8)
	case rs.GetTags().HasTag("RoadSign.Yield"):
		vector.FillCircle(screen, x, y, SignRadius, signYellow, false)
		vector.StrokeCircle(screen, x, y, SignRadius, 3, signRed, false)
	case rs.GetTags().HasTag("RoadSign.Crosswalk"):
		vector.FillRect(screen, x-15, y-15, 30, 30, signDark, false)
		for i := range 3 {
			vector.FillRect(screen, x-12, y-11+float32(i)*9, 24, 4, color.White, false)
		}
	}
}

func drawRoadSignPreview(screen *ebiten.Image, x, y float32) {
	vector.StrokeCircle(screen, x, y, SignRadius, 2, carArcPreviewColor, true)
}
