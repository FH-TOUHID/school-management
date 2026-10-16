package main

import (
	"bytes"
	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
	"net"
	"strings"
	"testing"
	"time"
)

func TestRecoveryCLI(t *testing.T) {
	dir := t.TempDir()
	st, e := storage.New(dir)
	if e != nil {
		t.Fatal(e)
	}
	s, e := auth.NewService(st)
	if e != nil {
		t.Fatal(e)
	}
	a, e := s.CreateInitialAdmin("Admin", "admin", "OriginalAdmin!123")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(dir, "127.0.0.1:0", "RecoveredAdmin!456", strings.NewReader("no\n"), &out); e == nil {
		t.Fatal("cancel accepted")
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	if e = run(dir, l.Addr().String(), "RecoveredAdmin!456", strings.NewReader("yes\n"), &out); e == nil {
		t.Fatal("running server accepted")
	}
	if _, _, e = s.Login(a.LoginID, "OriginalAdmin!123", time.Hour); e != nil {
		t.Fatal("original credentials lost", e)
	}
	if e = run(dir, "127.0.0.1:0", "RecoveredAdmin!456", strings.NewReader("yes\n"), &out); e != nil {
		t.Fatal(e)
	}
	u, _, e := s.Login(a.LoginID, "RecoveredAdmin!456", time.Hour)
	if e != nil || u.ID != a.ID {
		t.Fatal("reset did not preserve identity", e)
	}
	if strings.Contains(out.String(), "RecoveredAdmin!456") {
		t.Fatal("password exposed")
	}
}
