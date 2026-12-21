package service

import (
	"math"
	"time"
)

type Area struct {
	ID              int64     `json:"id"`
	OffsetX         float64   `json:"offsetX"`
	OffsetY         float64   `json:"offsetY"`
	RotationRadians float64   `json:"rotationRadians"`
	PublishedAt     time.Time `json:"publishedAt"`
}

func validCoordinates(x, y *float64) bool {
	return x != nil && *x >= -5 && *x <= 3 && *x == math.Trunc(*x) &&
		y != nil && *y >= -3 && *y <= 3
}

func validRadius(r *float64) bool {
	return r != nil && *r >= 1 && *r <= 4
}

func (a Area) Contains(x, y, r float64) bool {
	x -= a.OffsetX
	y -= a.OffsetY

	sin, cos := math.Sincos(a.RotationRadians)

	return checkHit(
		cos*x+sin*y,
		cos*y-sin*x,
		r,
	)
}

func checkHit(x, y, r float64) bool {
	half := r / 2

	inQuarterDisk := x <= 0 && y >= 0 && x*x+y*y <= half*half
	inTriangle := x <= 0 && y <= 0 && x+y >= -r
	inRectangle := x >= 0 && x <= r && y >= -half && y <= 0

	return inQuarterDisk || inTriangle || inRectangle
}
