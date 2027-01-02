package gui

import (
	"bytes"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"
)

const labelSize = 18

var labelFont *text.GoTextFace

type Button struct {
	x, y, w, h float32
	label      string
	onClick    func()
	hovered    bool
	color      color.Color
	colorHover color.Color
}

func NewButton(x, y, w, h float32, label string, onClick func(), color, colorHover color.Color) *Button {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Println("error font:", err)
	} else {
		labelFont = &text.GoTextFace{Source: src, Size: labelSize}
	}
	return &Button{x: x, y: y, w: w, h: h, label: label, onClick: onClick, color: color, colorHover: colorHover}
}

func (b *Button) SetLabel(label string) {
	b.label = label
}

func (b *Button) Update() bool {
	mouseX, mouseY := ebiten.CursorPosition()
	fmouseX, fmouseY := float32(mouseX), float32(mouseY)
	b.hovered = fmouseX >= b.x && fmouseX <= b.x+b.w && fmouseY >= b.y && fmouseY <= b.y+b.h
	if b.hovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		b.onClick()
	}
	return b.hovered
}

func (b *Button) Draw(screen *ebiten.Image) {
	c := b.color
	if b.hovered {
		c = b.colorHover
	}
	vector.FillRect(screen, b.x, b.y, b.w, b.h, c, false)

	w, h := text.Measure(b.label, labelFont, 0)
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(b.x+b.w/2)-w/2, float64(b.y+b.h/2)-h/2)
	text.Draw(screen, b.label, labelFont, op)
}
