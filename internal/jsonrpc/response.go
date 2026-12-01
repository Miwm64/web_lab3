package jsonrpc

type Response struct {
	Version string `json:"jsonrpc"`
	ID      *int   `json:"id"`
}

type ErrorResponse struct {
	Response
	Error Error `json:"error"`
}

type SuccessResponse struct {
	Response
	Result any `json:"result"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
