package api

import (
	"context"
	"encoding/json"

	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/Miwm64/web_lab3/internal/service"
	"github.com/Miwm64/web_lab3/internal/websocket"
)

func (p *Handler) handleLoadActiveArea(ctx context.Context) (*service.Area, *jsonrpc.Error) {
	area, err := p.Areas.Active(ctx)
	return area, rpcError(err)
}

func (p *Handler) handleLoadAreaVersion(ctx context.Context, params json.RawMessage) (*service.Area, *jsonrpc.Error) {
	var request struct {
		ID int64 `json:"id"`
	}
	if json.Unmarshal(params, &request) != nil {
		return nil, invalidParams()
	}
	area, err := p.Areas.Version(ctx, request.ID)
	return area, rpcError(err)
}

func (p *Handler) handleGetAreaDraft(ctx context.Context) (service.Draft, *jsonrpc.Error) {
	draft, err := p.Areas.Draft(ctx)
	return draft, rpcError(err)
}

func (p *Handler) handleSaveAreaDraft(ctx context.Context, params json.RawMessage) (service.Draft, *jsonrpc.Error) {
	var edit service.DraftEdit
	if json.Unmarshal(params, &edit) != nil {
		return service.Draft{}, invalidParams()
	}
	draft, err := p.Areas.SaveDraft(ctx, edit)
	if err == nil {
		p.Hub.NotifyAdmins(jsonrpc.NewNotification(websocket.DraftChanged, map[string]int64{"revision": draft.Revision}))
	}
	return draft, rpcError(err)
}

func (p *Handler) handlePublishAreaDraft(ctx context.Context, params json.RawMessage) (service.PublishedArea, *jsonrpc.Error) {
	var target struct {
		Revision int64 `json:"revision"`
	}
	if json.Unmarshal(params, &target) != nil {
		return service.PublishedArea{}, invalidParams()
	}
	version, err := p.Areas.PublishDraft(ctx, target.Revision)
	if err == nil {
		p.Hub.NotifyAll(jsonrpc.NewNotification(websocket.ActiveAreaChanged, map[string]int64{"versionId": version.ID}))
	}
	return version, rpcError(err)
}
