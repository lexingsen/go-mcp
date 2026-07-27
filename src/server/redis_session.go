package server

import (
	"crypto/rand"
	"fmt"
	"net"
)

type RedisClient struct {
	addr string
	conn net.Conn
}

func NewRedisClient(addr string) *RedisClient {
	return &RedisClient{
		addr: addr,
	}
}

func (c *RedisClient) connect() error {
	conn, err := net.Dial("tcp", c.addr)
	if err != nil {
		return err
	}
	c.conn = conn
	return nil
}

func (c *RedisClient) cmd(args ...string) (string, error) {
	if c.conn == nil {
		if err := c.connect(); err != nil {
			return "", err
		}
	}
	buf := fmt.Appendf(nil, "*%d\r\n", len(args))
	for _, arg := range args {
		buf = fmt.Appendf(buf, "$%d\r\n%s\r\n", len(arg), arg)
	}

	_, err := c.conn.Write(buf)
	if err != nil {
		_ = c.conn.Close()
		c.conn = nil
		return "", err
	}
	var resp = make([]byte, 2048)
	n, _ := c.conn.Read(resp)
	return string(resp[:n]), nil
}

func getSessionID() string {
	var buf = make([]byte, 16)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("%x", buf)
}
