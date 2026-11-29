package api

type Method string

const (
	MethodPing     Method = "ping"
	MethodCheckHit Method = "checkHit"
)

func checkHit(x, y, r float64) bool {
	half := r / 2
	inQuarterDisk := x <= 0 && y >= 0 && x*x+y*y <= half*half
	inTriangle := x <= 0 && y <= 0 && x+y >= -r
	inRectangle := x >= 0 && x <= r && y >= -half && y <= 0
	return inQuarterDisk || inTriangle || inRectangle
}
