package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"zoho-cli/internal/config"
)

type ItemStatus string

const (
	StatusDraft  ItemStatus = "draft"
	StatusReady  ItemStatus = "ready"
	StatusPushed ItemStatus = "pushed"
	StatusError  ItemStatus = "error"
)

// Item represents a single staged entry
type Item struct {
	ID         int               `json:"id"`
	Entity     string            `json:"entity"`      // "task", "issue", "milestone"
	Fields     map[string]string `json:"fields"`      // field values
	Labels     map[string]string `json:"labels"`      // display labels for select values
	Status     ItemStatus        `json:"status"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
	PushedAt   *time.Time        `json:"pushed_at,omitempty"`
	ZohoID     string            `json:"zoho_id,omitempty"`
	ZohoKey    string            `json:"zoho_key,omitempty"` // e.g. "ZS-T42"
	Error      string            `json:"error,omitempty"`
}

// Store manages the local staging database
type Store struct {
	Items    []Item `json:"items"`
	NextID   int    `json:"next_id"`
	path     string
}

func storePath() (string, error) {
	dir, err := config.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "store.json"), nil
}

// Load reads the store from the default location.
func Load() (*Store, error) {
	path, err := storePath()
	if err != nil {
		return nil, err
	}
	return LoadFromPath(path)
}

// LoadFromPath reads the store from a given file path.
func LoadFromPath(path string) (*Store, error) {
	s := &Store{
		Items:  []Item{},
		NextID: 1,
		path:   path,
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("error reading store.json: %w", err)
	}
	s.path = path
	return s, nil
}

func (s *Store) Save() error {
	if s.path == "" {
		var err error
		s.path, err = storePath()
		if err != nil {
			return err
		}
	}

	// Advisory file lock to prevent concurrent writes
	lockPath := s.path + ".lock"
	lf, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf("cannot create lock file: %w", err)
	}
	defer lf.Close()
	defer os.Remove(lockPath)

	if err := lockFile(lf.Fd()); err != nil {
		return fmt.Errorf("store.json is locked by another process")
	}
	defer unlockFile(lf.Fd())

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0600)
}

func (s *Store) Add(entity string, fields map[string]string, labels map[string]string) *Item {
	item := Item{
		ID:        s.NextID,
		Entity:    entity,
		Fields:    fields,
		Labels:    labels,
		Status:    StatusDraft,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.NextID++
	s.Items = append(s.Items, item)
	return &s.Items[len(s.Items)-1]
}

func (s *Store) GetByID(id int) *Item {
	for i := range s.Items {
		if s.Items[i].ID == id {
			return &s.Items[i]
		}
	}
	return nil
}

func (s *Store) MarkReady(id int) error {
	item := s.GetByID(id)
	if item == nil {
		return fmt.Errorf("item #%d not found", id)
	}
	item.Status = StatusReady
	item.UpdatedAt = time.Now()
	return nil
}

func (s *Store) MarkDraft(id int) error {
	item := s.GetByID(id)
	if item == nil {
		return fmt.Errorf("item #%d not found", id)
	}
	item.Status = StatusDraft
	item.UpdatedAt = time.Now()
	return nil
}

func (s *Store) MarkPushed(id int, zohoID, zohoKey string) error {
	item := s.GetByID(id)
	if item == nil {
		return fmt.Errorf("item #%d not found", id)
	}
	now := time.Now()
	item.Status = StatusPushed
	item.PushedAt = &now
	item.ZohoID = zohoID
	item.ZohoKey = zohoKey
	item.UpdatedAt = now
	return nil
}

func (s *Store) MarkError(id int, errMsg string) error {
	item := s.GetByID(id)
	if item == nil {
		return fmt.Errorf("item #%d not found", id)
	}
	item.Status = StatusError
	item.Error = errMsg
	item.UpdatedAt = time.Now()
	return nil
}

func (s *Store) Delete(id int) error {
	for i := range s.Items {
		if s.Items[i].ID == id {
			s.Items = append(s.Items[:i], s.Items[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("item #%d not found", id)
}

func (s *Store) FilterByStatus(status ItemStatus) []Item {
	var result []Item
	for _, item := range s.Items {
		if item.Status == status {
			result = append(result, item)
		}
	}
	return result
}

func (s *Store) FilterByEntity(entity string) []Item {
	var result []Item
	for _, item := range s.Items {
		if item.Entity == entity {
			result = append(result, item)
		}
	}
	return result
}

func (s *Store) Pending() []Item {
	var result []Item
	for _, item := range s.Items {
		if item.Status == StatusDraft || item.Status == StatusReady {
			result = append(result, item)
		}
	}
	return result
}

// Summary returns counts by status
func (s *Store) Summary() map[ItemStatus]int {
	counts := map[ItemStatus]int{}
	for _, item := range s.Items {
		counts[item.Status]++
	}
	return counts
}
