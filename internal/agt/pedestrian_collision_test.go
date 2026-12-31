package agt

import (
	"io"
	"log"
	"math"
	"os"
	"testing"

	"project/internal/com"
	"project/internal/graph"
	"project/internal/utils"
)

// Tolérance sur le chevauchement pendant les simulations (en pixels).
// Chaque agent ne corrige que la moitié du chevauchement, à partir de la
// position des autres au début du tick, alors qu'ils bougent aussi : de face,
// il reste donc jusqu'à un pas de déplacement (60 px/s à 30 TPS = 2 px).
const maxAllowedOverlap = 2.0

const eps = 1e-3

// Coupe les logs "Is Deliberating" / "Is Acting" pendant les tests.
func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

// ---------- Helpers ----------

func newTestPedestrian(id int, x, y float32) *Pedestrian {
	// min == max : les gaussiennes renvoient toujours la même valeur,
	// donc les tests donnent le même résultat à chaque lancement.
	fov := utils.NewFieldOfVision(3, 35)

	return NewPedestrian(id, graph.NewVec2f(x, y), 5, 60, 60, 120, fov, fov, nil, nil)
}

// Remplit la mémoire de p avec les résumés des autres piétons.
func setNeighbors(p *Pedestrian, others ...*Pedestrian) {
	summaries := make([]BaseAgentSummary, 0, len(others))
	for _, o := range others {
		summaries = append(summaries, o.GetSummary())
	}
	p.memory.SetAgentsAroundMe(summaries)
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
	// Act envoie un rapport : il faut un channel avec assez de place pour tout
	// le monde, sinon il bloque (personne ne lit les rapports ici).
	reports := make(chan com.Report, len(peds))

	for _, p := range peds {
		others := make([]*Pedestrian, 0, len(peds)-1)
		for _, o := range peds {
			if o != p {
				others = append(others, o)
			}
		}
		setNeighbors(p, others...)
		p.memory.SetReportChan(reports)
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
	setNeighbors(p, other)

	c := p.computeCorrection(p.pos)

	if c.GetLengthSquared() != 0 {
		t.Errorf("correction attendue nulle sans chevauchement, obtenu %v", c)
	}
}

// Chaque piéton corrige la moitié du chevauchement : c'est quand les deux
// appliquent leur correction que la collision est résolue.
func TestCorrection_ResolvesOverlap(t *testing.T) {
	p := newTestPedestrian(1, 0, 0)
	other := newTestPedestrian(2, 6, 0) // chevauchement de 4
	setNeighbors(p, other)
	setNeighbors(other, p)

	c := p.computeCorrection(p.pos)
	cOther := other.computeCorrection(other.pos)

	if l := c.GetLength(); math.Abs(float64(l-2)) > eps {
		t.Errorf("correction de longueur 2 attendue (moitié du chevauchement), obtenu %.3f", l)
	}

	minDist := float32(p.hitbox + other.hitbox)
	if d := dist(p.pos.Add(c), other.pos.Add(cOther)); d < minDist-eps {
		t.Errorf("toujours en collision après les deux corrections : distance %.3f < %.3f", d, minDist)
	}
}

func TestCorrection_SamePosition(t *testing.T) {
	p := newTestPedestrian(1, 0, 0)
	other := newTestPedestrian(2, 0, 0) // positions identiques
	setNeighbors(p, other)

	c := p.computeCorrection(p.pos)

	// Chevauchement total, dont p corrige la moitié (direction aléatoire).
	want := float32(p.hitbox+other.hitbox) / 2
	if l := c.GetLength(); math.Abs(float64(l-want)) > eps {
		t.Errorf("correction de longueur %.3f attendue, obtenu %.3f", want, l)
	}
}

// Les corrections des deux voisins s'additionnent : 2 px vers la gauche
// à cause de a, 2 px vers le haut à cause de b.
func TestCorrection_TwoNeighbors(t *testing.T) {
	p := newTestPedestrian(1, 0, 0)
	a := newTestPedestrian(2, 6, 0) // chevauchement de 4
	b := newTestPedestrian(3, 0, 6) // chevauchement de 4
	setNeighbors(p, a, b)

	c := p.computeCorrection(p.pos)

	want := graph.NewVec2f(-2, -2)
	if dist(c, want) > eps {
		t.Errorf("correction attendue %v, obtenu %v", want, c)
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
