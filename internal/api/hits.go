package api

import (
	"context"
	"encoding/json"

	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/Miwm64/web_lab3/internal/service"
	"github.com/Miwm64/web_lab3/internal/websocket"
)

func (p *Handler) handleCheckHit(ctx context.Context, userID int64, params json.RawMessage) (*service.Hit, *jsonrpc.Error) {
	var point service.Point
	if json.Unmarshal(params, &point) != nil {
		return nil, invalidParams()
	}
	hit, err := p.hits.Check(ctx, userID, point)
	if err == nil {
		p.hub.NotifyUser(userID, jsonrpc.NewNotification(websocket.HistoryChanged, nil))
	}
	return hit, rpcError(err)
}

func (p *Handler) handleCheckBatchHit(ctx context.Context, userID int64, params json.RawMessage) (*service.BatchResult, *jsonrpc.Error) {
	var request struct {
		Points []service.Point `json:"points"`
	}
	if json.Unmarshal(params, &request) != nil {
		return nil, invalidParams()
	}
	result, err := p.hits.CheckBatch(ctx, userID, request.Points)
	if err == nil {
		p.hub.NotifyUser(userID, jsonrpc.NewNotification(websocket.HistoryChanged, nil))
	}
	return result, rpcError(err)
}

func (p *Handler) handleGetHistory(ctx context.Context, userID int64, params json.RawMessage) (*service.HistoryPage, *jsonrpc.Error) {
	request := service.HistoryFilter{PageSize: service.DefaultPageSize}
	if len(params) > 0 && json.Unmarshal(params, &request) != nil {
		return nil, invalidParams()
	}
	page, err := p.hits.History(ctx, userID, request)
	return page, rpcError(err)
}
