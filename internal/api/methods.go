package api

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
