import { getCSRFToken } from "./csrf.js";

let nextID = 0;

export class RPCError extends Error {
    constructor(code, message, data) {
        super(message);

        this.name = "RPCError";
        this.code = code;
        this.data = data;
    }
}

export async function rpc(method, params = {}) {
    const token = await getCSRFToken();
    const id = ++nextID;

    const response = await fetch("/api", {
        method: "POST",
        credentials: "same-origin",
        headers: {
            "Content-Type": "application/json",
            "X-CSRF-Token": token
        },
        body: JSON.stringify({
            jsonrpc: "2.0",
            id,
            method,
            params
        })
    });

    if (response.status === 403) {
        throw new Error("Request rejected. Refresh the page and try again.");
    }

    if (!response.ok) {
        throw new Error(`HTTP error: ${response.status}`);
    }

    const data = await response.json();

    if (data.jsonrpc !== "2.0" || data.id !== id) {
        throw new Error("Invalid JSON-RPC response");
    }

    if (data.error) {
        throw new RPCError(
            data.error.code,
            data.error.message,
            data.error.data
        );
    }

    if (!Object.hasOwn(data, "result")) {
        throw new Error("Missing JSON-RPC result");
    }

    return data.result;
}
