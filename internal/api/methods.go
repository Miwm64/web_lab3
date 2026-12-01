package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Method string

const (
	MethodPing             Method = "ping"
	MethodCreateUser       Method = "createUser"
	MethodLogin            Method = "login"
	MethodLogout           Method = "logout"
	MethodCheckToken       Method = "checkToken"
	MethodGetUserInfo      Method = "getUserInfo"
	MethodUpdatePassword   Method = "updatePassword"
	MethodListUsers        Method = "listUsers"
	MethodUpdateUserRole   Method = "updateUserRole"
	MethodRemoveUser       Method = "removeUser"
	MethodGetAreaDraft     Method = "getAreaDraft"
	MethodSaveAreaDraft    Method = "saveAreaDraft"
	MethodPublishAreaDraft Method = "publishAreaDraft"
	MethodLoadActiveArea   Method = "loadActiveArea"
	MethodLoadAreaVersion  Method = "loadAreaVersion"
	MethodCheckHit         Method = "checkHit"
	MethodCheckBatchHit    Method = "checkBatchHit"
	MethodGetHistory       Method = "getHistory"
)

type accessLevel uint8

const (
	accessPublic accessLevel = iota
	accessOptional
	accessAuthenticated
	accessAdmin
	accessOwner
)

var methodAccess = map[Method]accessLevel{
	MethodPing:             accessPublic,
	MethodCreateUser:       accessPublic,
	MethodLogin:            accessPublic,
	MethodLogout:           accessPublic,
	MethodCheckToken:       accessOptional,
	MethodGetUserInfo:      accessOptional,
	MethodUpdatePassword:   accessAuthenticated,
	MethodListUsers:        accessAdmin,
	MethodUpdateUserRole:   accessAdmin,
	MethodRemoveUser:       accessOwner,
	MethodGetAreaDraft:     accessAdmin,
	MethodSaveAreaDraft:    accessAdmin,
	MethodPublishAreaDraft: accessAdmin,
	MethodLoadActiveArea:   accessAuthenticated,
	MethodLoadAreaVersion:  accessAuthenticated,
	MethodCheckHit:         accessAuthenticated,
	MethodCheckBatchHit:    accessAuthenticated,
	MethodGetHistory:       accessAuthenticated,
}

func checkHit(x, y, r float64) bool {
	half := r / 2

	inQuarterDisk := x <= 0 && y >= 0 && x*x+y*y <= half*half
	inTriangle := x <= 0 && y <= 0 && x+y >= -r
	inRectangle := x >= 0 && x <= r && y >= -half && y <= 0

	return inQuarterDisk || inTriangle || inRectangle
}

const passwordSaltSize = 16
const passwordHashSize = 32

func derivePasswordHash(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, passwordHashSize)
}

func hashPassword(password string) string {
	var salt [passwordSaltSize]byte
	_, _ = rand.Read(salt[:])
	hash := derivePasswordHash(password, salt[:])

	return base64.RawStdEncoding.EncodeToString(salt[:]) + "$" +
		base64.RawStdEncoding.EncodeToString(hash)
}

func verifyPassword(password, stored string) bool {
	stored = strings.TrimPrefix(stored, "$argon2id$v=19$m=19456,t=2,p=1$")

	saltText, hashText, ok := strings.Cut(stored, "$")
	if !ok {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(saltText)
	if err != nil || len(salt) != passwordSaltSize {
		return false
	}

	hash, err := base64.RawStdEncoding.DecodeString(hashText)
	if err != nil || len(hash) != passwordHashSize {
		return false
	}

	return subtle.ConstantTimeCompare(derivePasswordHash(password, salt), hash) == 1
}
