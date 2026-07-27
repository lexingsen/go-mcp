package server

import (
	"encoding/json"
	"fmt"
	"my-mcp/src/common"
	"net/http"
)

func StartServer(distributed bool) {
	var sm SessionManagerInterface

	if distributed {
		sm = NewRedisSessionManager("127.0.0.1:6379")
	} else {
		sm = NewMemSessionManager()
	}

	var (
		mcpServer = NewMcpServer(sm)
		toolHello = Tool{
			Name:        "hello",
			Description: "say hello",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{
						"type": "string",
					},
				},
			},
		}
	)
	mcpServer.RegisterTool(toolHello, func(args map[string]any) (ToolResult, error) {
		name, _ := args["name"].(string)
		if name == "" {
			return ToolResult{}, fmt.Errorf("name required")
		}

		return ToolResult{
			Content: []ContentItem{
				{Type: "text", Text: fmt.Sprintf("hello %s from full mcp server!", name)},
			},
		}, nil
	})

	http.HandleFunc("/mcp", serveMCP(mcpServer))
	_ = http.ListenAndServe(":8080", nil)
}

func serveMCP(server *MCPServer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var sid = r.Header.Get("Mcp-Session-Id")
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Connection", "keep-alive")
			w.Header().Set("X-Content-Type-Options", "nosniff")

			if sid == "" {
				sid = getSessionID()
				w.Header().Set("Mcp-Session-Id", sid)
			}
			var session = NewSession(sid)
			server.sm.Put(sid, session)
			defer server.sm.Delete(sid)

			flusher, ok := w.(http.Flusher)
			if !ok {
				http.Error(w, "server not support SSE", http.StatusInternalServerError)
			}
			for {
				select {
				case <-r.Context().Done():
					return
				case evt, ok := <-session.writeChan:
					if !ok {
						return
					}
					_, _ = w.Write(evt.Bytes())
					flusher.Flush()
				}
			}
		case http.MethodPost:
			if sid == "" {
				http.Error(w, "missing Mcp-Mession-Id", http.StatusBadRequest)
				return
			}
			sesssion, ok := server.sm.Get(sid)
			if !ok {
				http.Error(w, "invalid session", http.StatusBadRequest)
				return
			}
			var req common.RPCRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			req.JSONRPC = common.JSONRPCVersioin

			result, rpcError := server.handleRPC(req)
			if req.Method == "initialize" && rpcError.Code == 0 {
				var state = sesssion.GetState()
				state.Initialized = true
				sesssion.SetState(state)
				_ = server.sm.Persist(sesssion)
			}

			var resp any
			if rpcError.Code != 0 {
				resp = common.RPCErrorResponse{
					JSONRPC: common.JSONRPCVersioin,
					ID:      req.ID,
					Error:   rpcError,
				}
			} else {
				resp = common.RPCSuccessResponse{
					JSONRPC: common.JSONRPCVersioin,
					ID:      req.ID,
					Result:  result,
				}
			}
			_ = json.NewEncoder(w).Encode(resp)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
