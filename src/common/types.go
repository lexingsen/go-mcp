package common

import (
	"encoding/json"
	"time"
)

const (
	ProtocolVersion = "0.1.0"
	JSONRPCVersioin = "2.0"
	SesstionTTL     = 30 * time.Minute
)

type RPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type RPCNotification struct {
	JSONRPC string
	Method  string
	Params  json.RawMessage
}

type RPCSuccessResponse struct {
	JSONRPC string
	ID      any
	Result  any
}

type RPCError struct {
	Code    int
	Message string
}

type RPCErrorResponse struct {
	JSONRPC string
	ID      any
	Error   RPCError
}

type ServerInfo struct {
	Name    string
	Version string
}

type InitializeResult struct {
	ProtocolVersion string
	Capabilities    map[string]any
	ServerInfo      ServerInfo
}
