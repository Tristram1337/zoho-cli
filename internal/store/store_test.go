package store

import (
	"os"
	"path/filepath"
	"testing"
)

func tempStorePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "store.json")
}

func TestNewStoreEmpty(t *testing.T) {
	s, err := LoadFromPath(tempStorePath(t))
	if err != nil {
		t.Fatalf("LoadFromPath failed: %v", err)
	}
	if len(s.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(s.Items))
	}
	if s.NextID != 1 {
		t.Errorf("expected NextID=1, got %d", s.NextID)
	}
}

func TestAddAndGet(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))

	item := s.Add("task", map[string]string{"name": "Test task"}, map[string]string{})
	if item.ID != 1 {
		t.Errorf("expected ID=1, got %d", item.ID)
	}
	if item.Entity != "task" {
		t.Errorf("expected entity=task, got %s", item.Entity)
	}
	if item.Status != StatusDraft {
		t.Errorf("expected status=draft, got %s", item.Status)
	}

	got := s.GetByID(1)
	if got == nil {
		t.Fatal("GetByID(1) returned nil")
	}
	if got.Fields["name"] != "Test task" {
		t.Errorf("expected name='Test task', got %s", got.Fields["name"])
	}

	if s.NextID != 2 {
		t.Errorf("expected NextID=2, got %d", s.NextID)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := tempStorePath(t)
	s, _ := LoadFromPath(path)

	s.Add("task", map[string]string{"name": "A"}, nil)
	s.Add("issue", map[string]string{"title": "B"}, nil)

	if err := s.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	s2, err := LoadFromPath(path)
	if err != nil {
		t.Fatalf("LoadFromPath after save failed: %v", err)
	}
	if len(s2.Items) != 2 {
		t.Errorf("expected 2 items after reload, got %d", len(s2.Items))
	}
	if s2.NextID != 3 {
		t.Errorf("expected NextID=3, got %d", s2.NextID)
	}
}

func TestMarkReady(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))

	s.Add("task", map[string]string{"name": "X"}, nil)

	if err := s.MarkReady(1); err != nil {
		t.Fatalf("MarkReady failed: %v", err)
	}

	item := s.GetByID(1)
	if item.Status != StatusReady {
		t.Errorf("expected ready, got %s", item.Status)
	}
}

func TestMarkDraft(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))

	s.Add("task", map[string]string{"name": "X"}, nil)
	s.MarkReady(1)
	s.MarkDraft(1)

	item := s.GetByID(1)
	if item.Status != StatusDraft {
		t.Errorf("expected draft, got %s", item.Status)
	}
}

func TestMarkPushed(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))
	s.Add("task", map[string]string{"name": "Y"}, nil)

	if err := s.MarkPushed(1, "123", "ZS-T1"); err != nil {
		t.Fatalf("MarkPushed failed: %v", err)
	}

	item := s.GetByID(1)
	if item.Status != StatusPushed {
		t.Errorf("expected pushed, got %s", item.Status)
	}
	if item.ZohoID != "123" {
		t.Errorf("expected ZohoID=123, got %s", item.ZohoID)
	}
	if item.ZohoKey != "ZS-T1" {
		t.Errorf("expected ZohoKey=ZS-T1, got %s", item.ZohoKey)
	}
	if item.PushedAt == nil {
		t.Error("expected PushedAt to be set")
	}
}

func TestMarkError(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))
	s.Add("task", map[string]string{"name": "Z"}, nil)

	s.MarkError(1, "API error 500")

	item := s.GetByID(1)
	if item.Status != StatusError {
		t.Errorf("expected error, got %s", item.Status)
	}
	if item.Error != "API error 500" {
		t.Errorf("expected error msg, got %s", item.Error)
	}
}

func TestDelete(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))
	s.Add("task", map[string]string{"name": "A"}, nil)
	s.Add("task", map[string]string{"name": "B"}, nil)

	if err := s.Delete(1); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if len(s.Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(s.Items))
	}
	if s.GetByID(1) != nil {
		t.Error("item 1 should be gone")
	}
	if s.GetByID(2) == nil {
		t.Error("item 2 should still exist")
	}
}

func TestDeleteNonExistent(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))
	if err := s.Delete(999); err == nil {
		t.Error("expected error deleting non-existent item")
	}
}

func TestFilterByStatus(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))
	s.Add("task", map[string]string{"name": "A"}, nil)
	s.Add("task", map[string]string{"name": "B"}, nil)
	s.Add("task", map[string]string{"name": "C"}, nil)
	s.MarkReady(2)

	drafts := s.FilterByStatus(StatusDraft)
	if len(drafts) != 2 {
		t.Errorf("expected 2 drafts, got %d", len(drafts))
	}

	ready := s.FilterByStatus(StatusReady)
	if len(ready) != 1 {
		t.Errorf("expected 1 ready, got %d", len(ready))
	}
}

func TestPending(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))
	s.Add("task", map[string]string{"name": "A"}, nil)
	s.Add("task", map[string]string{"name": "B"}, nil)
	s.Add("task", map[string]string{"name": "C"}, nil)
	s.MarkReady(2)
	s.MarkPushed(3, "x", "y")

	pending := s.Pending()
	if len(pending) != 2 {
		t.Errorf("expected 2 pending (draft+ready), got %d", len(pending))
	}
}

func TestFilterByEntity(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))
	s.Add("task", map[string]string{"name": "A"}, nil)
	s.Add("issue", map[string]string{"title": "B"}, nil)
	s.Add("task", map[string]string{"name": "C"}, nil)

	tasks := s.FilterByEntity("task")
	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(tasks))
	}
	issues := s.FilterByEntity("issue")
	if len(issues) != 1 {
		t.Errorf("expected 1 issue, got %d", len(issues))
	}
}

func TestSummary(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))
	s.Add("task", map[string]string{"name": "A"}, nil)
	s.Add("task", map[string]string{"name": "B"}, nil)
	s.MarkReady(1)
	s.MarkPushed(2, "x", "y")

	counts := s.Summary()
	if counts[StatusReady] != 1 {
		t.Errorf("expected 1 ready, got %d", counts[StatusReady])
	}
	if counts[StatusPushed] != 1 {
		t.Errorf("expected 1 pushed, got %d", counts[StatusPushed])
	}
}

func TestMarkNonExistent(t *testing.T) {
	s, _ := LoadFromPath(tempStorePath(t))
	if err := s.MarkReady(42); err == nil {
		t.Error("expected error for non-existent item")
	}
	if err := s.MarkDraft(42); err == nil {
		t.Error("expected error for non-existent item")
	}
	if err := s.MarkPushed(42, "", ""); err == nil {
		t.Error("expected error for non-existent item")
	}
	if err := s.MarkError(42, "x"); err == nil {
		t.Error("expected error for non-existent item")
	}
}

func TestLoadCorruptedJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.json")
	os.WriteFile(path, []byte("{invalid json"), 0600)

	_, err := LoadFromPath(path)
	if err == nil {
		t.Error("expected error on corrupted JSON")
	}
}

func TestFilePermissions(t *testing.T) {
	path := tempStorePath(t)
	s, _ := LoadFromPath(path)
	s.Add("task", map[string]string{"name": "sec"}, nil)
	s.Save()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected 0600 permissions, got %o", info.Mode().Perm())
	}
}
