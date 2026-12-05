package main

import (
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"users.json", "sessions.json", "school_records.json", "attendance_routine.json", "exams_results_notices.json", "classes.json"} {
		data := []byte("[]\n")
		if name == "users.json" {
			data = []byte(`[{"id":"test-user"}]`)
		}
		if name == "sessions.json" {
			data = []byte(`[{"tokenHash":"test-session"}]`)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
func read(t *testing.T, p string) string {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func TestBackupRestoreRoundTrip(t *testing.T) {
	src := fixture(t)
	root := t.TempDir()
	snap := filepath.Join(root, "snapshot")
	dest := filepath.Join(root, "restored")
	before := read(t, filepath.Join(src, "sessions.json"))
	if e := backup(src, snap); e != nil {
		t.Fatal(e)
	}
	if e := verify(snap); e != nil {
		t.Fatal(e)
	}
	if e := restore(snap, dest); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"users.json", "school_records.json", "attendance_routine.json", "exams_results_notices.json", "classes.json"} {
		if read(t, filepath.Join(src, name)) != read(t, filepath.Join(dest, name)) {
			t.Fatalf("changed %s", name)
		}
	}
	if read(t, filepath.Join(src, "sessions.json")) != before {
		t.Fatal("source sessions modified")
	}
	if read(t, filepath.Join(dest, "sessions.json")) != "[]\n" || read(t, filepath.Join(snap, "sessions.json")) != "[]\n" {
		t.Fatal("sessions not cleared")
	}
	if info, e := os.Stat(dest); e != nil || info.Mode().Perm() != 0700 {
		t.Fatalf("private directory: %v %v", info, e)
	}
}
func TestRefusesOverwrite(t *testing.T) {
	src := fixture(t)
	root := t.TempDir()
	snap := filepath.Join(root, "backup")
	if e := backup(src, snap); e != nil {
		t.Fatal(e)
	}
	if e := backup(src, snap); e == nil {
		t.Fatal("overwrote backup")
	}
	if e := restore(snap, src); e == nil {
		t.Fatal("overwrote live data")
	}
}
func TestTamperedBackupRejected(t *testing.T) {
	src := fixture(t)
	root := t.TempDir()
	snap := filepath.Join(root, "backup")
	if e := backup(src, snap); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(snap, "users.json"), []byte("[]\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := verify(snap); e == nil {
		t.Fatal("accepted tampering")
	}
	dest := filepath.Join(root, "restore")
	if e := restore(snap, dest); e == nil {
		t.Fatal("restored tampered backup")
	}
	if _, e := os.Stat(dest); !os.IsNotExist(e) {
		t.Fatal("partial restore")
	}
}
func TestMalformedOrMissingSourceRejected(t *testing.T) {
	for _, missing := range []bool{false, true} {
		src := fixture(t)
		p := filepath.Join(src, "users.json")
		if missing {
			if e := os.Remove(p); e != nil {
				t.Fatal(e)
			}
		} else {
			if e := os.WriteFile(p, []byte("{"), 0600); e != nil {
				t.Fatal(e)
			}
		}
		dest := filepath.Join(t.TempDir(), "backup")
		if e := backup(src, dest); e == nil {
			t.Fatal("accepted invalid source")
		}
		if _, e := os.Stat(dest); !os.IsNotExist(e) {
			t.Fatal("partial backup")
		}
	}
}
func TestSymlinkRejected(t *testing.T) {
	src := fixture(t)
	if e := os.Symlink(filepath.Join(src, "users.json"), filepath.Join(src, "linked.json")); e != nil {
		t.Fatal(e)
	}
	if e := backup(src, filepath.Join(t.TempDir(), "backup")); e == nil {
		t.Fatal("accepted symlink")
	}
}
func TestExtraFileRejected(t *testing.T) {
	src := fixture(t)
	snap := filepath.Join(t.TempDir(), "backup")
	if e := backup(src, snap); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(snap, "extra.json"), []byte("[]"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := verify(snap); e == nil {
		t.Fatal("accepted unlisted collection")
	}
}
