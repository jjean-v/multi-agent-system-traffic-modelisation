package gui

import (
	"math"
	"project/internal/graph"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	PedestrianLength      = 30.0
	PedestrianAngleOffset = math.Pi / 2
)

// fonction inspirée des exemples sur ebitengine.org des sprites
func drawPedestrian(screen, img *ebiten.Image, pos, speed graph.Vec2f) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	scale := PedestrianLength / float64(h)

	vx, vy := float64(speed.GetX()), float64(speed.GetY())
	angle := 0.0 // si vitesse nulle : angle 0 (pieton vers le bas)

	if vx != 0 || vy != 0 {
		angle = math.Atan2(vy, vx) + PedestrianAngleOffset
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2) // permet de centrer l'image à l'origine
	op.GeoM.Scale(scale, scale)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(float64(pos.GetX()), float64(pos.GetY()))
	screen.DrawImage(img, op)
}
