package repository

import (
	"context"
	"database/sql"
	"errors"
	"sync"
)

var Missing = sql.ErrNoRows
var Invalid = errors.New("invalid data")

type Repository interface {
	Insert(context.Context, string, string, []byte) error
	Read(context.Context, string, string) ([]byte, error)
	Replace(context.Context, string, string, []byte) error
}
type Memory struct {
	mu   sync.RWMutex
	rows map[string][]byte
}

func New() *Memory { return &Memory{rows: make(map[string][]byte)} }
func (m *Memory) Insert(_ context.Context, kind, id string, b []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.rows[kind+id]; ok {
		return Invalid
	}
	m.rows[kind+id] = b
	return nil
}
func (m *Memory) Read(_ context.Context, kind, id string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.rows[kind+id]
	if !ok {
		return nil, Missing
	}
	return b, nil
}
func (m *Memory) Replace(_ context.Context, kind, id string, b []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.rows[kind+id]; !ok {
		return Missing
	}
	m.rows[kind+id] = b
	return nil
}
