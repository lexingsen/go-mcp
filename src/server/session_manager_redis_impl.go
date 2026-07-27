package server

import (
	"encoding/json"
	"my-mcp/src/common"

	"github.com/spf13/cast"
)

type RedisSessionManager struct {
	redis     *RedisClient
	keyPrefix string
}

func NewRedisSessionManager(addr string) *RedisSessionManager {
	return &RedisSessionManager{
		redis:     NewRedisClient(addr),
		keyPrefix: "mcp:session_id:",
	}
}

func (rs *RedisSessionManager) key(sid string) string {
	return rs.keyPrefix + sid
}

func (rs *RedisSessionManager) Get(sid string) (SessionInterface, bool) {
	resp, err := rs.redis.cmd("GET", rs.key(sid))
	if err != nil || len(resp) < 3 {
		return nil, false
	}
	var (
		raw = resp[2:]
		st  SessionState
	)
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return nil, false
	}
	var session = NewSession(sid)
	session.SetState(&st)
	return session, true
}
func (rs *RedisSessionManager) Put(sid string, si SessionInterface) {
	_ = rs.Persist(si)
}
func (rs *RedisSessionManager) Delete(sid string) {
	_, _ = rs.redis.cmd("DEL", rs.key(sid))
}
func (rs *RedisSessionManager) Persist(si SessionInterface) error {
	data, err := json.Marshal(si.GetState())
	if err != nil {
		return err
	}

	var ttl = cast.ToString(int(common.SesstionTTL.Seconds()))
	if _, err := rs.redis.cmd("SET", rs.key(si.GetSessionID()), string(data), "EX", ttl); err != nil {
		return err
	}

	return nil
}
