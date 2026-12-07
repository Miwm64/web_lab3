package api

import (
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/Miwm64/web_lab3/internal/service"
	"github.com/Miwm64/web_lab3/internal/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	hits     *service.Hits
	areas    *service.Areas
	accounts *service.Accounts
	queries  *db.Queries
	hub      *websocket.Hub
}

func New(pool *pgxpool.Pool) *Handler {
	areas := service.NewAreas(pool)
	return &Handler{
		hits:     service.NewHits(pool, areas),
		areas:    areas,
		accounts: service.NewAccounts(pool),
		queries:  db.New(pool),
		hub:      websocket.NewHub(),
	}
}

func (p *Handler) authenticate(
	r *http.Request,
) (*service.User, []byte, *jsonrpc.Error) {
	row, tokenHash, err := auth.LookupSession(r, p.queries)
	if err != nil {
		return nil, nil, internalError()
	}
	if row == nil {
		return nil, tokenHash, nil
	}
	user := service.User(*row)
	return &user, tokenHash, nil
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

func (p *Handler) HandleAPI(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil || !json.Valid(body) {
		writeError(w, nil, jsonrpc.Error{
			Code:    jsonrpc.CodeParseError,
			Message: "Parse error",
		})
		return
	}

	var req jsonrpc.Request
	err = json.Unmarshal(body, &req)
	if err != nil || req.Version != "2.0" || req.Method == nil ||
		(len(req.Params) > 0 && req.Params[0] != '{' && req.Params[0] != '[') {
		writeError(w, req.ID, jsonrpc.Error{
			Code:    jsonrpc.CodeInvalidRequest,
			Message: "Invalid Request",
		})
		return
	}

	responseData, rpcErr := p.dispatch(w, r, &req)

	if req.ID == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if rpcErr != nil {
		writeJsonRPCError(w, req.ID, *rpcErr)
		return
	}

	writeJSONRpcSuccess(w, responseData, &req)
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
		if cookie, err := r.Cookie(auth.CookieName); err == nil && cookie.Value != "" {
			hash := sha256.Sum256([]byte(cookie.Value))
			tokenHash = hash[:]
		}
		return p.handleLogout(ctx, w, tokenHash)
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
		return p.handleCheckHit(ctx, user.ID, req.Params)
	case MethodCheckBatchHit:
		return p.handleCheckBatchHit(ctx, user.ID, req.Params)
	case MethodGetHistory:
		return p.handleGetHistory(ctx, user.ID, req.Params)
	default:
		return nil, &jsonrpc.Error{
			Code:    jsonrpc.CodeMethodNotFound,
			Message: "Invalid Method",
		}
	}
}

func rpcError(err error) *jsonrpc.Error {
	switch err {
	case nil:
		return nil
	case service.ErrUsernameExists:
		return &jsonrpc.Error{Code: jsonrpc.CodeUsernameExists, Message: "Username already exists"}
	case service.ErrLoginFailed:
		return &jsonrpc.Error{Code: jsonrpc.CodeLoginFailed, Message: "Login failed"}
	case service.ErrAuthenticationRequired:
		return &jsonrpc.Error{Code: jsonrpc.CodeAuthenticationRequired, Message: "Authentication required"}
	case service.ErrSessionChanged:
		return &jsonrpc.Error{Code: jsonrpc.CodeAuthenticationRequired, Message: "Session or password changed"}
	case service.ErrIncorrectPassword:
		return &jsonrpc.Error{Code: jsonrpc.CodeIncorrectPassword, Message: "Incorrect current password"}
	case service.ErrDemoteForbidden:
		return &jsonrpc.Error{Code: jsonrpc.CodeForbidden, Message: "Only the owner can demote another admin"}
	case service.ErrInvalidParams:
		return invalidParams()
	case service.ErrUnknownDraft:
		return &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Unknown draft revision"}
	case service.ErrNoPublishedArea:
		return &jsonrpc.Error{Code: jsonrpc.CodeNoPublishedArea, Message: "No published area"}
	case service.ErrAreaVersionMissing:
		return &jsonrpc.Error{Code: jsonrpc.CodeAreaVersionMissing, Message: "Area version not found"}
	case service.ErrStaleDraft:
		return &jsonrpc.Error{Code: jsonrpc.CodeStaleAreaDraft, Message: "Area draft changed. Reload before saving."}
	default:
		return internalError()
	}
}

func internalError() *jsonrpc.Error {
	return &jsonrpc.Error{
		Code:    jsonrpc.CodeInternalError,
		Message: "Internal error",
	}
}

func invalidParams() *jsonrpc.Error {
	return &jsonrpc.Error{
		Code:    jsonrpc.CodeInvalidParams,
		Message: "Invalid params",
	}
}

func writeError(w http.ResponseWriter, id *int, rpcErr jsonrpc.Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	_ = json.NewEncoder(w).Encode(jsonrpc.ErrorResponse{
		Version: "2.0",
		ID:      id,
		Error:   rpcErr,
	})
}

func writeJsonRPCError(w http.ResponseWriter, id *int, rpcErr jsonrpc.Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(jsonrpc.ErrorResponse{
		Version: "2.0",
		ID:      id,
		Error:   rpcErr,
	})
}

func writeJSONRpcSuccess(w http.ResponseWriter, responseData any, req *jsonrpc.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(jsonrpc.SuccessResponse{
		Version: "2.0",
		ID:      req.ID,
		Result:  responseData,
	})
}
