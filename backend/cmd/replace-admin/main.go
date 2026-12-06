// Offline CLI for authorized school/server administrators. Never run while
// another process is accessing the same JSON store.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"

	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
)

func prompt(in *bufio.Reader, out io.Writer, label string) (string, error) {
	fmt.Fprint(out, label)
	value, err := in.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("input cancelled: %w", err)
	}
	return strings.TrimSpace(value), nil
}

func run(dir, addr, password string, input io.Reader, output io.Writer) error {
	if err := auth.ValidateNewPassword(password); err != nil {
		return fmt.Errorf("set ADMIN_NEW_PASSWORD: %w", err)
	}
	// Guard the configured HTTP address for the entire operation. This detects
	// the ordinary server on the same address, but is not a cross-process data lock.
	// Operators must stop every writer, including servers on other addresses.
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("cannot reserve backend address %s; stop the backend first: %w", addr, err)
	}
	defer listener.Close()
	for _, name := range []string{"users.json", "sessions.json"} {
		info, err := os.Lstat(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("existing %s required: %w", name, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s must be a regular file", name)
		}
	}
	store, err := storage.New(dir)
	if err != nil {
		return err
	}
	s := &auth.Service{Store: store}
	old, err := s.CurrentAdmin()
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(output, "Data directory: %q\nCurrent Admin: %q\nCurrent Login ID: %q\n", abs, old.Name, old.LoginID)
	fmt.Fprintln(output, "Stop ALL processes using this data directory before continuing. Take a private backup first.")
	in := bufio.NewReader(input)
	name, err := prompt(in, output, "New Admin name: ")
	if err != nil {
		return err
	}
	login, err := prompt(in, output, "New Login ID: ")
	if err != nil {
		return err
	}
	fmt.Fprintf(output, "Replace %q with %q (%q)?\n", old.LoginID, name, login)
	confirmation, err := prompt(in, output, "Confirm replacement (type yes): ")
	if err != nil {
		return err
	}
	if confirmation != "yes" {
		return errors.New("cancelled; no account changes made")
	}
	result, err := s.ReplaceAdmin(old.ID, name, login, password)
	if err != nil {
		return err
	}
	fmt.Fprintf(output, "Admin replaced successfully: %q (%q).\nPrevious admin access revoked.\nSchool records preserved.\n", result.Admin.Name, result.Admin.LoginID)
	if result.SessionCleanupError != nil {
		fmt.Fprintf(output, "WARNING: obsolete session file entries could not be removed: %v\nOld admin tokens are invalid because the old user no longer exists. Check storage before starting the server. Do not repeat the replacement just to clean sessions.\n", result.SessionCleanupError)
	} else {
		fmt.Fprintln(output, "Previous admin sessions removed; other accounts preserved.")
	}
	return nil
}

func main() {
	fmt.Fprintln(os.Stderr, "Legacy admin command disabled. Use SMS Authority web setup or dashboard.")
	os.Exit(1)
}

func legacyMain() {
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}
	password := os.Getenv("ADMIN_NEW_PASSWORD")
	_ = os.Unsetenv("ADMIN_NEW_PASSWORD")
	if err := run(dir, addr, password, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
