// Offline snapshot utility for EduSphere's single-process JSON store.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}\.json$`)
var required = []string{"users.json", "sessions.json", "school_records.json", "attendance_routine.json", "exams_results_notices.json"}

const manifestName = "manifest.json"

type manifest struct {
	Version       int               `json:"version"`
	CreatedAt     string            `json:"createdAt"`
	SessionsReset bool              `json:"sessionsReset"`
	Files         map[string]string `json:"sha256"`
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func readRegular(p string) ([]byte, error) {
	info, e := os.Lstat(p)
	if e != nil {
		return nil, e
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file: %s", p)
	}
	return os.ReadFile(p)
}
func directory(p string) error {
	info, e := os.Lstat(p)
	if e != nil {
		return e
	}
	if !info.IsDir() {
		return fmt.Errorf("not a real directory: %s", p)
	}
	return nil
}
func validate(name string, b []byte) error {
	b = bytes.TrimSpace(b)
	if !json.Valid(b) || len(b) == 0 || (b[0] != '[' && b[0] != '{') {
		return fmt.Errorf("invalid collection JSON: %s", name)
	}
	if (name == "users.json" || name == "sessions.json") && b[0] != '[' {
		return fmt.Errorf("expected array: %s", name)
	}
	return nil
}
func requiredFiles(files map[string][]byte) error {
	for _, name := range required {
		if _, ok := files[name]; !ok {
			return fmt.Errorf("missing required collection: %s", name)
		}
	}
	return nil
}
func readSource(src string, snapshot bool) (map[string][]byte, error) {
	if e := directory(src); e != nil {
		return nil, e
	}
	entries, e := os.ReadDir(src)
	if e != nil {
		return nil, e
	}
	files := map[string][]byte{}
	for _, entry := range entries {
		name := entry.Name()
		if snapshot && name == manifestName {
			continue
		}
		if !strings.HasSuffix(name, ".json") {
			if snapshot {
				return nil, fmt.Errorf("unexpected backup entry: %s", name)
			}
			continue
		}
		if !namePattern.MatchString(name) || name == manifestName {
			return nil, fmt.Errorf("invalid collection name: %s", name)
		}
		b, e := readRegular(filepath.Join(src, name))
		if e != nil {
			return nil, e
		}
		if e = validate(name, b); e != nil {
			return nil, e
		}
		files[name] = b
	}
	if e := requiredFiles(files); e != nil {
		return nil, e
	}
	return files, nil
}
func writeExclusive(p string, b []byte) error {
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, writeErr := f.Write(b)
	syncErr := f.Sync()
	closeErr := f.Close()
	return errors.Join(writeErr, syncErr, closeErr)
}

// Destination must not exist. A manifest is written last, so an interrupted
// snapshot cannot be verified as complete. A failed ordinary write is cleaned up.
func writeNew(dest string, files map[string][]byte, m *manifest) (err error) {
	if e := os.Mkdir(dest, 0700); e != nil {
		return fmt.Errorf("destination must be a new directory (parent must exist): %w", e)
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dest)
		}
	}()
	for n, b := range files {
		if e := writeExclusive(filepath.Join(dest, n), b); e != nil {
			return e
		}
	}
	if m != nil {
		b, e := json.MarshalIndent(m, "", "  ")
		if e != nil {
			return e
		}
		if e = writeExclusive(filepath.Join(dest, manifestName), append(b, '\n')); e != nil {
			return e
		}
	}
	d, e := os.Open(dest)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
func backup(src, dest string) error {
	files, e := readSource(src, false)
	if e != nil {
		return e
	}
	files["sessions.json"] = []byte("[]\n")
	m := manifest{Version: 1, CreatedAt: time.Now().UTC().Format(time.RFC3339), SessionsReset: true, Files: map[string]string{}}
	for n, b := range files {
		m.Files[n] = digest(b)
	}
	return writeNew(dest, files, &m)
}
func verifiedFiles(src string) (map[string][]byte, error) {
	files, e := readSource(src, true)
	if e != nil {
		return nil, e
	}
	raw, e := readRegular(filepath.Join(src, manifestName))
	if e != nil {
		return nil, e
	}
	var m manifest
	if e = json.Unmarshal(raw, &m); e != nil {
		return nil, e
	}
	if m.Version != 1 || !m.SessionsReset || len(m.Files) != len(files) {
		return nil, errors.New("invalid or incomplete manifest")
	}
	if _, e = time.Parse(time.RFC3339, m.CreatedAt); e != nil {
		return nil, errors.New("invalid snapshot time")
	}
	for n, b := range files {
		if m.Files[n] != digest(b) {
			return nil, fmt.Errorf("checksum mismatch: %s", n)
		}
	}
	if !bytes.Equal(bytes.TrimSpace(files["sessions.json"]), []byte("[]")) {
		return nil, errors.New("backup contains sessions")
	}
	return files, nil
}
func verify(src string) error { _, e := verifiedFiles(src); return e }
func restore(src, dest string) error {
	files, e := verifiedFiles(src)
	if e != nil {
		return e
	}
	files["sessions.json"] = []byte("[]\n")
	return writeNew(dest, files, nil)
}
func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: data-backup backup|verify|restore -source PATH [-dest NEW_PATH]")
	}
	cmd := args[0]
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	source := flags.String("source", "", "source directory")
	dest := flags.String("dest", "", "new destination directory")
	if e := flags.Parse(args[1:]); e != nil {
		return e
	}
	if *source == "" || flags.NArg() != 0 {
		return errors.New("-source is required; no positional arguments")
	}
	switch cmd {
	case "backup", "restore":
		if *dest == "" {
			return errors.New("-dest is required")
		}
		if cmd == "backup" {
			return backup(*source, *dest)
		}
		return restore(*source, *dest)
	case "verify":
		if *dest != "" {
			return errors.New("verify does not accept -dest")
		}
		return verify(*source)
	default:
		return errors.New("unknown command: " + cmd)
	}
}
func main() {
	if e := run(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", e)
		os.Exit(1)
	}
	fmt.Println("OK: operation completed. Source data was not changed.")
}
