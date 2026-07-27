package server

import (
	"bytes"
	"fmt"
)

type CallToolParams struct {
	Name      string
	Arguments map[string]any
}

type Tool struct {
	Name        string
	Description string
	InputSchema any
}

type ToolResult struct {
	Content []ContentItem
	IsError bool
}

type ContentItem struct {
	Type string
	Text string
	URI  string
	MIME string
}

type Resource struct {
	URI         string
	Name        string
	Description string
	MimeType    string
}

type ReadSourceParams struct {
	URI string
}

type ReadResourceResult struct {
	Contents []ResourceContent
}

type ResourceContent struct {
	URI      string
	MimeType string
	Text     string
	Blob     string
}

type Prompt struct {
	Name        string
	Description string
	Arguments   []PromptArgument
}

type PromptArgument struct {
	Name        string
	Description string
	Required    bool
}

type GetPromptParams struct {
	Name      string
	Arguments map[string]any
}

type GetPromptResult struct {
	Description string
	Messages    []Message
}

type Message struct {
	Role    string
	Content ContentItem
}

type SSEEvent struct {
	Event string
	Data  string
}

func (e *SSEEvent) Bytes() []byte {
	var buf bytes.Buffer
	if e.Event != "" {
		fmt.Fprintf(&buf, "event: %s\n", e.Event)
	}
	// 将data内部每一行单独加 data: 前缀
	lines := bytes.Split([]byte(e.Data), []byte("\n"))
	for _, line := range lines {
		buf.WriteString("data: ")
		buf.Write(line)
		buf.WriteByte('\n')
	}
	// SSE 消息终止：双换行
	buf.WriteByte('\n')
	return buf.Bytes()
}

type ToolHandler func(args map[string]any) (ToolResult, error)
type ResourceHandler func(uri string) (ReadResourceResult, error)
type PromptHandler func(name string, args map[string]any) (GetPromptResult, error)
