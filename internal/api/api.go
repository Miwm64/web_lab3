package api

import (
	"encoding/json"
	"io"
	"net/http"
)

func HandleAPI(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil || !json.Valid(body) {
		writeError(w, nil, JSONRPCError{-32700, "Parse error"})
		return
	}

	var req JsonRPCRequest
	err = json.Unmarshal(body, &req)
	if err != nil || req.Version != "2.0" || req.Method == nil ||
		(len(req.Params) > 0 && req.Params[0] != '{' && req.Params[0] != '[') {
		writeError(w, req.ID, JSONRPCError{-32600, "Invalid Request"})
		return
	}

	var responseData any
	switch *req.Method {
	case MethodPing:
		responseData = "pong"
	case MethodCheckHit:
		responseData = checkHit()
	default:
		writeJsonRPCError(w, req.ID, JSONRPCError{-32601, "Invalid Method"})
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
	if req.ID == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(JsonRPCSuccessResponse{
		JsonRPCResponse: JsonRPCResponse{Version: "2.0", ID: req.ID},
		Data:            responseData,
	})
}
