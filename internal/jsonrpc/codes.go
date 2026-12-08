package jsonrpc

const (
	CodeParseError             = -32700
	CodeInvalidRequest         = -32600
	CodeMethodNotFound         = -32601
	CodeInvalidParams          = -32602
	CodeInternalError          = -32603
	CodeUsernameExists         = -32001
	CodeLoginFailed            = -32002
	CodeAuthenticationRequired = -32003
	CodeIncorrectPassword      = -32004
	CodeForbidden              = -32005
	CodeStaleAreaDraft         = -32006
	CodeIdempotencyConflict    = -32007
	CodeNoPublishedArea        = -32020
	CodeAreaVersionMissing     = -32021
	CodeAreaChanged            = -32022
)
