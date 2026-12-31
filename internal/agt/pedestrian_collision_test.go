package agt

import (
	"io"
	"log"
	"math"
	"os"
	"testing"

	"project/internal/graph"
	"project/internal/utils"
)

// Tolérance sur le chevauchement pendant les simulations (en pixels).
// Chaque agent corrige sa position par rapport à la position ACTUELLE des
// autres, qui bougent aussi pendant le même tick : un petit chevauchement
// résiduel de l'ordre d'un pas de déplacement est donc attendu.
const maxAllowedOverlap = 1.0

const eps = 1e-3

// Coupe les logs "Is Deliberating" / "Is Acting" pendant les tests.
func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

// ---------- Helpers ----------

func newTestPedestrian(id int, x, y float32) *Pedestrian {
	minFov := utils.NewFieldOfVision(1.5, 17.5)
	maxFov := utils.NewFieldOfVision(4.5, 52.5)

	p := NewPedestrian(id, graph.NewVec2f(x, y), 25, 30, 90, 120, minFov, maxFov, nil, nil)
	p.hitbox = 5
	return p
}

func dist(a, b graph.Vec2f) float32 {
	return a.Sub(b).GetLength()
}

// Plus gros chevauchement entre deux piétons de la liste (0 si aucun).
func maxOverlap(peds []*Pedestrian) float32 {
	var worst float32
	for i := 0; i < len(peds); i++ {
		for j := i + 1; j < len(peds); j++ {
			minDist := float32(peds[i].hitbox + peds[j].hitbox)
			if o := minDist - dist(peds[i].pos, peds[j].pos); o > worst {
				worst = o
			}
		}
	}
	return worst
}

// Un tick de simulation sans environnement : on remplit la mémoire à la main
// (Percept bloquerait sur askEnv), puis tout le monde délibère, puis tout le
// monde agit, comme dans la vraie boucle.
func step(peds []*Pedestrian) {
	for _, p := range peds {
		others := make([]Agent, 0, len(peds)-1)
		for _, o := range peds {
			if o != p {
				others = append(others, o)
			}
		}
		p.memory.SetAgentsAroundMe(others)
	}
	for _, p := range peds {
		p.Deliberate()
	}
	for _, p := range peds {
		p.Act()
	}
}

// ---------- computeCorrection : cas unitaires ----------

func TestCorrection_NoNeighbor(t *testing.T) {
	p := newTestPedestrian(1, 0, 0)

	c := p.computeCorrection(p.pos)

	if c.GetLengthSquared() != 0 {
		t.Errorf("correction attendue nulle sans voisin, obtenu %v", c)
	}
}

func TestCorrection_NoOverlap(t *testing.T) {
	p := newTestPedestrian(1, 0, 0)
	other := newTestPedestrian(2, 20, 0) // minDist = 10, distance = 20
	p.memory.SetAgentsAroundMe([]Agent{other})

	c := p.computeCorrection(p.pos)

	if c.GetLengthSquared() != 0 {
		t.Errorf("correction attendue nulle sans chevauchement, obtenu %v", c)
	}
}

func TestCorrection_ResolvesOverlap(t *testing.T) {
	p := newTestPedestrian(1, 0, 0)
	other := newTestPedestrian(2, 6, 0) // chevauchement de 4
	p.memory.SetAgentsAroundMe([]Agent{other})

	nextPos := p.pos
	corrected := nextPos.Add(p.computeCorrection(nextPos))

	minDist := float32(p.hitbox + other.hitbox)
	if d := dist(corrected, other.pos); d < minDist-eps {
		t.Errorf("toujours en collision après correction : distance %.3f < %.3f", d, minDist)
	}
	if dist(corrected, other.pos) <= dist(nextPos, other.pos) {
		t.Errorf("la correction n'éloigne pas de l'autre agent : %v", corrected)
	}
}

func TestCorrection_SamePosition(t *testing.T) {
	p := newTestPedestrian(1, 0, 0)
	other := newTestPedestrian(2, 0, 0) // positions identiques
	p.memory.SetAgentsAroundMe([]Agent{other})

	c := p.computeCorrection(p.pos)

	minDist := float32(p.hitbox + other.hitbox)
	if l := c.GetLength(); math.Abs(float64(l-minDist)) > eps {
		t.Errorf("correction de longueur %.3f attendue, obtenu %.3f", minDist, l)
	}
}

func TestCorrection_TwoNeighbors(t *testing.T) {
	p := newTestPedestrian(1, 0, 0)
	a := newTestPedestrian(2, 6, 0)
	b := newTestPedestrian(3, 0, 6)
	p.memory.SetAgentsAroundMe([]Agent{a, b})

	corrected := p.pos.Add(p.computeCorrection(p.pos))

	for _, o := range []*Pedestrian{a, b} {
		minDist := float32(p.hitbox + o.hitbox)
		if d := dist(corrected, o.pos); d < minDist-eps {
			t.Errorf("toujours en collision avec l'agent %d : distance %.3f < %.3f", o.id, d, minDist)
		}
	}
}

// ---------- Simulations sur plusieurs ticks ----------

// Deux piétons qui se croisent de face, légèrement décalés.
func TestSimulation_HeadOn(t *testing.T) {
	gr := graph.NewGraph()

	p1 := newTestPedestrian(1, 0, 0)
	p1.itinary.Push(gr.CreateNode(200, 0, 5))

	p2 := newTestPedestrian(2, 200, 2)
	p2.itinary.Push(gr.CreateNode(0, 2, 5))

	peds := []*Pedestrian{p1, p2}

	var worst float32
	for tick := 0; tick < 300; tick++ { // 10 s à 30 TPS
		step(peds)
		if o := maxOverlap(peds); o > worst {
			worst = o
		}
	}

	t.Logf("chevauchement max : %.3f px", worst)
	t.Logf("positions finales : p1 %v, p2 %v", p1.pos, p2.pos)

	if worst > maxAllowedOverlap {
		t.Errorf("chevauchement max %.3f px > tolérance %.3f px", worst, maxAllowedOverlap)
	}
	if !p1.itinary.IsEmpty() || !p2.itinary.IsEmpty() {
		t.Errorf("les piétons n'ont pas atteint leur cible en 10 s (bloqués l'un contre l'autre ?)")
	}
}

// Dix piétons partant d'une grille, tous vers le même nœud.
func TestSimulation_Crowd(t *testing.T) {
	gr := graph.NewGraph()
	target := gr.CreateNode(300, 300, 20)

	var peds []*Pedestrian
	for i := 0; i < 10; i++ {
		x := float32(50 + (i%5)*15)
		y := float32(50 + (i/5)*15)
		p := newTestPedestrian(i, x, y)
		p.itinary.Push(target)
		peds = append(peds, p)
	}

	var worst float32
	for tick := 0; tick < 450; tick++ { // 15 s à 30 TPS
		step(peds)
		if o := maxOverlap(peds); o > worst {
			worst = o
		}
	}

	t.Logf("chevauchement max : %.3f px", worst)
	t.Logf("chevauchement à la fin : %.3f px", maxOverlap(peds))

	if worst > maxAllowedOverlap {
		t.Errorf("chevauchement max %.3f px > tolérance %.3f px", worst, maxAllowedOverlap)
	}
}
