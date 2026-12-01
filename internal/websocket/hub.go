package websocket

import (
	"context"
	"sync"

	"github.com/Miwm64/web_lab3/internal/jsonrpc"
)

const (
	HistoryChanged    = "historyChanged"
	DraftChanged      = "draftChanged"
	ActiveAreaChanged = "activeAreaChanged"
)

type client struct {
	userID int64
	send   chan jsonrpc.Notification
	cancel context.CancelFunc
}

type Hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*client]struct{}),
	}
}

func (h *Hub) register(
	userID int64,
	cancel context.CancelFunc,
) *client {
	c := &client{
		userID: userID,
		send:   make(chan jsonrpc.Notification, 32),
		cancel: cancel,
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[c] = struct{}{}
	return c
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.clients, c)
	c.cancel()
}

func (h *Hub) NotifyUser(
	userID int64,
	notification jsonrpc.Notification,
) {
	h.notify(notification, func(c *client) bool {
		return c.userID == userID
	})
}

func (h *Hub) NotifyAdmins(notification jsonrpc.Notification) {
	h.NotifyAll(notification)
}

func (h *Hub) NotifyAll(notification jsonrpc.Notification) {
	h.notify(notification, func(c *client) bool {
		return true
	})
}

func (h *Hub) notify(
	notification jsonrpc.Notification,
	matches func(*client) bool,
) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for c := range h.clients {
		if !matches(c) {
			continue
		}

		select {
		case c.send <- notification:
		default:
			delete(h.clients, c)
			c.cancel()
		}
	}
}
