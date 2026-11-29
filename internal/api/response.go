package api

type JsonRPCResponse struct {
	Version string `json:"jsonrpc"`
	ID      *int   `json:"id"`
}

type JsonRPCErrorResponse struct {
	JsonRPCResponse
	JSONRPCError JSONRPCError `json:"error"`
}

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
