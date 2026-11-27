package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestPersistenceAndNoReset(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureCollection("students"); err != nil {
		t.Fatal(err)
	}
	err = store.Update("students", func(_ []byte) (any, error) {
		return []map[string]string{{"id": "STU001", "name": "Sample"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a restart: new Store object, existing file must not reset.
	other, _ := New(dir)
	if err := other.EnsureCollection("students"); err != nil {
		t.Fatal(err)
	}
	var students []map[string]string
	if err := other.Read("students", &students); err != nil {
		t.Fatal(err)
	}
	if len(students) != 1 || students[0]["id"] != "STU001" {
		t.Fatalf("unexpected: %#v", students)
	}
}

func TestInvalidNameIsRejected(t *testing.T) {
	store, _ := New(t.TempDir())
	for _, name := range []string{"../users", "/etc/passwd", "some-name", "", "a/b"} {
		if err := store.EnsureCollection(name); err == nil {
			t.Errorf("accepted invalid name %q", name)
		}
	}
}

func TestConcurrentUpdatesDoNotLoseData(t *testing.T) {
	store, _ := New(t.TempDir())
	if err := store.EnsureCollection("counts"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 40)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- store.Update("counts", func(data []byte) (any, error) {
				var values []int
				if err := json.Unmarshal(data, &values); err != nil {
					return nil, err
				}
				return append(values, 1), nil
			})
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var values []int
	if err := store.Read("counts", &values); err != nil {
		t.Fatal(err)
	}
	if len(values) != 40 {
		t.Fatalf("expected 40 writes, got %d", len(values))
	}
}

func TestMalformedFileNeverOverwritten(t *testing.T) {
	dir := t.TempDir()
	store, _ := New(dir)
	if err := store.EnsureCollection("students"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "students.json")
	if err := os.WriteFile(path, []byte("this is broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.Update("students", func(_ []byte) (any, error) { return []int{1}, nil }); err == nil {
		t.Fatal("expected error on invalid JSON")
	}
	content, _ := os.ReadFile(path)
	if string(content) != "this is broken" {
		t.Fatal("malformed original was overwritten")
	}
}
