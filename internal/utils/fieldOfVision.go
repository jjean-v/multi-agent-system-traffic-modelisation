package utils

type FieldOfVision struct {
	radius, angle float32
}

func NewFieldOfVision(radius, angle float32) FieldOfVision {
	return FieldOfVision{radius, angle}
}

func (fov *FieldOfVision) GetRadius() float32 {
	return fov.radius
}

func (fov *FieldOfVision) GetAngle() float32 {
	return fov.angle
}
