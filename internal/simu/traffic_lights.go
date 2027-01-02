package simu

import (
	"project/internal/obj"
	"slices"
)

type TrafficLightGroup struct {
	ID             int     `json:"id"`
	Name           string  `json:"name"`
	Phases         [][]int `json:"phases"`
	CurrentPhase   int     `json:"currentPhase"`
	Step           string  `json:"step"` // "green", "orange", "all_red"
	Elapsed        float64 `json:"elapsed"`
	GreenDuration  float64 `json:"greenDuration"`
	OrangeDuration float64 `json:"orangeDuration"`
	AllRedDuration float64 `json:"allRedDuration"`
}

func (s *Simulation) CreateTrafficLightGroup(name string, green, orange, allRed float64, phases ...[]int) *TrafficLightGroup {
	if len(phases) == 0 {
		return nil
	}
	if green <= 0 {
		green = 5
	}
	if orange <= 0 {
		orange = 2
	}
	if allRed < 0 {
		allRed = 0
	}

	g := &TrafficLightGroup{
		ID:             s.nextLightGroupID,
		Name:           name,
		Phases:         phases,
		CurrentPhase:   0,
		Step:           "green",
		Elapsed:        0,
		GreenDuration:  green,
		OrangeDuration: orange,
		AllRedDuration: allRed,
	}
	s.nextLightGroupID++
	s.lightGroups = append(s.lightGroups, g)
	s.applyTrafficLightGroup(g)
	return g
}

func (s *Simulation) GetTrafficLightGroups() []*TrafficLightGroup {
	return s.lightGroups
}

func (s *Simulation) RemoveTrafficLightGroup(id int) bool {
	idx := slices.IndexFunc(s.lightGroups, func(g *TrafficLightGroup) bool {
		return g.ID == id
	})
	if idx == -1 {
		return false
	}
	s.lightGroups = slices.Delete(s.lightGroups, idx, idx+1)
	return true
}

func (s *Simulation) isControlledByGroup(signID int) bool {
	for _, g := range s.lightGroups {
		for _, phase := range g.Phases {
			if slices.Contains(phase, signID) {
				return true
			}
		}
	}
	return false
}

func (s *Simulation) cleanupTrafficLightGroups() {
	for _, g := range s.lightGroups {
		for i, phase := range g.Phases {
			kept := make([]int, 0, len(phase))
			for _, id := range phase {
				if s.GetObjectByID(id) != nil {
					kept = append(kept, id)
				}
			}
			g.Phases[i] = kept
		}
	}
}

func (s *Simulation) applyTrafficLightGroup(g *TrafficLightGroup) {
	if len(g.Phases) == 0 {
		return
	}
	for i, phase := range g.Phases {
		state := obj.SignStateRed
		if i == g.CurrentPhase {
			switch g.Step {
			case "green":
				state = obj.SignStateGreen
			case "orange":
				state = obj.SignStateOrange
			case "all_red":
				state = obj.SignStateRed
			}
		}
		for _, signID := range phase {
			if rs, ok := s.GetObjectByID(signID).(*obj.RoadSign); ok {
				sState := state
				if sState == obj.SignStateOrange && rs.IsPedestrianLight() {
					sState = obj.SignStateRed
				}
				rs.SetState(sState)
			}
		}
	}
}

func (s *Simulation) updateTrafficLightGroups(dt float64) {
	if dt <= 0 {
		return
	}
	for _, g := range s.lightGroups {
		if len(g.Phases) == 0 {
			continue
		}
		g.Elapsed += dt
		changed := false

		for {
			dur := g.currentStepDuration()
			if dur <= 0 || g.Elapsed < dur {
				break
			}
			g.Elapsed -= dur
			g.nextStep()
			changed = true
		}

		if changed {
			s.applyTrafficLightGroup(g)
		}
	}
}

func (g *TrafficLightGroup) currentStepDuration() float64 {
	switch g.Step {
	case "green":
		return g.GreenDuration
	case "orange":
		return g.OrangeDuration
	case "all_red":
		return g.AllRedDuration
	default:
		return 0
	}
}

func (g *TrafficLightGroup) nextStep() {
	switch g.Step {
	case "green":
		g.Step = "orange"
	case "orange":
		if g.AllRedDuration > 0 {
			g.Step = "all_red"
		} else {
			g.Step = "green"
			g.CurrentPhase = (g.CurrentPhase + 1) % len(g.Phases)
		}
	case "all_red":
		g.Step = "green"
		g.CurrentPhase = (g.CurrentPhase + 1) % len(g.Phases)
	}
}
