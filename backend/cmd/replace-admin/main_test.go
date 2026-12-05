package main

import (
	"bytes"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
)

func cliFixture(t *testing.T) (*auth.Service, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := auth.NewService(store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInitialAdmin("Old Admin", "old-admin", "OldAdminSecret!123"); err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func TestReplaceAdminCLI(t *testing.T) {
	s, dir := cliFixture(t)
	var out bytes.Buffer
	if err := run(dir, "127.0.0.1:0", "NewAdminSecret!456", strings.NewReader("New Admin\nnew-admin\nyes\n"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Admin replaced successfully") || strings.Contains(out.String(), "NewAdminSecret!456") {
		t.Fatal("unexpected output")
	}
	if _, _, err := s.Login("new-admin", "NewAdminSecret!456", time.Hour); err != nil {
		t.Fatal(err)
	}
}

func TestReplaceAdminCLICancelAndRunningServer(t *testing.T) {
	_, dir := cliFixture(t)
	p := filepath.Join(dir, "users.json")
	before, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(dir, "127.0.0.1:0", "NewAdminSecret!456", strings.NewReader("New Admin\nnew-admin\nno\n"), &out); err == nil {
		t.Fatal("cancel accepted")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := run(dir, l.Addr().String(), "NewAdminSecret!456", strings.NewReader("New Admin\nnew-admin\nyes\n"), &out); err == nil {
		t.Fatal("occupied server address accepted")
	}
	after, err := os.ReadFile(p)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("account changed on refusal", err)
	}
}
