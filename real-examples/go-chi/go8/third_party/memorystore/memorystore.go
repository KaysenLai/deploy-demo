// Package memorystore implements the scs Store/CtxStore interfaces with a
// concurrency-safe in-memory map. No database is used.
package memorystore

import (
	"context"
	"sync"
	"time"
)

type entry struct {
	data   []byte
	expiry time.Time
}

// Store is an in-memory session store.
type Store struct {
	mu       sync.Mutex
	sessions map[string]entry
}

func New() *Store {
	return &Store{sessions: make(map[string]entry)}
}

func (s *Store) Delete(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
	return nil
}

func (s *Store) Find(token string) ([]byte, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.sessions[token]
	if !ok {
		return nil, false, nil
	}
	if !e.expiry.IsZero() && !time.Now().Before(e.expiry) {
		delete(s.sessions, token)
		return nil, false, nil
	}
	return append([]byte(nil), e.data...), true, nil
}

func (s *Store) Commit(token string, b []byte, expiry time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[token] = entry{data: append([]byte(nil), b...), expiry: expiry}
	return nil
}

func (s *Store) DeleteCtx(_ context.Context, token string) error {
	return s.Delete(token)
}

func (s *Store) FindCtx(_ context.Context, token string) ([]byte, bool, error) {
	return s.Find(token)
}

func (s *Store) CommitCtx(_ context.Context, token string, b []byte, expiry time.Time) error {
	return s.Commit(token, b, expiry)
}
