package jsonrpc

type Notification struct {
	Version string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

func NewNotification(method string, params any) Notification {
	return Notification{
		Version: "2.0",
		Method:  method,
		Params:  params,
	}
}
