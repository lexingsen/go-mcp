package server

import (
	"fmt"
	"sync"
	"time"
)

type SessionState struct {
	SID         string
	Initialized bool
	CreateTime  time.Time
}

type SessionInterface interface {
	Send(evt *SSEEvent) error
	Close()
	GetSessionID() string
	GetState() *SessionState
	SetState(*SessionState)
}

type Session struct {
	SessionID string
	writeChan chan *SSEEvent
	closeOnce sync.Once
	closed    bool
	state     *SessionState
}

func NewSession(sid string) *Session {
	return &Session{
		SessionID: sid,
		writeChan: make(chan *SSEEvent, 32),
		state: &SessionState{
			SID:         sid,
			Initialized: false,
			CreateTime:  time.Now(),
		},
	}
}

func (s *Session) GetSessionID() string {
	return s.SessionID
}

func (s *Session) Send(evt *SSEEvent) error {
	if s.closed {
		return fmt.Errorf("session closed")
	}
	s.writeChan <- evt
	return nil
}

func (s *Session) Close() {
	s.closeOnce.Do(func() {
		s.closed = true
		close(s.writeChan)
	})
}

func (s *Session) GetState() *SessionState {
	return s.state
}

func (s *Session) SetState(st *SessionState) {
	s.state = st
}
