package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/db"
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
		writeError(w, nil, JSONRPCError{-32700, "Parse error"})
		return
	}

	// parse into request
	var req JsonRPCRequest
	err = json.Unmarshal(body, &req)
	if err != nil || req.Version != "2.0" || req.Method == nil ||
		(len(req.Params) > 0 && req.Params[0] != '{' && req.Params[0] != '[') {
		writeError(w, req.ID, JSONRPCError{-32600, "Invalid Request"})
		return
	}

	// TODO check csrf, token

	// handle response
	var responseData any
	var jsonRPCErr *JSONRPCError
	switch *req.Method {
	case MethodPing:
		responseData = "pong"
	case MethodCheckHit:
		responseData, jsonRPCErr = p.handleCheckHit(req.Params)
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
	default:
		jsonRPCErr = &JSONRPCError{-32601, "Invalid Method"}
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

func writeError(w http.ResponseWriter, id *int, rpcErr JSONRPCError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(JsonRPCErrorResponse{
		JsonRPCResponse: JsonRPCResponse{Version: "2.0", ID: id},
		JSONRPCError:    rpcErr,
	})
}

func writeJsonRPCError(w http.ResponseWriter, id *int, rpcErr JSONRPCError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(JsonRPCErrorResponse{
		JsonRPCResponse: JsonRPCResponse{Version: "2.0", ID: id},
		JSONRPCError:    rpcErr,
	})
}

func writeJSONRpcSuccess(w http.ResponseWriter, responseData any, req *JsonRPCRequest) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(JsonRPCSuccessResponse{
		JsonRPCResponse: JsonRPCResponse{Version: "2.0", ID: req.ID},
		Result:          responseData,
	})
}
