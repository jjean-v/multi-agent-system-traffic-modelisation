package gui

import (
	"embed"
	"log"
	"math/rand/v2"
	"project/internal/agt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

//go:embed assets/cars/*.png
var carsFS embed.FS

//go:embed assets/pedestrians/*.png
var pedestriansFS embed.FS

// lecture des docs ebiten + aide de l'IA (Claude) pour la lecture des images png
func loadCarImages() []*ebiten.Image {
	entries, err := carsFS.ReadDir("assets/cars")
	if err != nil {
		log.Fatal(err)
	}
	var imgs []*ebiten.Image
	for _, e := range entries {
		f, err := carsFS.Open("assets/cars/" + e.Name())
		if err != nil {
			log.Fatal(err)
		}
		img, _, err := ebitenutil.NewImageFromReader(f)
		f.Close()
		if err != nil {
			log.Fatal(err)
		}
		imgs = append(imgs, img)
	}
	if len(imgs) == 0 {
		log.Fatal("aucune image de voiture dans assets/cars")
	}
	return imgs
}

// lecture des docs ebiten + aide de l'IA (Claude) pour la lecture des images png
func loadPedestrianImages() []*ebiten.Image {
	entries, err := pedestriansFS.ReadDir("assets/pedestrians")
	if err != nil {
		log.Fatal(err)
	}
	var imgs []*ebiten.Image
	for _, e := range entries {
		f, err := pedestriansFS.Open("assets/pedestrians/" + e.Name())
		if err != nil {
			log.Fatal(err)
		}
		img, _, err := ebitenutil.NewImageFromReader(f)
		f.Close()
		if err != nil {
			log.Fatal(err)
		}
		imgs = append(imgs, img)
	}
	if len(imgs) == 0 {
		log.Fatal("aucune image de piétons dans assets/pedestrians")
	}
	return imgs
}

func (g *Game) AddCar(c *agt.Car) {
	img := g.carImgs[rand.IntN(len(g.carImgs))]
	g.cars = append(g.cars, carSprite{car: c, img: img})
}

func (g *Game) AddPedestrian(p *agt.Pedestrian) {
	img := g.pedestrianImgs[rand.IntN(len(g.pedestrianImgs))]
	g.pedestrians = append(g.pedestrians, pedestrianSprite{pedestrian: p, img: img})
}
