// Package storage provides a small, single-process JSON file store.
// It is designed for a local university project, not concurrent Go servers.
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

var collectionName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// Store serializes reads and writes within one Go server process.
type Store struct {
	dir string
	mu  sync.Mutex
}

func New(dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("storage directory cannot be empty")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}
	return &Store{dir: dir}, nil
}

func (s *Store) path(name string) (string, error) {
	if !collectionName.MatchString(name) {
		return "", fmt.Errorf("invalid collection name %q", name)
	}
	return filepath.Join(s.dir, name+".json"), nil
}

// EnsureCollection creates a new JSON array file only when it doesn't exist.
// Existing data is never reset or overwritten.
func (s *Store) EnsureCollection(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filename, err := s.path(name)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("initialize %s: %w", name, err)
	}
	if _, err = file.Write([]byte("[]\n")); err != nil {
		file.Close()
		os.Remove(filename)
		return fmt.Errorf("initialize %s: %w", name, err)
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync %s: %w", name, err)
	}
	return file.Close()
}

// Read loads JSON into dest. It errors on missing or malformed files.
func (s *Store) Read(name string, dest any) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filename, err := s.path(name)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}
	if err := json.Unmarshal(content, dest); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}
	return nil
}

// Update locks the complete read-modify-write operation, preventing lost
// updates within the same process. The callback returns the next JSON value.
func (s *Store) Update(name string, change func(existing []byte) (any, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filename, err := s.path(name)
	if err != nil {
		return err
	}
	existing, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read %s before update: %w", name, err)
	}
	if !json.Valid(existing) {
		return fmt.Errorf("cannot update %s: existing JSON is invalid", name)
	}
	next, err := change(append([]byte(nil), existing...))
	if err != nil {
		return err
	}
	content, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", name, err)
	}
	content = append(content, '\n')
	return atomicReplace(filename, content)
}

// atomicReplace writes a complete temporary file in the same directory and
// renames it into place. On some platforms, a failed rename is returned as an
// error; the original file is left intact rather than deleted.
func atomicReplace(filename string, content []byte) error {
	dir := filepath.Dir(filename)
	tmp, err := os.CreateTemp(dir, ".write-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, filename); err != nil {
		return fmt.Errorf("replace JSON file: %w", err)
	}
	// Best-effort directory sync, useful on Unix filesystems.
	d, err := os.Open(dir)
	if err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// CopyCollection writes a copy of the collection to writer (useful for backup).
func (s *Store) CopyCollection(name string, writer io.Writer) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filename, err := s.path(name)
	if err != nil {
		return err
	}
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(writer, file)
	return err
}
