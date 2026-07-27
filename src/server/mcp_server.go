package server

import (
	"my-mcp/src/common"
	"sync"
)

type MCPServer struct {
	sm           SessionManagerInterface
	tools        map[string]ToolHandler
	resources    map[string]ResourceHandler
	prompts      map[string]PromptHandler
	toolList     []Tool
	resourceList []Resource
	promptList   []Prompt
	mu           sync.RWMutex
}

func NewMcpServer(sm SessionManagerInterface) *MCPServer {
	return &MCPServer{
		sm:        sm,
		tools:     make(map[string]ToolHandler),
		resources: make(map[string]ResourceHandler),
		prompts:   make(map[string]PromptHandler),
	}
}

func (s *MCPServer) RegisterTool(tool Tool, fn ToolHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tools[tool.Name] = fn
	s.toolList = append(s.toolList, tool)
}

func (s *MCPServer) RegisterResource(res Resource, fn ResourceHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resources[res.Name] = fn
	s.resourceList = append(s.resourceList, res)
}

func (s *MCPServer) RegisterPrompt(prompt Prompt, fn PromptHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prompts[prompt.Name] = fn
	s.promptList = append(s.promptList, prompt)
}

func (s *MCPServer) handleRPC(req common.RPCRequest) (any, common.RPCError) {
	switch req.Method {
	case "initialize":
	case "tools/list":
	case "tools/call":
	case "resources/read":
	case "prompts/list":
	case "prompts/get":

	}

	return nil, common.RPCError{Code: -32601, Message: "method not found"}
}
