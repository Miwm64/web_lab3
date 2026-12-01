export class NotificationClient {
    constructor() {
        this.socket = null;
        this.listeners = new Map();

        this.reconnectTimer = null;
        this.reconnectDelay = 1000;
        this.stopped = true;
    }

    subscribe(method, listener) {
        if (!this.listeners.has(method)) {
            this.listeners.set(method, new Set());
        }

        const listeners = this.listeners.get(method);

        listeners.add(listener);

        return () => {
            listeners.delete(listener);
        };
    }

    emit(method, params) {
        const listeners = this.listeners.get(method);

        if (!listeners) {
            return;
        }

        for (const listener of listeners) {
            Promise.resolve()
                .then(() => listener(params))
                .catch(console.error);
        }
    }

    connect() {
        if (
            this.socket &&
            (
                this.socket.readyState === WebSocket.OPEN ||
                this.socket.readyState === WebSocket.CONNECTING
            )
        ) {
            return;
        }

        this.stopped = false;

        clearTimeout(this.reconnectTimer);

        const protocol = location.protocol === "https:"
            ? "wss:"
            : "ws:";

        const socket = new WebSocket(
            `${protocol}//${location.host}/ws`
        );

        this.socket = socket;

        socket.addEventListener("open", () => {
            if (this.socket !== socket) {
                return;
            }

            this.reconnectDelay = 1000;

            this.emit("connectionOpened");
        });

        socket.addEventListener("message", (event) => {
            if (this.socket !== socket) {
                return;
            }

            try {
                const notification = JSON.parse(event.data);

                if (
                    notification.jsonrpc !== "2.0" ||
                    typeof notification.method !== "string" ||
                    Object.hasOwn(notification, "id")
                ) {
                    return;
                }

                this.emit(
                    notification.method,
                    notification.params
                );
            } catch {
                console.error("Invalid WebSocket notification");
            }
        });

        socket.addEventListener("close", () => {
            if (this.socket !== socket) {
                return;
            }

            this.socket = null;

            this.emit("connectionClosed");

            if (!this.stopped) {
                this.scheduleReconnect();
            }
        });

        socket.addEventListener("error", () => {
            socket.close();
        });
    }

    scheduleReconnect() {
        this.reconnectTimer = setTimeout(() => {
            this.connect();
        }, this.reconnectDelay);

        this.reconnectDelay = Math.min(
            this.reconnectDelay * 2,
            30000
        );
    }

    disconnect() {
        this.stopped = true;

        clearTimeout(this.reconnectTimer);

        if (this.socket) {
            this.socket.close();
            this.socket = null;
        }
    }
}
