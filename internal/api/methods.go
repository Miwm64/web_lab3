package api

import (
	"net/http"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/Miwm64/web_lab3/internal/service"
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

func authorize(user *service.User, access accessLevel) *jsonrpc.Error {
	if access <= accessOptional {
		return nil
	}

	if user == nil {
		return &jsonrpc.Error{
			Code:    jsonrpc.CodeAuthenticationRequired,
			Message: "Authentication required",
		}
	}

	if access == accessAdmin && !auth.IsAdmin(user.Role) {
		return &jsonrpc.Error{
			Code:    jsonrpc.CodeForbidden,
			Message: "Administrator role required",
		}
	}

	if access == accessOwner && user.Role != db.UserRoleOwner {
		return &jsonrpc.Error{
			Code:    jsonrpc.CodeForbidden,
			Message: "Owner role required",
		}
	}

	return nil
}

func (p *Handler) dispatch(
	w http.ResponseWriter,
	r *http.Request,
	req *jsonrpc.Request,
) (any, *jsonrpc.Error) {
	method := Method(*req.Method)
	access, exists := methodAccess[method]

	if !exists {
		return nil, &jsonrpc.Error{
			Code:    jsonrpc.CodeMethodNotFound,
			Message: "Invalid Method",
		}
	}

	ctx := r.Context()

	var user *service.User
	var tokenHash []byte

	if access != accessPublic {
		var rpcErr *jsonrpc.Error

		user, tokenHash, rpcErr = p.authenticate(r)
		if rpcErr != nil {
			return nil, rpcErr
		}

		if rpcErr := authorize(user, access); rpcErr != nil {
			return nil, rpcErr
		}
	}

	switch method {
	case MethodPing:
		return "pong", nil
	case MethodCreateUser:
		return p.handleCreateUser(ctx, req.Params)
	case MethodLogin:
		return p.handleLogin(ctx, w, req.Params)
	case MethodLogout:
		return p.handleLogout(ctx, w, auth.TokenHash(r))
	case MethodCheckToken:
		return user != nil, nil
	case MethodGetUserInfo:
		return user, nil
	case MethodUpdatePassword:
		return p.handleUpdatePassword(ctx, w, user.ID, tokenHash, req.Params)
	case MethodListUsers:
		return p.handleListUsers(ctx)
	case MethodUpdateUserRole:
		return p.handleUpdateUserRole(ctx, *user, req.Params)
	case MethodRemoveUser:
		return p.handleRemoveUser(ctx, req.Params)
	case MethodGetAreaDraft:
		return p.handleGetAreaDraft(ctx)
	case MethodSaveAreaDraft:
		return p.handleSaveAreaDraft(ctx, req.Params)
	case MethodPublishAreaDraft:
		return p.handlePublishAreaDraft(ctx, req.Params)
	case MethodLoadActiveArea:
		return p.handleLoadActiveArea(ctx)
	case MethodLoadAreaVersion:
		return p.handleLoadAreaVersion(ctx, req.Params)
	case MethodCheckHit:
		return p.handleCheckHit(ctx, user.ID, r.Header.Get("Idempotency-Key"), req.Params)
	case MethodCheckBatchHit:
		return p.handleCheckBatchHit(ctx, user.ID, r.Header.Get("Idempotency-Key"), req.Params)
	case MethodGetHistory:
		return p.handleGetHistory(ctx, user.ID, req.Params)
	default:
		return nil, &jsonrpc.Error{
			Code:    jsonrpc.CodeMethodNotFound,
			Message: "Invalid Method",
		}
	}
}
