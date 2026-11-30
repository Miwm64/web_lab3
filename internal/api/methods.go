package api

import (
	"crypto/rand"
	"encoding/base64"

	"golang.org/x/crypto/argon2"
)

type Method string

const (
	MethodPing       Method = "ping"
	MethodCheckHit   Method = "checkHit"
	MethodCreateUser Method = "createUser"
)

func checkHit(x, y, r float64) bool {
	half := r / 2
	inQuarterDisk := x <= 0 && y >= 0 && x*x+y*y <= half*half
	inTriangle := x <= 0 && y <= 0 && x+y >= -r
	inRectangle := x >= 0 && x <= r && y >= -half && y <= 0
	return inQuarterDisk || inTriangle || inRectangle
}

func hashPassword(password string) string {
	const memory, iterations, parallelism = 19 * 1024, 2, 1
	var salt [16]byte
	_, _ = rand.Read(salt[:])
	hash := argon2.IDKey([]byte(password), salt[:], iterations, memory, parallelism, 32)

	return base64.RawStdEncoding.EncodeToString(salt[:]) + "$" +
		base64.RawStdEncoding.EncodeToString(hash)
}
