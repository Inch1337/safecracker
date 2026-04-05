package state

import "sync"

type Snapshot struct {
	IsRunning     bool
	CommandPrefix string
	CodeLength    int
	PendingCode   string
}

type AppState struct {
	mu            sync.RWMutex
	isRunning     bool
	commandPrefix string
	codeLength    int
	pendingCode   string
}

func New(prefix string, codeLength int) *AppState {
	return &AppState{
		isRunning:     false,
		commandPrefix: prefix,
		codeLength:    codeLength,
	}
}

func (s *AppState) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Snapshot{
		IsRunning:     s.isRunning,
		CommandPrefix: s.commandPrefix,
		CodeLength:    s.codeLength,
		PendingCode:   s.pendingCode,
	}
}

func (s *AppState) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isRunning
}

func (s *AppState) SetRunning(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.isRunning = v
}

func (s *AppState) CommandPrefix() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.commandPrefix
}

func (s *AppState) SetCommandPrefix(prefix string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commandPrefix = prefix
}

func (s *AppState) CodeLength() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.codeLength
}

func (s *AppState) SetCodeLength(length int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codeLength = length
}

func (s *AppState) PendingCode() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pendingCode
}

func (s *AppState) SetPendingCode(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pendingCode = code
}

func (s *AppState) ClearPendingCodeIfMatches(code string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pendingCode != code {
		return false
	}
	s.pendingCode = ""
	return true
}
