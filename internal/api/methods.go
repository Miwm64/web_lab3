package api

type Method string

const (
	MethodPing     Method = "ping"
	MethodCheckHit Method = "checkHit"
)

func checkHit() bool {
	return true
}
