package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

type Todo struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type TodoStore struct {
	mu     sync.Mutex
	nextID atomic.Int64
	data   map[int64]*Todo
}

func NewTodoStore() *TodoStore {
	s := &TodoStore{
		data: make(map[int64]*Todo),
	}
	s.nextID.Store(1)
	return s
}

func (s *TodoStore) List() []*Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Todo, 0, len(s.data))
	for _, t := range s.data {
		cp := *t
		out = append(out, &cp)
	}
	return out
}

func (s *TodoStore) Create(title string) *Todo {
	now := time.Now().UTC()
	t := &Todo{
		ID:        s.nextID.Add(1) - 1,
		Title:     title,
		Done:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.mu.Lock()
	s.data[t.ID] = t
	s.mu.Unlock()
	return t
}

func (s *TodoStore) Update(id int64, title *string, done *bool) (*Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.data[id]
	if !ok {
		return nil, errors.New("not found")
	}
	if title != nil {
		t.Title = *title
	}
	if done != nil {
		t.Done = *done
	}
	t.UpdatedAt = time.Now().UTC()
	// return a copy
	cp := *t
	return &cp, nil
}

func (s *TodoStore) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[id]; !ok {
		return errors.New("not found")
	}
	delete(s.data, id)
	return nil
}
