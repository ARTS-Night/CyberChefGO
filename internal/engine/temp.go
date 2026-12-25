package engine

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// TempObject describes a file managed by TempStore.
type TempObject struct {
	ID      string    `json:"id"`
	Name    string    `json:"name,omitempty"`
	Kind    string    `json:"kind"`
	Path    string    `json:"-"`
	Size    int64     `json:"size"`
	Created time.Time `json:"created"`
	Keep    bool
}

// TempStore owns a private directory and all temporary files inside it.
type TempStore struct {
	dir     string
	mu      sync.Mutex
	objects map[string]*TempObject
	done    chan struct{}
}

func NewTempStore() (*TempStore, error) {
	dir, err := os.MkdirTemp("", "cyberchefgo-")
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	s := &TempStore{
		dir:     dir,
		objects: make(map[string]*TempObject),
		done:    make(chan struct{}),
	}
	go removeStale(os.TempDir(), time.Now())
	go s.expiryLoop()
	return s, nil
}

func (t *TempStore) Dir() string { return t.dir }

func newID() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Create makes a new private temporary file and registers it.
func (t *TempStore) Create(kind, name string) (*os.File, *TempObject, error) {
	id, err := newID()
	if err != nil {
		return nil, nil, err
	}
	path := filepath.Join(t.dir, id)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, nil, err
	}
	obj := &TempObject{ID: id, Name: name, Kind: kind, Path: path, Created: time.Now()}
	t.mu.Lock()
	t.objects[id] = obj
	t.mu.Unlock()
	return f, obj, nil
}

// RegisterExisting adds an already-created file to the store.
func (t *TempStore) RegisterExisting(id, kind, name, path string, size int64) *TempObject {
	obj := &TempObject{ID: id, Name: name, Kind: kind, Path: path, Size: size, Created: time.Now()}
	t.mu.Lock()
	t.objects[id] = obj
	t.mu.Unlock()
	return obj
}

func (t *TempStore) Get(id string) (*TempObject, bool) {
	if !ValidID(id) {
		return nil, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	obj, ok := t.objects[id]
	return obj, ok
}

// Keep exempts an object from expiry, for a desktop session that owns it until replaced.
func (t *TempStore) Keep(id string) {
	t.mu.Lock()
	if obj, ok := t.objects[id]; ok {
		obj.Keep = true
	}
	t.mu.Unlock()
}

// UpdateSize records the final size of an object.
func (t *TempStore) UpdateSize(id string, size int64) {
	t.mu.Lock()
	if obj, ok := t.objects[id]; ok {
		obj.Size = size
	}
	t.mu.Unlock()
}

func (t *TempStore) Remove(id string) error {
	if !ValidID(id) {
		return fmt.Errorf("invalid temporary object id")
	}
	t.mu.Lock()
	obj, ok := t.objects[id]
	if ok {
		delete(t.objects, id)
	}
	t.mu.Unlock()
	if !ok {
		return nil
	}
	if err := os.Remove(obj.Path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (t *TempStore) RemoveAll() {
	t.mu.Lock()
	objects := make([]*TempObject, 0, len(t.objects))
	for _, obj := range t.objects {
		objects = append(objects, obj)
	}
	t.objects = make(map[string]*TempObject)
	t.mu.Unlock()
	for _, obj := range objects {
		_ = os.Remove(obj.Path)
	}
	select {
	case <-t.done:
	default:
		close(t.done)
	}
	_ = os.RemoveAll(t.dir)
}

func (t *TempStore) expiryLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			t.mu.Lock()
			now := time.Now()
			_ = os.Chtimes(t.dir, now, now) // heartbeat for removeStale
			var expired []string
			for id, obj := range t.objects {
				if !obj.Keep && now.Sub(obj.Created) > 30*time.Minute {
					expired = append(expired, id)
				}
			}
			t.mu.Unlock()
			for _, id := range expired {
				_ = t.Remove(id)
			}
		case <-t.done:
			return
		}
	}
}

func ValidID(id string) bool {
	if len(id) < 8 || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			continue
		}
		return false
	}
	return true
}
