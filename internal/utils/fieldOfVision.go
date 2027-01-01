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

func (fov *FieldOfVision) SetRadius(radius float32) {
	fov.radius = radius
}

func (fov *FieldOfVision) SetAngle(angle float32) {
	fov.angle = angle
}

func (fov *FieldOfVision) Scaled(radiusFactor, angleFactor float32) FieldOfVision {
	return NewFieldOfVision(fov.radius*radiusFactor, fov.angle*angleFactor)
}

func (fov *FieldOfVision) Clamped(lo, hi FieldOfVision) FieldOfVision {
	return NewFieldOfVision(
		min(max(fov.radius, lo.radius), hi.radius),
		min(max(fov.angle, lo.angle), hi.angle),
	)
}

func Middle(a, b FieldOfVision) FieldOfVision {
	return NewFieldOfVision((a.radius+b.radius)/2, (a.angle+b.angle)/2)
}
