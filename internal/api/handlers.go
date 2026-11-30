package api

import "encoding/json"

func (p *Handler) handleCheckHit(params json.RawMessage) (bool, *JSONRPCError) {
	var point struct {
		X *float64 `json:"x"`
		Y *float64 `json:"y"`
		R *float64 `json:"r"`
	}
	if err := json.Unmarshal(params, &point); err != nil ||
		point.X == nil || point.Y == nil || point.R == nil || *point.R <= 0 {
		return false, &JSONRPCError{-32602, "Invalid params"}
	}
	return checkHit(*point.X, *point.Y, *point.R), nil
}
