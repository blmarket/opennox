package storage

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sync"
)

type Storage interface {
	Get(key string) ([]byte, error)
	Set(key string, data []byte) error
}

func New(dir string) *Store {
	_ = os.MkdirAll(dir, 0755)
	return &Store{
		dir:     dir,
		temp:    make(map[string]*tempStorage),
		persist: make(map[string]*fileStorage),
	}
}

type Store struct {
	mu      sync.Mutex
	temp    map[string]*tempStorage
	persist map[string]*fileStorage
	dir     string
}

func (s *Store) Session(name string) Storage {
	if name == "" {
		name = "default"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	store := s.temp[name]
	if store == nil {
		store = &tempStorage{kv: make(map[string][]byte)}
		s.temp[name] = store
	}
	return store
}

func (s *Store) Persistent(name string) Storage {
	if name == "" {
		name = "default"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	store := s.persist[name]
	if store == nil {
		store = &fileStorage{
			dir:   filepath.Join(s.dir, escapeKey(name)),
			cache: make(map[string][]byte),
		}
		s.persist[name] = store
	}
	return store
}

type tempStorage struct {
	mu sync.RWMutex
	kv map[string][]byte
}

func (t *tempStorage) Get(key string) ([]byte, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	val := t.kv[key]
	if len(val) == 0 {
		return nil, nil
	}
	return append([]byte{}, val...), nil
}

func (t *tempStorage) Set(key string, val []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(val) == 0 {
		delete(t.kv, key)
	} else {
		t.kv[key] = append([]byte{}, val...)
	}
	return nil
}

type fileStorage struct {
	dir   string
	mu    sync.RWMutex
	cache map[string][]byte
}

func (t *fileStorage) keyPath(key string) string {
	return filepath.Join(t.dir, escapeKey(key)+".json")
}

var onFileStorageMiss func()

func (t *fileStorage) Get(key string) ([]byte, error) {
	t.mu.RLock()
	val, ok := t.cache[key]
	t.mu.RUnlock()
	if ok {
		if len(val) == 0 {
			return nil, nil
		}
		return append([]byte{}, val...), nil
	}
	if onFileStorageMiss != nil {
		onFileStorageMiss()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	val, ok = t.cache[key]
	if ok {
		if len(val) == 0 {
			return nil, nil
		}
		return append([]byte{}, val...), nil
	}
	val, err := os.ReadFile(t.keyPath(key))
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	} else if err != nil {
		return nil, err
	}
	t.cache[key] = val
	if len(val) == 0 {
		return nil, nil
	}
	return append([]byte{}, val...), nil
}

func (t *fileStorage) Set(key string, val []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cache[key] = append([]byte{}, val...)
	path := t.keyPath(key)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, val, 0644)
}

func escapeKey(key string) string {
	return url.PathEscape(key)
}
