package gui

import (
	"bytes"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	Title                   = "Simulation du rond-point de BF"
	LabelHomeCreativeButton = "Creative Mode"
	TitleSize               = 64
	TitleY                  = 300
	HomeButtonX             = (ScreenW - HomeButtonW) / 2
	HomeButtonW             = 320
	HomeButtonH             = 50
	HomeSpaceBetweenButtons = 20
	HomeStepBetweenButtons  = HomeButtonH + HomeSpaceBetweenButtons
	HomeCreativeButtonY     = TitleY + 150
	HomeFileButtonY         = HomeCreativeButtonY + HomeStepBetweenButtons
)

var homeTitle *text.GoTextFace

func (g *Game) initHome() {
	g.homeScreen = true
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Println("error font:", err)
	} else {
		homeTitle = &text.GoTextFace{Source: src, Size: TitleSize}
	}
	g.homeCreativeButton = NewButton(HomeButtonX, HomeCreativeButtonY, HomeButtonW, HomeButtonH, LabelHomeCreativeButton, func() {
		g.homeScreen = false
		if !g.creativeMode {
			g.setCreativeMode()
		}
	}, buttonColor, buttonColorHover)

	for i, file := range filesSave {
		path := file.path
		y := float32(HomeFileButtonY + i*HomeStepBetweenButtons)
		g.homeFilesButtons = append(g.homeFilesButtons, NewButton(HomeButtonX, y, HomeButtonW, HomeButtonH, "Load: "+file.label, func() {
			g.loadGraph(path)
			g.homeScreen = false
		}, buttonColor, buttonColorHover))
	}
}

func (g *Game) updateHome() {
	g.homeCreativeButton.Update()
	for _, b := range g.homeFilesButtons {
		b.Update()
	}
}

func (g *Game) drawHome(screen *ebiten.Image) {
	screen.Fill(backgroundColor)
	w, _ := text.Measure(Title, homeTitle, 0)
	op := &text.DrawOptions{}
	op.GeoM.Translate((ScreenW-w)/2, TitleY)
	op.ColorScale.ScaleWithColor(confirmBoxColor)
	text.Draw(screen, Title, homeTitle, op)
	g.homeCreativeButton.Draw(screen)
	for _, b := range g.homeFilesButtons {
		b.Draw(screen)
	}
}
