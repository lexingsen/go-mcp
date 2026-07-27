# my-mcp

A lightweight [MCP (Model Context Protocol)](https://modelcontextprotocol.io/) server and client implementation in Go, supporting SSE transport, session management, and pluggable storage backends.

## Features

- **MCP Server** — Full-featured MCP server with SSE + HTTP POST transport (Streamable HTTP)
- **MCP Client** — Client with SSE event loop and JSON-RPC call support
- **Session Management** — Pluggable session storage: in-memory or Redis
- **Capability Registry** — Register Tools, Resources, and Prompts with handler functions
- **JSON-RPC 2.0** — Compliant with the MCP protocol specification
- **Custom Redis Client** — Minimal Redis client built on raw TCP/RESP protocol (no third-party Redis library)

## Project Structure

```
my-mcp/
├── main.go                          # Entry point, starts the MCP server
├── go.mod
├── go.sum
└── src/
    ├── client/
    │   └── client.go                # MCP client (SSE + JSON-RPC)
    ├── common/
    │   └── types.go                 # Shared types: RPC request/response, constants
    └── server/
        ├── common.go                # Domain types: Tool, Resource, Prompt, SSEEvent, etc.
        ├── mcp_server.go            # MCPServer core: registration & RPC dispatch
        ├── server.go                # HTTP server, SSE stream, POST handler
        ├── session.go               # In-memory Session implementation
        ├── session_manager.go       # SessionManagerInterface definition
        ├── session_manager_mem_impl.go  # In-memory session manager
        ├── session_manager_redis_impl.go # Redis-backed session manager
        └── redis_session.go         # Minimal Redis client (raw TCP/RESP)
```

## Quick Start

### Run the Server (In-Memory Mode)

```bash
go run main.go
```

The server starts on `http://localhost:8080/mcp`.

### Run the Server (Redis Mode)

Modify `main.go`:

```go
func main() {
    server.StartServer(true) // true = distributed mode with Redis
}
```

Make sure Redis is running at `127.0.0.1:6379`.

### Use the Client

```go
client := NewMCPClient("http://127.0.0.1:8080/mcp")

client.OnNotification = func(noti common.RPCNotification) {
    fmt.Printf("notification: method=%s\n", noti.Method)
}

initResult, err := client.Initialize(5 * time.Second)
if err != nil {
    panic(err)
}

result, err := client.Call("tools/call", map[string]any{
    "name":      "hello",
    "arguments": map[string]any{"name": "world"},
}, 5*time.Second)
```

## Registering Tools / Resources / Prompts

The `MCPServer` provides a simple registration API:

```go
mcpServer := NewMcpServer(sessionManager)

// Register a Tool
mcpServer.RegisterTool(Tool{
    Name:        "hello",
    Description: "say hello",
    InputSchema: map[string]any{
        "type": "object",
        "properties": map[string]any{
            "name": map[string]any{"type": "string"},
        },
    },
}, func(args map[string]any) (ToolResult, error) {
    name := args["name"].(string)
    return ToolResult{
        Content: []ContentItem{
            {Type: "text", Text: "hello " + name},
        },
    }, nil
})

// Register a Resource
mcpServer.RegisterResource(Resource{
    URI:      "file:///example.txt",
    Name:     "example",
    MimeType: "text/plain",
}, func(uri string) (ReadResourceResult, error) {
    // handler logic
})

// Register a Prompt
mcpServer.RegisterPrompt(Prompt{
    Name:        "greet",
    Description: "greeting prompt",
}, func(name string, args map[string]any) (GetPromptResult, error) {
    // handler logic
})
```

## Protocol

Implements the MCP streamable HTTP transport:

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET`  | `/mcp`   | Opens SSE stream; server sends `Mcp-Session-Id` header on new sessions |
| `POST` | `/mcp`   | Sends JSON-RPC requests; requires `Mcp-Session-Id` header |

### Supported RPC Methods

| Method | Description |
|--------|-------------|
| `initialize` | Handshake: returns server info and capabilities |
| `tools/list` | Lists registered tools |
| `tools/call` | Invokes a tool by name |
| `resources/read` | Reads a resource by URI |
| `prompts/list` | Lists registered prompts |
| `prompts/get` | Gets a prompt by name |

## Session Management

Sessions are identified by a UUID (`Mcp-Session-Id`) and have a 30-minute TTL.

| Backend | Mode | Description |
|---------|------|-------------|
| `MemSessionManager` | Single-node | In-memory map, no persistence |
| `RedisSessionManager` | Distributed | Redis-backed, survives restarts |

Switch between them via `StartServer(distributed bool)`.

## Dependencies

- [Go 1.24+](https://go.dev/)
- [github.com/spf13/cast](https://github.com/spf13/cast) — type casting utilities

## License

MIT
