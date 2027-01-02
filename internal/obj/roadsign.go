package obj

import "project/internal/graph"

type SignState string

const (
	SignStateGreen    SignState = "green"
	SignStateOrange   SignState = "orange"
	SignStateRed      SignState = "red"
	SignStateStop     SignState = "stop"
	SignStateYield    SignState = "yield"
	SignStateInactive SignState = "inactive"
)

const (
	defaultGreenDuration  = 5.0
	defaultOrangeDuration = 2.0
	defaultRedDuration    = 5.0
)

const (
	TagRoadSign               Tag = "RoadSign"
	TagTrafficLight           Tag = "RoadSign.TrafficLight"
	TagPedestrianTrafficLight Tag = "RoadSign.TrafficLight.Pedestrian"
	TagCrosswalk              Tag = "RoadSign.Crosswalk"
)

type RoadSign struct {
	BaseObject
	arcID          uint
	state          SignState
	elapsed        float64
	greenDuration  float64
	orangeDuration float64
	redDuration    float64
}

func NewRoadSign(id int, pos graph.Vec2f, arcID uint, tags ...Tag) *RoadSign {
	allTags := append([]Tag{"RoadSign"}, tags...)
	rs := &RoadSign{
		BaseObject:     NewBaseObject(id, pos, allTags...),
		arcID:          arcID,
		greenDuration:  defaultGreenDuration,
		orangeDuration: defaultOrangeDuration,
		redDuration:    defaultRedDuration,
	}
	rs.state = rs.defaultStateFromTags()
	return rs
}

func (rs *RoadSign) defaultStateFromTags() SignState {
	switch {
	case rs.GetTags().HasTag("RoadSign.TrafficLight"):
		return SignStateGreen
	case rs.GetTags().HasTag("RoadSign.Stop"):
		return SignStateStop
	case rs.GetTags().HasTag("RoadSign.Yield"):
		return SignStateYield
	default:
		return SignStateInactive
	}
}

func (rs *RoadSign) GetArcID() uint {
	return rs.arcID
}

func (rs *RoadSign) GetState() SignState {
	return rs.state
}

func (rs *RoadSign) SetState(state SignState) {
	rs.state = state
	rs.elapsed = 0
}

func (rs *RoadSign) SetTrafficLightDurations(green, orange, red float64) {
	if green > 0 {
		rs.greenDuration = green
	}
	if orange > 0 {
		rs.orangeDuration = orange
	}
	if red > 0 {
		rs.redDuration = red
	}
}

func (rs *RoadSign) GetElapsed() float64 {
	return rs.elapsed
}

func (rs *RoadSign) SetElapsed(elapsed float64) {
	rs.elapsed = elapsed
}

func (rs *RoadSign) GetGreenDuration() float64 {
	return rs.greenDuration
}

func (rs *RoadSign) GetOrangeDuration() float64 {
	return rs.orangeDuration
}

func (rs *RoadSign) GetRedDuration() float64 {
	return rs.redDuration
}

func (rs *RoadSign) Update(dt float64) {
	if dt <= 0 || !rs.GetTags().HasTag("RoadSign.TrafficLight") {
		return
	}
	rs.elapsed += dt
	for {
		dur := rs.currentPhaseDuration()
		if dur <= 0 || rs.elapsed < dur {
			break
		}
		rs.elapsed -= dur
		rs.advanceTrafficLight()
	}
}

func (rs *RoadSign) currentPhaseDuration() float64 {
	switch rs.state {
	case SignStateGreen:
		return rs.greenDuration
	case SignStateOrange:
		return rs.orangeDuration
	case SignStateRed:
		return rs.redDuration
	default:
		return 0
	}
}

func (rs *RoadSign) IsPedestrianLight() bool {
	return rs.GetTags().HasTag(TagPedestrianTrafficLight)
}

func (rs *RoadSign) advanceTrafficLight() {
	switch rs.state {
	case SignStateGreen:
		if rs.IsPedestrianLight() {
			rs.state = SignStateRed
		} else {
			rs.state = SignStateOrange
		}
	case SignStateOrange:
		rs.state = SignStateRed
	case SignStateRed:
		rs.state = SignStateGreen
	}
}

// Percept helpers for agents.

func (rs *RoadSign) CanPass() bool {
	return rs.state == SignStateGreen || rs.state == SignStateInactive || rs.state == SignStateYield
}

func (rs *RoadSign) MustStop() bool {
	return rs.state == SignStateRed || rs.state == SignStateStop
}

func (rs *RoadSign) MustYield() bool {
	return rs.state == SignStateYield
}

func (rs *RoadSign) IsOrange() bool {
	return rs.state == SignStateOrange
}
