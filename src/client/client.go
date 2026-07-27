package client

import (
	"fmt"
	"my-mcp/src/common"
	"net/http"
	"sync"
	"time"
)

type MCPClient struct {
	endpoint       string
	sid            string
	client         *http.Client
	msgID          uint64
	mu             sync.Mutex
	initDone       bool
	initRes        *common.InitializeResult
	OnNotification func(noti common.RPCNotification)
}

func NewMCPClient(endpoint string) *MCPClient {
	var cli = &MCPClient{
		endpoint: endpoint,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}

	go cli.sseLoop()
	return cli
}

func (c *MCPClient) sseLoop()                                                           {}
func (c *MCPClient) nextID() int64                                                      {}
func (c *MCPClient) parseSSEEvent(chunk string)                                         {}
func (c *MCPClient) Initialize(timeout time.Duration) (*common.InitializeResult, error) {}

func (c *MCPClient) Call(method string, params any, timeout time.Duration) (any, error) {}

func main() {
	var c = NewMCPClient("http://127.0.0.1:8080/mcp")

	c.OnNotification = func(noti common.RPCNotification) {
		fmt.Printf("receive server notification, method=%s\n", noti.Method)
	}
	time.Sleep(time.Microsecond * 800)

	initResult, err := c.Initialize(5 * time.Second)
	if err != nil {
		panic(err)
	}

	fmt.Println("Initialize complete, server info:", initResult.ServerInfo)

	var callParams = map[string]any{
		"name":      "hello",
		"arguments": map[string]any{"name": "golang-mcp"},
	}
	out, err := c.Call("tools/call", callParams, 5*time.Second)
	if err != nil {
		panic(err)
	}
	fmt.Println("tool call output: %+v", out)
}
