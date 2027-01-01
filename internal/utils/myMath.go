package utils

import "math/rand/v2"

func Gaussian(lo, hi float32) float32 {
	mean := (lo + hi) / 2
	sigma := (hi - lo) / 6
	return min(max(mean+sigma*float32(rand.NormFloat64()), lo), hi)
}

func GaussianFov(a, b FieldOfVision) FieldOfVision {
	return NewFieldOfVision(Gaussian(a.radius, b.radius), Gaussian(a.angle, b.angle))
}
