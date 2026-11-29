package api

import "encoding/json"

func handleCheckHit(params json.RawMessage) (bool, *JSONRPCError) {
	var p struct {
		X *float64 `json:"x"`
		Y *float64 `json:"y"`
		R *float64 `json:"r"`
	}
	if err := json.Unmarshal(params, &p); err != nil ||
		p.X == nil || p.Y == nil || p.R == nil {
		return false, &JSONRPCError{-32602, "Invalid params"}
	}
	return true, nil
}
