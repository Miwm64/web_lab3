package jsonrpc

import "encoding/json"

type Request struct {
	Version string          `json:"jsonrpc"`
	Method  *string         `json:"method"`
	Params  json.RawMessage `json:"params"`
	ID      *int            `json:"id"`
}
