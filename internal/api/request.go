package api

import "encoding/json"

type JsonRPCRequest struct {
	Version string          `json:"jsonrpc"`
	Method  *Method         `json:"method"`
	Params  json.RawMessage `json:"params"`
	ID      *int            `json:"id"`
}
