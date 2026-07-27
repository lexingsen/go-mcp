package server

import "sync"

type MemSessionManager struct {
	mu       sync.RWMutex
	sessions map[string]SessionInterface
}

func NewMemSessionManager() *MemSessionManager {
	return &MemSessionManager{
		sessions: make(map[string]SessionInterface),
	}
}

func (mm *MemSessionManager) Get(sid string) (SessionInterface, bool) {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	s, ok := mm.sessions[sid]
	return s, ok
}
func (mm *MemSessionManager) Put(sid string, si SessionInterface) {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	mm.sessions[sid] = si
}

func (mm *MemSessionManager) Delete(sid string) {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	if s, ok := mm.sessions[sid]; ok {
		s.Close()
		delete(mm.sessions, sid)
	}
}
func (mm *MemSessionManager) Persist(si SessionInterface) error {
	return nil
}
