package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func New(pool *pgxpool.Pool) *Handler {
	return &Handler{
		pool:    pool,
		queries: db.New(pool),
	}
}

func (p *Handler) HandleAPI(w http.ResponseWriter, r *http.Request) {
	// read json
	body, err := io.ReadAll(r.Body)
	if err != nil || !json.Valid(body) {
		writeError(w, nil, jsonrpc.Error{Code: jsonrpc.CodeParseError, Message: "Parse error"})
		return
	}

	// parse into request
	var req jsonrpc.Request
	err = json.Unmarshal(body, &req)
	if err != nil || req.Version != "2.0" || req.Method == nil ||
		(len(req.Params) > 0 && req.Params[0] != '{' && req.Params[0] != '[') {
		writeError(w, req.ID, jsonrpc.Error{Code: jsonrpc.CodeInvalidRequest, Message: "Invalid Request"})
		return
	}

	// TODO check csrf, token

	// handle response
	var responseData any
	var jsonRPCErr *jsonrpc.Error
	switch Method(*req.Method) {
	case MethodPing:
		responseData = "pong"
	case MethodCheckHit:
		responseData, jsonRPCErr = p.handleCheckHit(r, req.Params)
	case MethodCreateUser:
		responseData, jsonRPCErr = p.handleCreateUser(r.Context(), req.Params)
	case MethodLogin:
		responseData, jsonRPCErr = p.handleLogin(r.Context(), w, req.Params)
	case MethodLogout:
		responseData, jsonRPCErr = p.handleLogout(w, r)
	case MethodCheckToken:
		responseData, jsonRPCErr = p.handleCheckToken(r)
	case MethodGetUserInfo:
		responseData, jsonRPCErr = p.handleGetUserInfo(r)
	case MethodUpdatePassword:
		responseData, jsonRPCErr = p.handleUpdatePassword(w, r, req.Params)
	case MethodListUsers:
		responseData, jsonRPCErr = p.handleListUsers(r)
	case MethodUpdateUserRole:
		responseData, jsonRPCErr = p.handleUpdateUserRole(r, req.Params)
	case MethodRemoveUser:
		responseData, jsonRPCErr = p.handleRemoveUser(r, req.Params)
	case MethodGetAreaDraft:
		responseData, jsonRPCErr = p.handleGetAreaDraft(r)
	case MethodSaveAreaDraft:
		responseData, jsonRPCErr = p.handleSaveAreaDraft(r, req.Params)
	case MethodPublishAreaDraft:
		responseData, jsonRPCErr = p.handlePublishAreaDraft(r, req.Params)
	case MethodLoadActiveArea:
		responseData, jsonRPCErr = p.handleLoadActiveArea(r)
	case MethodLoadAreaVersion:
		responseData, jsonRPCErr = p.handleLoadAreaVersion(r, req.Params)
	case MethodCheckBatchHit:
		responseData, jsonRPCErr = p.handleCheckBatchHit(r, req.Params)
	case MethodGetHistory:
		responseData, jsonRPCErr = p.handleGetHistory(r, req.Params)
	default:
		jsonRPCErr = &jsonrpc.Error{Code: jsonrpc.CodeMethodNotFound, Message: "Invalid Method"}
	}

	// write back
	if req.ID == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if jsonRPCErr != nil {
		writeJsonRPCError(w, req.ID, *jsonRPCErr)
		return
	}

	writeJSONRpcSuccess(w, responseData, &req)
}

func writeError(w http.ResponseWriter, id *int, rpcErr jsonrpc.Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(jsonrpc.ErrorResponse{
		Version: "2.0", ID: id,
		Error: rpcErr,
	})
}

func writeJsonRPCError(w http.ResponseWriter, id *int, rpcErr jsonrpc.Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(jsonrpc.ErrorResponse{
		Version: "2.0", ID: id,
		Error: rpcErr,
	})
}

func writeJSONRpcSuccess(w http.ResponseWriter, responseData any, req *jsonrpc.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(jsonrpc.SuccessResponse{
		Version: "2.0", ID: req.ID,
		Result: responseData,
	})
}
