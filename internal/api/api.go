package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/Miwm64/web_lab3/internal/service"
	"github.com/Miwm64/web_lab3/internal/websocket"
)

const maxRequestBodySize = 128 * 1024 // 128 KiB

type Handler struct {
	Accounts *service.Accounts
	Areas    *service.Areas
	Hits     *service.Hits
	Sessions *auth.Sessions
	Hub      *websocket.Hub
}

func (p *Handler) authenticate(
	r *http.Request,
) (*service.User, []byte, *jsonrpc.Error) {
	tokenHash := auth.TokenHash(r)
	row, err := p.Sessions.Lookup(r.Context(), tokenHash)
	if err != nil {
		return nil, nil, internalError()
	}
	if row == nil {
		return nil, tokenHash, nil
	}
	user := service.User(*row)
	return &user, tokenHash, nil
}

func (p *Handler) HandleAPI(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)

	body, err := io.ReadAll(r.Body)

	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
		return
	}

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
	case service.ErrIdempotencyConflict:
		return &jsonrpc.Error{Code: jsonrpc.CodeIdempotencyConflict, Message: "Idempotency key already used for a different request"}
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
	if rpcErr.Code == jsonrpc.CodeIdempotencyConflict {
		w.WriteHeader(http.StatusConflict)
	}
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
