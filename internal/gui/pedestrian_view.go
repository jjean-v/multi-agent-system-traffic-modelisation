package gui

import (
	"math"
	"project/internal/agt"
	"project/internal/graph"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	PedestrianLength      = 30.0
	PedestrianAngleOffset = -math.Pi / 2
)

func drawPedestrian(screen, img *ebiten.Image, pos, speed graph.Vec2f) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	scale := PedestrianLength / float64(h)

	vx, vy := float64(speed.GetX()), float64(speed.GetY())
	angle := 0.0

	if vx != 0 || vy != 0 {
		angle = math.Atan2(vy, vx) + PedestrianAngleOffset
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(float64(pos.GetX()), float64(pos.GetY()))
	screen.DrawImage(img, op)
}

func drawPedestrianHitbox(screen *ebiten.Image, pedestrian *agt.Pedestrian) {
	pos := pedestrian.GetPos()
	vector.StrokeCircle(screen, pos.GetX(), pos.GetY(), float32(pedestrian.GetHitbox()), 2, pedestrianHitboxColor, true)
}

func drawPedestrianFov(screen *ebiten.Image, pedestrian *agt.Pedestrian) {
	pos := pedestrian.GetPos()
	speed := pedestrian.GetSpeed()
	fov := pedestrian.GetFieldOfVision()
	dir := math.Pi / 2
	if speed.GetX() != 0 || speed.GetY() != 0 {
		dir = math.Atan2(float64(speed.GetY()), float64(speed.GetX()))
	}
	length := float64(fov.GetRadius())
	half := float64(fov.GetAngle()) / 2 * math.Pi / 180

	x, y := pos.GetX(), pos.GetY()
	for _, a := range []float64{dir - half, dir + half} {
		endX := x + float32(length*math.Cos(a))
		endY := y + float32(length*math.Sin(a))
		vector.StrokeLine(screen, x, y, endX, endY, 2, pedestrianFovColor, true)
	}
}
