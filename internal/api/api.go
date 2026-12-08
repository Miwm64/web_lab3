package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/csrf"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/Miwm64/web_lab3/internal/logging"
	"github.com/Miwm64/web_lab3/internal/service"
	"github.com/Miwm64/web_lab3/internal/websocket"
	"github.com/go-chi/chi"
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
) (*service.User, []byte, error) {
	tokenHash := auth.TokenHash(r)
	row, err := p.Sessions.Lookup(r.Context(), tokenHash)
	if err != nil {
		return nil, nil, err
	}
	if row == nil {
		return nil, tokenHash, nil
	}
	user := service.User(*row)
	return &user, tokenHash, nil
}

func (p *Handler) Controller(protection *csrf.Protection) http.Handler {
	r := chi.NewRouter()
	r.Get("/csrf", protection.HandleToken)
	r.Get("/history/export", p.handleCSVExport)
	r.With(protection.Handler).Post("/", p.handleRPC)
	return r
}

func (p *Handler) handleRPC(w http.ResponseWriter, r *http.Request) {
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
	if rpcErr != nil && rpcErr.Cause != nil {
		logging.Failure(r.Context(), *req.Method, rpcErr.Cause)
	}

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
	switch {
	case err == nil:
		return nil
	case errors.Is(err, service.ErrUsernameExists):
		return &jsonrpc.Error{Code: jsonrpc.CodeUsernameExists, Message: "Username already exists"}
	case errors.Is(err, service.ErrLoginFailed):
		return &jsonrpc.Error{Code: jsonrpc.CodeLoginFailed, Message: "Login failed"}
	case errors.Is(err, service.ErrAuthenticationRequired):
		return &jsonrpc.Error{Code: jsonrpc.CodeAuthenticationRequired, Message: "Authentication required"}
	case errors.Is(err, service.ErrSessionChanged):
		return &jsonrpc.Error{Code: jsonrpc.CodeAuthenticationRequired, Message: "Session or password changed"}
	case errors.Is(err, service.ErrIncorrectPassword):
		return &jsonrpc.Error{Code: jsonrpc.CodeIncorrectPassword, Message: "Incorrect current password"}
	case errors.Is(err, service.ErrDemoteForbidden):
		return &jsonrpc.Error{Code: jsonrpc.CodeForbidden, Message: "Only the owner can demote another admin"}
	case errors.Is(err, service.ErrInvalidParams):
		return invalidParams()
	case errors.Is(err, service.ErrUnknownDraft):
		return &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Unknown draft revision"}
	case errors.Is(err, service.ErrNoPublishedArea):
		return &jsonrpc.Error{Code: jsonrpc.CodeNoPublishedArea, Message: "No published area"}
	case errors.Is(err, service.ErrAreaVersionMissing):
		return &jsonrpc.Error{Code: jsonrpc.CodeAreaVersionMissing, Message: "Area version not found"}
	case errors.Is(err, service.ErrAreaChanged):
		return &jsonrpc.Error{Code: jsonrpc.CodeAreaChanged, Message: "The area changed. Please check your point again."}
	case errors.Is(err, service.ErrIdempotencyConflict):
		return &jsonrpc.Error{Code: jsonrpc.CodeIdempotencyConflict, Message: "Idempotency key already used for a different request"}
	case errors.Is(err, service.ErrStaleDraft):
		return &jsonrpc.Error{Code: jsonrpc.CodeStaleAreaDraft, Message: "Area draft changed. Reload before saving."}
	default:
		return internalError(err)
	}
}

func internalError(err error) *jsonrpc.Error {
	return &jsonrpc.Error{
		Cause:   err,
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
	if rpcErr.Code == jsonrpc.CodeIdempotencyConflict || rpcErr.Code == jsonrpc.CodeAreaChanged {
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
